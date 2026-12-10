package stats

import (
	"fmt"
	"math"
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/server/query"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// colorMethod is one way of deciding how much a deck's games count toward a
// single color's win rate. Each method gives every deck a weight per color.
type colorMethod string

const (
	// ColorMethodInclusive counts a deck fully toward each of its colors, as
	// the Inclusive color mode does.
	ColorMethodInclusive colorMethod = "inclusive"

	// ColorMethodCards counts a deck once per nonland card of the color, so the
	// rate is the pooled win rate of the color's cards.
	ColorMethodCards colorMethod = "cards"

	// ColorMethodTwoSpells counts a deck fully toward a color once it plays at
	// least two nonland cards of it, so a one-card splash doesn't count.
	ColorMethodTwoSpells colorMethod = "two_spells"

	// ColorMethodShare counts a deck toward each color by that color's share of
	// its colored nonland cards, so every deck adds up to one deck in total.
	ColorMethodShare colorMethod = "share"
)

// allColorMethods are the methods the endpoint computes, in display order.
var allColorMethods = []colorMethod{ColorMethodInclusive, ColorMethodCards, ColorMethodTwoSpells, ColorMethodShare}

// monoColors are the rows each method reports, in WUBRG order.
var monoColors = []string{"W", "U", "B", "R", "G"}

// ColorMethodsResponse is the color-methods payload: each mono color's win
// rate under every method, so the methods can be compared side by side.
type ColorMethodsResponse struct {
	Methods []ColorMethodResult `json:"methods"`
}

// ColorMethodResult is one method's win rate for each mono color.
type ColorMethodResult struct {
	Method colorMethod       `json:"method"`
	Rows   []*ColorMethodRow `json:"rows"`
}

// ColorMethodRow is one color's win rate under one method. Games is the
// effective number of games: with uneven weights, a few heavy decks carry
// less information than the same total spread over many decks.
type ColorMethodRow struct {
	Color          string  `json:"color"`
	WinPercent     float64 `json:"win_percent"`
	WinPercentLow  float64 `json:"win_percent_low"`
	WinPercentHigh float64 `json:"win_percent_high"`
	Significant    bool    `json:"significant"`
	Decks          int     `json:"decks"`
	Games          float64 `json:"games"`
}

// ColorMethodsHandler serves each mono color's win rate under every color
// method, for the requested cube and deck filters.
func ColorMethodsHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &colorMethodsHandler{q: deckquery.New(store, src)}
}

type colorMethodsHandler struct {
	q *deckquery.Query
}

// ServeHTTP loads the filtered decks and writes their win rate per color under
// each method. The mirrors parameter defaults to counted.
func (h *colorMethodsHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	mirrors := mirrorMode(r.URL.Query().Get("mirrors"))
	if mirrors == "" {
		mirrors = MirrorsCounted
	}
	if mirrors != MirrorsCounted && mirrors != MirrorsDropped {
		err := fmt.Errorf("invalid mirrors: %s", mirrors)
		logrus.WithError(err).Warn("invalid request")
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}

	decksReq := decks.ParseDecksRequest(r)
	logrus.WithField("params", decksReq).Info("/api/stats/color-methods")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), decksReq)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for color methods")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	z := zForConfidence(query.GetFloat(r, "confidence"))
	writeJSON(rw, colorMethodWinRates(allDecks, mirrors, z), "color-methods")
}

