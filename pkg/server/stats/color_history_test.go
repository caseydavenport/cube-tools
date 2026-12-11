package stats

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// getColorHistory serves the color history for decks with the given query and
// returns the status code and decoded body.
func getColorHistory(t *testing.T, decks []*storage.Deck, query string) (int, ColorHistoryResponse) {
	t.Helper()
	handler := &colorHistoryHandler{q: deckquery.New(&mockDeckStorage{decks: decks}, testCubeSource{})}
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/stats/color-history"+query, nil))
	var resp ColorHistoryResponse
	if rr.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	}
	return rr.Code, resp
}

// rateMeasure is a percent with a 95% range, like win and build rates.
var rateMeasure = historyMeasure{percent: true, withRange: true, weightNoun: "games"}

// A plain average, such as mana value, isn't scaled to percent.
func TestSmoothSeries_PlainAverageUnscaled(t *testing.T) {
	series := smoothSeries([]ratio{{6.4, 2}, {9.9, 3}}, 1, historyMeasure{weightNoun: "decks"})
	assert.False(t, series.Percent)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 3.2, Weight: 2}, {Draft: 1, Value: 3.3, Weight: 3}}, series.Points)
	assert.InDelta(t, 3.26, series.AllTime, 0.001)
}

// historyDeck is a deck of the given colors in the given draft, with one game
// that it wins or loses.
func historyDeck(player string, draftID int, date string, colors []string, won bool) *storage.Deck {
	winner := "Ozzy"
	if won {
		winner = player
	}
	d := makeColorDeck(player, colors, []types.Game{{Opponent: "Ozzy", Winner: winner}}, nil, nil)
	d.Metadata.DraftID, d.Date = draftID, date
	return d
}

// A group missing from a draft was built zero times there, so its Build %
// has a zero point for that draft. Its win rate has no point there, since
// it played no games.
func TestColorHistory_MissingGroupBuildsZero(t *testing.T) {
	decks := []*storage.Deck{
		historyDeck("Freddie", 1, "2026-01-01", []string{"R"}, true),
		historyDeck("Freddie", 2, "2026-02-01", []string{"U"}, false),
	}
	code, resp := getColorHistory(t, decks, "?color_mode=exact")
	require.Equal(t, http.StatusOK, code)
	require.Len(t, resp.Drafts, 2)
	assert.Equal(t, "2026-01-01", resp.Drafts[0].Date)

	red := resp.Groups["R"]
	require.NotNil(t, red)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 100, Weight: 1}, {Draft: 1, Value: 0, Weight: 1}}, red["build"].Points)
	assert.Equal(t, 50.0, red["build"].AllTime)

	blue := resp.Groups["U"]
	require.NotNil(t, blue)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 0, Weight: 1}, {Draft: 1, Value: 100, Weight: 1}}, blue["build"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 1, Value: 0, Weight: 1}}, blue["win"].Points)
}

// The curve borrows from neighboring drafts: a lost draft between two won
// ones sits between 0% and the all-time rate. A reach far past the history
// flattens the curve onto the all-time rate.
func TestSmoothSeries_CurveBorrowsFromNeighbors(t *testing.T) {
	ratios := []ratio{{1, 1}, {0, 1}, {1, 1}}

	narrow := smoothSeries(ratios, 1, rateMeasure)
	require.NotNil(t, narrow.Curve[1])
	assert.Greater(t, narrow.Curve[1].Value, 0.0)
	assert.Less(t, narrow.Curve[1].Value, narrow.AllTime)

	wide := smoothSeries(ratios, maxSmoothness, rateMeasure)
	for _, point := range wide.Curve {
		require.NotNil(t, point)
		assert.InDelta(t, wide.AllTime, point.Value, 0.5)
	}
}

// Win and build rates carry a 95% range around the curve; pick and devotion
// don't, since cards and devotion shares aren't independent trials.
func TestSmoothSeries_RangeOnlyWhenAsked(t *testing.T) {
	ratios := []ratio{{3, 10}, {5, 10}}

	withRange := smoothSeries(ratios, 2, rateMeasure)
	assert.True(t, withRange.HasRange)
	assert.Less(t, withRange.Curve[0].Low, withRange.Curve[0].Value)
	assert.Greater(t, withRange.Curve[0].High, withRange.Curve[0].Value)

	without := smoothSeries(ratios, 2, historyMeasure{percent: true})
	assert.False(t, without.HasRange)
	assert.Zero(t, without.Curve[0].Low)
	assert.Zero(t, without.Curve[0].High)
}

// A draft no nearby draft can speak for has no curve point, rather than a
// made-up zero.
func TestSmoothSeries_NoCurveWithoutData(t *testing.T) {
	series := smoothSeries([]ratio{{0, 0}, {0, 0}}, 3, rateMeasure)
	assert.Empty(t, series.Points)
	assert.Nil(t, series.Curve[0])
	assert.Zero(t, series.AllTime)
}

// Smoothness outside 1 to maxSmoothness is rejected; a valid one is served.
func TestColorHistory_RejectsBadSmoothness(t *testing.T) {
	decks := []*storage.Deck{historyDeck("Freddie", 1, "2026-01-01", []string{"R"}, true)}
	for _, bad := range []string{"-1", "31"} {
		code, _ := getColorHistory(t, decks, "?smoothness="+bad)
		assert.Equal(t, http.StatusBadRequest, code, bad)
	}
	code, _ := getColorHistory(t, decks, "?smoothness=10")
	assert.Equal(t, http.StatusOK, code)
}

// BenchmarkColorHistory measures a polyverse-sized history: 48 drafts of six
// two-color decks.
func BenchmarkColorHistory(b *testing.B) {
	pairs := [][]string{{"W", "U"}, {"U", "B"}, {"B", "R"}, {"R", "G"}, {"G", "W"}, {"W", "B"}}
	var decks []*storage.Deck
	for draft := 1; draft <= 48; draft++ {
		for seat, pair := range pairs {
			player := fmt.Sprintf("player%d", seat)
			decks = append(decks, historyDeck(player, draft, fmt.Sprintf("2026-%03d", draft), pair, seat%2 == 0))
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		colorHistory(decks, ColorModeInclusive, MirrorsCounted, defaultSmoothness)
	}
}

// A range bound of exactly 0 still reaches the browser, which reads both
// bounds for every curve point of a ranged series.
func TestCurvePoint_ZeroBoundsEncoded(t *testing.T) {
	out, err := json.Marshal(CurvePoint{Value: 2, Low: 0, High: 9})
	require.NoError(t, err)
	assert.JSONEq(t, `{"value":2,"low":0,"high":9}`, string(out))
}
