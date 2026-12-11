package stats

import (
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// The color history's measures, keyed by the name the response uses.
var colorHistoryMeasures = map[string]historyMeasure{
	"win":      {percent: true, withRange: true, weightNoun: "games"},
	"build":    {percent: true, withRange: true, weightNoun: "decks"},
	"pick":     {percent: true, weightNoun: "cards"},
	"devotion": {percent: true, weightNoun: "decks"},
}

// ColorHistoryResponse is each color group's measures draft by draft, with a
// smoothed curve through them. Drafts are in date order, and every series
// indexes into them.
type ColorHistoryResponse struct {
	Drafts []HistoryDraft `json:"drafts"`

	// Groups maps each color group to its series by measure name.
	Groups map[string]map[string]*HistorySeries `json:"groups"`
}

// ColorHistoryHandler serves the per-draft color measures and their smoothed
// curves for the requested cube and deck filters.
func ColorHistoryHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &colorHistoryHandler{q: deckquery.New(store, src)}
}

type colorHistoryHandler struct {
	q *deckquery.Query
}

// ServeHTTP reads the color mode, mirror mode and smoothness, loads the
// filtered decks, and writes their history.
func (h *colorHistoryHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	colorsReq := parseColorsRequest(r)
	if err := validateColorsRequest(*colorsReq); err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	smoothness, err := parseSmoothness(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	logrus.WithField("params", colorsReq).Info("/api/stats/color-history")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), colorsReq.DecksRequest)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for color history")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	writeJSON(rw, colorHistory(allDecks, colorsReq.ColorMode, colorsReq.Mirrors, smoothness), "color history")
}

// colorHistory measures every color group in each draft and smooths each
// measure across drafts.
func colorHistory(allDecks []*storage.Deck, mode colorMode, mirrors mirrorMode, smoothness float64) *ColorHistoryResponse {
	drafts, dates := historyDrafts(allDecks)

	// First measure every draft, to learn every group that ever appears.
	draftRows := make([]map[string]*colorStats, len(drafts))
	groups := map[string]bool{}
	for i, draft := range drafts {
		draftRows[i] = colorsForDecks(draft.AllDecks(), mode, mirrors, 0).Data
		for group := range draftRows[i] {
			groups[group] = true
		}
	}

	builder := newHistoryBuilder(len(drafts))
	for i, draft := range drafts {
		rows := draftRows[i]

		// Build % and pick % divide by the whole draft.
		knownDecks := float64(len(decksWithKnownColors(draft.AllDecks())))
		totalCards := 0.0
		for _, row := range rows {
			totalCards += float64(row.Cards)
		}

		for group := range groups {
			row, ok := rows[group]

			// A group missing from a draft was built and picked zero times
			// there, and has no games or devotion to measure.
			if !ok {
				builder.add(group+"/build", i, 0, knownDecks)
				builder.add(group+"/pick", i, 0, totalCards)
				continue
			}
			devotion := 0.0
			for _, share := range row.DeckPercentages {
				devotion += share
			}
			builder.add(group+"/win", i, float64(row.Wins)+float64(row.Draws)/2, float64(row.Wins+row.Losses+row.Draws))
			builder.add(group+"/build", i, float64(row.NumDecks), knownDecks)
			builder.add(group+"/pick", i, float64(row.Cards), totalCards)
			builder.add(group+"/devotion", i, devotion, float64(len(row.DeckPercentages)))
		}
	}

	resp := &ColorHistoryResponse{Drafts: dates, Groups: map[string]map[string]*HistorySeries{}}
	for group := range groups {
		resp.Groups[group] = map[string]*HistorySeries{}
		for name, m := range colorHistoryMeasures {
			resp.Groups[group][name] = builder.series(group+"/"+name, m, smoothness)
		}
	}
	return resp
}