// colorMethodWinRates computes each mono color's win rate under every method.
// Only decks with a list take part, since three of the methods read the list,
// and the methods should compare the same decks.
func colorMethodWinRates(allDecks []*storage.Deck, mirrors mirrorMode, z float64) *ColorMethodsResponse {
	var listed []*storage.Deck
	for _, d := range allDecks {
		if hasDecklist(d) {
			listed = append(listed, d)
		}
	}

	// Dropping mirrors needs each game's opponent, found within its draft.
	opponents := storage.NewOpponentIndex(listed)

	// Every method reads each deck's card counts many times, so count them once.
	numCardsByDeck := make(map[*storage.Deck]map[string]int, len(listed))
	for _, d := range listed {
		numCardsByDeck[d] = nonlandCardsByColor(d)
	}

	resp := &ColorMethodsResponse{}
	for _, method := range allColorMethods {
		result := ColorMethodResult{Method: method}
		for _, color := range monoColors {
			record := weightedRecord{}
			for _, d := range listed {
				weight := methodWeight(d, numCardsByDeck[d], color, method)
				if weight == 0 {
					continue
				}

				// With mirrors dropped, a game against a deck that also counts
				// toward this color under the same method is left out.
				wins, losses, draws := d.GameWins(), d.GameLosses(), d.GameDraws()
				if mirrors == MirrorsDropped {
					wins, losses, draws = gamesAgainst(d, opponents, func(opp *storage.Deck) bool {
						return hasDecklist(opp) && methodWeight(opp, numCardsByDeck[opp], color, method) == 0
					})
				}
				record.add(weight, wins, losses, draws)
			}
			result.Rows = append(result.Rows, record.row(color, z))
		}
		resp.Methods = append(resp.Methods, result)
	}
	return resp
}

// methodWeight is how much the deck's games count toward color under method,
// from 0 for not at all. numCardsByColor is the deck's nonlandCardsByColor.
func methodWeight(d *storage.Deck, numCardsByColor map[string]int, color string, method colorMethod) float64 {
	switch method {
	case ColorMethodInclusive:
		if d.GetColors()[color] {
			return 1
		}
	case ColorMethodCards:
		return float64(numCardsByColor[color])
	case ColorMethodTwoSpells:
		if numCardsByColor[color] >= 2 {
			return 1
		}
	case ColorMethodShare:
		total := 0
		for _, n := range numCardsByColor {
			total += n
		}
		if total > 0 {
			return float64(numCardsByColor[color]) / float64(total)
		}
	default:
		logrus.WithField("method", method).Warn("invalid color method")
	}
	return 0
}

// gamesAgainst totals the deck's game results, keeping only games whose
// opponent keep accepts. A game whose opponent can't be found is left out,
// since it can't be told apart from a mirror.
func gamesAgainst(d *storage.Deck, opponents *storage.OpponentIndex, keep func(*storage.Deck) bool) (int, int, int) {
	wins, losses, draws := 0, 0, 0
	for _, g := range d.Games {
		opp, ok := opponents.OpponentDeck(d, g.Opponent)
		if !ok || !keep(opp) {
			continue
		}

		// Count the game as the deck's record does: a tie or an unrecorded winner is a draw.
		switch {
		case g.Tie || g.Winner == "":
			draws++
		case g.Winner == d.Player:
			wins++
		default:
			losses++
		}
	}
	return wins, losses, draws
}

// weightedRecord sums game results where each deck's games count with a
// weight. It tracks the sums needed for an effective game count, so heavier
// decks widen the interval the way fewer games would.
type weightedRecord struct {
	// winCredit is the weighted wins, with draws as half a win.
	winCredit float64

	// games is the weighted game count, and squaredGames the same with each
	// weight squared.
	games        float64
	squaredGames float64

	// decks counts the decks with any weight, whether or not they have games.
	decks int
}

// add folds one deck's results into the record at weight.
func (r *weightedRecord) add(weight float64, wins, losses, draws int) {
	games := float64(wins + losses + draws)
	r.winCredit += weight * (float64(wins) + float64(draws)/2)
	r.games += weight * games
	r.squaredGames += weight * weight * games
	r.decks++
}

// row turns the record into a color's row, with a Wilson interval at critical
// value z over the effective game count. With every weight 1, that count is
// the plain number of games.
func (r *weightedRecord) row(color string, z float64) *ColorMethodRow {
	row := &ColorMethodRow{Color: color, Decks: r.decks}
	if r.games == 0 {
		return row
	}
	rate := r.winCredit / r.games
	effectiveGames := r.games * r.games / r.squaredGames
	row.WinPercent = math.Round(1000*rate) / 10
	row.Games = math.Round(10*effectiveGames) / 10
	row.WinPercentLow, row.WinPercentHigh = wilsonBounds(rate, effectiveGames, z)
	row.Significant = row.WinPercentLow > 50 || row.WinPercentHigh < 50
	return row
}
