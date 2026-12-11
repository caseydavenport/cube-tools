package stats

import (
	"net/http"
	"slices"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// basicLands are the basic land names the basics chart counts, in WUBRG order.
var basicLands = []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}

// wubrg is the five colors in their usual order.
var wubrg = []string{"W", "U", "B", "R", "G"}

// deckHistoryLine is one line of a deck-shape chart: its series key and how
// it's measured.
type deckHistoryLine struct {
	chart   string
	line    string
	measure historyMeasure
}

// deckHistoryLines lists every chart's lines. Each is an average per deck
// except removal cost, which averages over removal spells.
var deckHistoryLines = func() []deckHistoryLine {
	perDeck := historyMeasure{weightNoun: "decks"}
	perSideboard := historyMeasure{weightNoun: "sideboards"}
	lines := []deckHistoryLine{
		{"mana_value", "all", perDeck},
		{"sideboard_size", "all", perSideboard},
		{"colors", "all", perDeck},
		{"removal", "deck", perDeck},
		{"removal", "sideboard", perSideboard},
		{"counterspells", "deck", perDeck},
		{"counterspells", "sideboard", perSideboard},
		{"removal_cost", "deck", historyMeasure{weightNoun: "removal spells"}},
		{"removal_cost", "sideboard", historyMeasure{weightNoun: "removal spells"}},
	}
	for _, land := range basicLands {
		lines = append(lines, deckHistoryLine{"basics", land, perDeck})
	}
	for _, color := range wubrg {
		lines = append(lines, deckHistoryLine{"interaction", color, perDeck})
	}
	return lines
}()

// DeckHistoryResponse is how decks were built, draft by draft, with a
// smoothed curve through each measure.
type DeckHistoryResponse struct {
	Drafts []HistoryDraft `json:"drafts"`

	// Charts maps each chart to its series by line name.
	Charts map[string]map[string]*HistorySeries `json:"charts"`
}

// DeckHistoryHandler serves the per-draft deck-shape measures and their
// smoothed curves for the requested cube and deck filters.
func DeckHistoryHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &deckHistoryHandler{q: deckquery.New(store, src)}
}

type deckHistoryHandler struct {
	q *deckquery.Query
}

// ServeHTTP reads the smoothness, loads the filtered decks, and writes their
// deck-shape history.
func (h *deckHistoryHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	decksReq := decks.ParseDecksRequest(r)
	smoothness, err := parseSmoothness(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	logrus.WithField("params", decksReq).Info("/api/stats/deck-history")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), decksReq)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for deck history")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	writeJSON(rw, deckHistory(allDecks, smoothness), "deck history")
}

// deckHistory measures how each draft's decks were built and smooths each
// measure across drafts.
func deckHistory(allDecks []*storage.Deck, smoothness float64) *DeckHistoryResponse {
	drafts, dates := historyDrafts(allDecks)
	builder := newHistoryBuilder(len(drafts))
	for i, draft := range drafts {
		for _, deck := range draft.AllDecks() {
			addDeckShape(builder, i, deck)
		}
	}

	resp := &DeckHistoryResponse{Drafts: dates, Charts: map[string]map[string]*HistorySeries{}}
	for _, l := range deckHistoryLines {
		if _, ok := resp.Charts[l.chart]; !ok {
			resp.Charts[l.chart] = map[string]*HistorySeries{}
		}
		resp.Charts[l.chart][l.line] = builder.series(l.chart+"/"+l.line, l.measure, smoothness)
	}
	return resp
}

// addDeckShape adds one deck to every deck-shape series for its draft.
func addDeckShape(builder *historyBuilder, draft int, deck *storage.Deck) {
	// Colors come from the deck or its mainboard, so a deck without a
	// decklist may still have them.
	if colors := deck.GetColors(); len(colors) > 0 {
		builder.add("colors/all", draft, float64(len(colors)), 1)
	}

	// A deck without a decklist has nothing else to measure.
	if len(deck.Mainboard) == 0 {
		return
	}

	// Mana value averages over decks with a nonland card, as the archetype rows do.
	if slices.ContainsFunc(deck.Mainboard, func(c types.Card) bool { return !c.IsLand() }) {
		builder.add("mana_value/all", draft, avgManaValue(deck), 1)
	}

	removal, removalCost, counters := roleCounts(deck.Mainboard)
	builder.add("removal/deck", draft, removal, 1)
	builder.add("removal_cost/deck", draft, removalCost, removal)
	builder.add("counterspells/deck", draft, counters, 1)
	for _, land := range basicLands {
		builder.add("basics/"+land, draft, float64(countNamed(deck.Mainboard, land)), 1)
	}
	for _, color := range wubrg {
		builder.add("interaction/"+color, draft, float64(countInteraction(deck.Mainboard, color)), 1)
	}

	// Sideboard measures count only decks that recorded a sideboard, so
	// cubes that skip them don't read as empty sideboards.
	if len(deck.Sideboard) == 0 {
		return
	}
	removal, removalCost, counters = roleCounts(deck.Sideboard)
	builder.add("sideboard_size/all", draft, float64(len(deck.Sideboard)), 1)
	builder.add("removal/sideboard", draft, removal, 1)
	builder.add("removal_cost/sideboard", draft, removalCost, removal)
	builder.add("counterspells/sideboard", draft, counters, 1)
}

// roleCounts returns how many cards are removal, their total mana value, and
// how many are counterspells.
func roleCounts(cards []types.Card) (float64, float64, float64) {
	removal, removalCost, counters := 0.0, 0.0, 0.0
	for _, c := range cards {
		if c.IsRemoval() {
			removal++
			removalCost += float64(c.CMC)
		}
		if c.IsCounterspell() {
			counters++
		}
	}
	return removal, removalCost, counters
}

// countNamed returns how many cards have the given name.
func countNamed(cards []types.Card, name string) int {
	count := 0
	for _, c := range cards {
		if c.Name == name {
			count++
		}
	}
	return count
}

// countInteraction returns how many interaction cards are the given color.
func countInteraction(cards []types.Card, color string) int {
	count := 0
	for _, c := range cards {
		if c.IsInteraction() && slices.Contains(c.Colors, color) {
			count++
		}
	}
	return count
}
