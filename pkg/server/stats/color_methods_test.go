package stats

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// getColorMethods serves a color-methods request with query over decks.
func getColorMethods(t *testing.T, decks []*storage.Deck, query string) ColorMethodsResponse {
	t.Helper()
	handler := ColorMethodsHandler(&mockDeckStorage{decks: decks}, testCubeSource{})
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/stats/color-methods"+query, nil))
	require.Equal(t, http.StatusOK, rr.Code)

	var resp ColorMethodsResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	return resp
}

// methodRow returns the row for color under method, failing the test if
// either is missing.
func methodRow(t *testing.T, resp ColorMethodsResponse, method colorMethod, color string) *ColorMethodRow {
	t.Helper()
	for _, result := range resp.Methods {
		if result.Method != method {
			continue
		}
		for _, row := range result.Rows {
			if row.Color == color {
				return row
			}
		}
	}
	require.FailNow(t, "row not found", "method %s, color %s", method, color)
	return nil
}

// cardsOf returns n copies of a mono-colored nonland card.
func cardsOf(color string, n int) []types.Card {
	var cards []types.Card
	for range n {
		cards = append(cards, types.Card{Name: "Spell " + color, Colors: []string{color}})
	}
	return cards
}

// deckWithCards is a listed deck in draft 1 with the given recorded colors,
// mainboard and games.
func deckWithCards(player string, colors []string, mainboard []types.Card, games []types.Game) *storage.Deck {
	d := makeColorDeck(player, colors, games, nil, mainboard)
	d.Metadata.DraftID = 1
	return d
}

// Freddie (three white, two blue) beats Ozzy twice, and Ozzy beats Joan (one
// blue, three red) twice, so blue's win rate depends on how much each deck's
// blue counts. Stevie has no list and is left out of every method.
func TestColorMethods_WeightsDiffer(t *testing.T) {
	freddie := deckWithCards("Freddie", []string{"W", "U"}, append(cardsOf("W", 3), cardsOf("U", 2)...), []types.Game{
		{Opponent: "Ozzy", Winner: "Freddie"},
		{Opponent: "Ozzy", Winner: "Freddie"},
	})
	joan := deckWithCards("Joan", []string{"U", "R"}, append(cardsOf("U", 1), cardsOf("R", 3)...), []types.Game{
		{Opponent: "Ozzy", Winner: "Ozzy"},
		{Opponent: "Ozzy", Winner: "Ozzy"},
	})
	ozzy := deckWithCards("Ozzy", []string{"B"}, cardsOf("B", 2), nil)
	stevie := deckWithCards("Stevie", []string{"U"}, nil, []types.Game{{Opponent: "Ozzy", Winner: "Stevie"}})
	resp := getColorMethods(t, []*storage.Deck{freddie, joan, ozzy, stevie}, "")

	// Inclusive counts both blue decks fully: 2-2.
	inclusive := methodRow(t, resp, ColorMethodInclusive, "U")
	assert.Equal(t, 50.0, inclusive.WinPercent)
	assert.Equal(t, 2, inclusive.Decks, "Stevie's unlisted deck isn't counted")

	// By card, Freddie's two blue cards outweigh Joan's one: 4 of 6 weighted games.
	assert.Equal(t, 66.7, methodRow(t, resp, ColorMethodCards, "U").WinPercent)

	// Two spells counts only Freddie, since Joan plays one blue card.
	twoSpells := methodRow(t, resp, ColorMethodTwoSpells, "U")
	assert.Equal(t, 100.0, twoSpells.WinPercent)
	assert.Equal(t, 1, twoSpells.Decks)

	// By share, blue is 2/5 of Freddie and 1/4 of Joan: 0.8 / 1.3 weighted games.
	assert.Equal(t, 61.5, methodRow(t, resp, ColorMethodShare, "U").WinPercent)

	// A color no listed deck plays has an empty row.
	assert.Equal(t, 0, methodRow(t, resp, ColorMethodInclusive, "G").Decks)
}

