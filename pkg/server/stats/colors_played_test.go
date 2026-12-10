package stats

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// getColorsPlayed serves a colors-played request over decks.
func getColorsPlayed(t *testing.T, decks []*storage.Deck) ColorsPlayedResponse {
	t.Helper()
	handler := ColorsPlayedHandler(&mockDeckStorage{decks: decks}, testCubeSource{})
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/stats/colors-played", nil))
	require.Equal(t, http.StatusOK, rr.Code)

	var resp ColorsPlayedResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	return resp
}

// rowForColors returns the threshold's row for decks playing n colors, or nil.
func rowForColors(th ColorsPlayedThreshold, n int) *ColorsPlayedRow {
	for _, row := range th.Rows {
		if row.NumColors == n {
			return row
		}
	}
	return nil
}

// Freddie plays three white cards and one splashed blue card, so the deck is
// two colors when one card counts and mono-white from two cards up. Ozzy's
// deck has no list, so it appears under no threshold.
func TestColorsPlayed_ThresholdDecidesColorCount(t *testing.T) {
	white := types.Card{Name: "Savannah Lions", Colors: []string{"W"}}
	blue := types.Card{Name: "Counterspell", Colors: []string{"U"}}
	freddie := makeColorDeck("Freddie", []string{"W", "U"}, []types.Game{
		{Opponent: "Ozzy", Winner: "Freddie"},
		{Opponent: "Ozzy", Winner: "Freddie"},
	}, nil, []types.Card{white, white, white, blue})
	ozzy := makeColorDeck("Ozzy", []string{"B"}, []types.Game{
		{Opponent: "Freddie", Winner: "Freddie"},
	}, nil, nil)

	resp := getColorsPlayed(t, []*storage.Deck{freddie, ozzy})
	require.Len(t, resp.Thresholds, 3)

	oneCard := resp.Thresholds[0]
	require.Equal(t, 1, oneCard.MinCards)
	require.Len(t, oneCard.Rows, 1, "the unlisted deck adds no row")
	assert.Equal(t, 2, oneCard.Rows[0].NumColors)
	assert.Equal(t, 2, oneCard.Rows[0].Wins)
	assert.Equal(t, 1, oneCard.Rows[0].Decks)

	twoCards := resp.Thresholds[1]
	assert.Nil(t, rowForColors(twoCards, 2), "one blue card isn't enough at two cards")
	require.NotNil(t, rowForColors(twoCards, 1))
	assert.Equal(t, 2, rowForColors(twoCards, 1).Wins)
}

// A gold card counts toward each of its colors, and a hybrid card toward none.
func TestColorsWithAtLeast_GoldAndHybrid(t *testing.T) {
	gold := types.Card{Name: "Azorius Charm", Colors: []string{"W", "U"}, ManaCost: "{W}{U}"}
	hybrid := types.Card{Name: "Kitchen Finks", Colors: []string{"G", "W"}, ManaCost: "{1}{G/W}{G/W}"}
	d := &storage.Deck{}
	d.Mainboard = []types.Card{gold, gold, hybrid, hybrid, hybrid}

	assert.Equal(t, 2, colorsWithAtLeast(d, 2))
	assert.Equal(t, 0, colorsWithAtLeast(d, 3))
}
