package stats

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// The deck-shape history averages per deck: two decks in one draft with 7 and
// 9 Islands give 8 Islands per deck. A removal spell counts toward removal and
// its cost, and sideboard lines skip the deck without a sideboard.
func TestDeckHistory_AveragesPerDeck(t *testing.T) {
	island := types.Card{Name: "Island", Types: []string{"Land"}}
	bolt := types.Card{Name: "Lightning Bolt", CMC: 1, Colors: []string{"R"}, OracleTags: []string{types.RoleRemoval}}
	bear := types.Card{Name: "Grizzly Bears", CMC: 2, Colors: []string{"G"}}

	first := makeColorDeck("Freddie", []string{"R"}, nil, nil, append(repeatCard(island, 7), bolt, bear))
	first.Sideboard = []types.Card{bolt, bolt}
	second := makeColorDeck("Ozzy", []string{"G"}, nil, nil, append(repeatCard(island, 9), bear))
	for _, d := range []*storage.Deck{first, second} {
		d.Metadata.DraftID, d.Date = 1, "2026-01-01"
	}

	resp := deckHistory([]*storage.Deck{first, second}, defaultSmoothness)
	require.Len(t, resp.Drafts, 1)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 8, Weight: 2}}, resp.Charts["basics"]["Island"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 0.5, Weight: 2}}, resp.Charts["removal"]["deck"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 1, Weight: 1}}, resp.Charts["removal_cost"]["deck"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 0.5, Weight: 2}}, resp.Charts["interaction"]["R"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 2, Weight: 1}}, resp.Charts["removal"]["sideboard"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 1.75, Weight: 2}}, resp.Charts["mana_value"]["all"].Points)
	assert.False(t, resp.Charts["mana_value"]["all"].Percent)
	assert.Empty(t, resp.Charts["counterspells"]["deck"].Points[0].Value)
}

// A deck without a decklist adds nothing but its colors.
func TestDeckHistory_NoDecklistOnlyColors(t *testing.T) {
	d := makeColorDeck("Freddie", []string{"W", "U"}, nil, nil, nil)
	d.Metadata.DraftID, d.Date = 1, "2026-01-01"

	resp := deckHistory([]*storage.Deck{d}, defaultSmoothness)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 2, Weight: 1}}, resp.Charts["colors"]["all"].Points)
	assert.Empty(t, resp.Charts["mana_value"]["all"].Points)
	assert.Empty(t, resp.Charts["basics"]["Plains"].Points)
}

// repeatCard returns n copies of a card.
func repeatCard(c types.Card, n int) []types.Card {
	cards := make([]types.Card, n)
	for i := range cards {
		cards[i] = c
	}
	return cards
}
