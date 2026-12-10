package stats

import (
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/server/query"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// colorsPlayedThresholds are the card counts at which a deck plays a color.
// With 1 card a one-card splash adds a color; with 3 it doesn't.
var colorsPlayedThresholds = []int{1, 2, 3}

// colorsPlayedPriorGames is the Bayesian prior for colors-played rows. Each
// deck sits in exactly one row per threshold, like exact color rows, so the
// rows share the exact-mode prior.
const colorsPlayedPriorGames = 60

// ColorsPlayedResponse is the colors-played payload: one breakdown per
// threshold, in ascending order.
type ColorsPlayedResponse struct {
	Thresholds []ColorsPlayedThreshold `json:"thresholds"`
}

// ColorsPlayedThreshold is the win rate by number of colors played when a
// color counts once a deck plays MinCards nonland cards of it.
type ColorsPlayedThreshold struct {
	MinCards int                `json:"min_cards"`
	Rows     []*ColorsPlayedRow `json:"rows"`
}

// ColorsPlayedRow is the combined record of the decks playing NumColors
// colors under one threshold.
type ColorsPlayedRow struct {
	Record
	NumColors int `json:"num_colors"`
	Decks     int `json:"decks"`
}

// ColorsPlayedHandler serves win rate by number of colors played, for the
// requested cube and deck filters.
func ColorsPlayedHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &colorsPlayedHandler{q: deckquery.New(store, src)}
}

type colorsPlayedHandler struct {
	q *deckquery.Query
}

// ServeHTTP loads the filtered decks and writes their colors-played breakdown.
func (h *colorsPlayedHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	decksReq := decks.ParseDecksRequest(r)
	logrus.WithField("params", decksReq).Info("/api/stats/colors-played")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), decksReq)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for colors played")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	writeJSON(rw, colorsPlayed(allDecks, zForConfidence(query.GetFloat(r, "confidence"))), "colors-played")
}

// colorsPlayed groups decks by how many colors they play under each threshold
// and totals each group's games. Decks without a list have unknown colors and
// are left out, as are colorless decks.
func colorsPlayed(allDecks []*storage.Deck, z float64) *ColorsPlayedResponse {
	resp := &ColorsPlayedResponse{}
	for _, minCards := range colorsPlayedThresholds {
		byNumColors := map[int]*ColorsPlayedRow{}
		for _, d := range allDecks {
			if !hasDecklist(d) {
				continue
			}
			n := colorsWithAtLeast(d, minCards)
			if n == 0 {
				continue
			}
			if byNumColors[n] == nil {
				byNumColors[n] = &ColorsPlayedRow{NumColors: n}
			}
			byNumColors[n].Add(d)
			byNumColors[n].Decks++
		}

		// Rows run from one color to five, skipping counts no deck reached.
		threshold := ColorsPlayedThreshold{MinCards: minCards}
		for n := 1; n <= 5; n++ {
			row, ok := byNumColors[n]
			if !ok {
				continue
			}
			row.Finalize()
			row.SetBayesian(colorsPlayedPriorGames)
			row.SetInterval(z)
			threshold.Rows = append(threshold.Rows, row)
		}
		resp.Thresholds = append(resp.Thresholds, threshold)
	}
	return resp
}

// colorsWithAtLeast counts the colors the deck plays at least minCards nonland
// mainboard cards of, counted as nonlandCardsByColor does.
func colorsWithAtLeast(d *storage.Deck, minCards int) int {
	n := 0
	for _, count := range nonlandCardsByColor(d) {
		if count >= minCards {
			n++
		}
	}
	return n
}

// nonlandCardsByColor counts the deck's nonland mainboard cards of each color.
// A gold card counts for each of its colors. Hybrid cards are skipped, since
// they may be played for just one of their colors.
func nonlandCardsByColor(d *storage.Deck) map[string]int {
	numCardsByColor := map[string]int{}
	for _, card := range d.Mainboard {
		if card.IsLand() || card.IsHybrid() {
			continue
		}
		for _, color := range card.Colors {
			numCardsByColor[color]++
		}
	}
	return numCardsByColor
}