// Freddie (white) beats Ozzy (one white card, two black) twice and loses to
// Joan (red) once. Inclusive calls Ozzy white, so dropping mirrors leaves out
// those two games. Two spells doesn't, so it keeps them.
func TestColorMethods_MirrorsFollowTheMethod(t *testing.T) {
	draft := []*storage.Deck{
		deckWithCards("Freddie", []string{"W"}, cardsOf("W", 2), []types.Game{
			{Opponent: "Ozzy", Winner: "Freddie"},
			{Opponent: "Ozzy", Winner: "Freddie"},
			{Opponent: "Joan", Winner: "Joan"},
		}),
		deckWithCards("Ozzy", []string{"W", "B"}, append(cardsOf("W", 1), cardsOf("B", 2)...), []types.Game{
			{Opponent: "Freddie", Winner: "Freddie"},
			{Opponent: "Freddie", Winner: "Freddie"},
		}),
		deckWithCards("Joan", []string{"R"}, cardsOf("R", 2), []types.Game{
			{Opponent: "Freddie", Winner: "Joan"},
		}),
	}

	// Counted, white's inclusive row is Freddie's 2-1 plus Ozzy's 0-2.
	counted := getColorMethods(t, draft, "")
	assert.Equal(t, 40.0, methodRow(t, counted, ColorMethodInclusive, "W").WinPercent)

	// Dropped, only Freddie's loss to Joan is left, since Ozzy's games are all against Freddie.
	dropped := getColorMethods(t, draft, "?mirrors=dropped")
	assert.Equal(t, 0.0, methodRow(t, dropped, ColorMethodInclusive, "W").WinPercent)

	// Under two spells Ozzy isn't white, so Freddie keeps all three games.
	assert.Equal(t, 66.7, methodRow(t, dropped, ColorMethodTwoSpells, "W").WinPercent)
}

// Equal weights give the plain game count, whatever the weight. Uneven weights
// give fewer effective games, so a wider interval.
func TestWeightedRecord_EffectiveGames(t *testing.T) {
	even := weightedRecord{}
	even.add(2, 1, 1, 0)
	even.add(2, 2, 0, 0)
	assert.Equal(t, 4.0, even.row("W", 1.96).Games)

	uneven := weightedRecord{}
	uneven.add(1, 1, 1, 0)
	uneven.add(3, 2, 0, 0)

	// (1*2 + 3*2)^2 / (1*2 + 9*2) = 64 / 20.
	assert.Equal(t, 3.2, uneven.row("W", 1.96).Games)
}

func TestColorMethods_RejectsBadMirrors(t *testing.T) {
	handler := ColorMethodsHandler(&mockDeckStorage{}, testCubeSource{})
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/stats/color-methods?mirrors=bogus", nil))
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// BenchmarkColorMethods serves the color methods with mirrors dropped, the
// slower path, for 270 decks in drafts of 8, each with 40 spells over two or
// three colors and three games against the next deck in its draft.
func BenchmarkColorMethods(b *testing.B) {
	colors := []string{"W", "U", "B", "R", "G"}
	var decks []*storage.Deck
	for i := range 270 {
		player := fmt.Sprintf("player%d", i)
		opponent := fmt.Sprintf("player%d", i/8*8+(i+1)%8)
		var mainboard []types.Card
		for c := range 40 {
			mainboard = append(mainboard, types.Card{Name: fmt.Sprintf("card%d", c), Colors: []string{colors[(i+c%(2+i%2))%5]}})
		}
		d := deckWithCards(player, nil, mainboard, []types.Game{
			{Opponent: opponent, Winner: player},
			{Opponent: opponent, Winner: opponent},
			{Opponent: opponent, Winner: player},
		})
		d.Metadata.DraftID = i/8 + 1
		decks = append(decks, d)
	}
	handler := ColorMethodsHandler(&mockDeckStorage{decks: decks}, testCubeSource{})
	b.ReportAllocs()
	for b.Loop() {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/stats/color-methods?mirrors=dropped", nil))
	}
}
