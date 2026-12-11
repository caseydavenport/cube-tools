package stats

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// labeledHistoryDeck is a deck in the given draft with the given labels and one
// game it wins or loses.
func labeledHistoryDeck(player string, draftID int, date string, labels []string, won bool) *storage.Deck {
	d := historyDeck(player, draftID, date, []string{"R"}, won)
	d.MacroArchetype, d.Labels = labels[0], labels[1:]
	return d
}

// An archetype missing from a draft has a zero Build % point there and no
// win point, and a tag gets its own series next to the macro archetypes.
func TestArchetypeHistory_MissingLabelBuildsZero(t *testing.T) {
	decks := []*storage.Deck{
		labeledHistoryDeck("Freddie", 1, "2026-01-01", []string{"aggro", "tokens"}, true),
		labeledHistoryDeck("Ozzy", 1, "2026-01-01", []string{"control"}, false),
		labeledHistoryDeck("Freddie", 2, "2026-02-01", []string{"control"}, true),
	}
	resp := archetypeHistory(decks, defaultSmoothness)
	require.Len(t, resp.Drafts, 2)

	aggro := resp.Groups["aggro"]
	require.NotNil(t, aggro)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 50, Weight: 2}, {Draft: 1, Value: 0, Weight: 1}}, aggro["build"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 100, Weight: 1}}, aggro["win"].Points)
	assert.True(t, aggro["trophy"].HasRange)
	assert.False(t, aggro["mana_value"].Percent)

	tokens := resp.Groups["tokens"]
	require.NotNil(t, tokens)
	assert.Equal(t, []HistoryPoint{{Draft: 0, Value: 50, Weight: 2}, {Draft: 1, Value: 0, Weight: 1}}, tokens["build"].Points)
}

// Trophy and last-place rates skip drafts too short for a 3-0 or 0-3: a
// two-player draft adds nothing, while a three-round draft counts every deck.
func TestArchetypeHistory_FinishesNeedThreeRounds(t *testing.T) {
	short := labeledHistoryDeck("Freddie", 1, "2026-01-01", []string{"aggro"}, true)
	threeOh := labeledHistoryDeck("Ozzy", 2, "2026-02-01", []string{"aggro"}, true)
	threeOh.Matches = []types.Match{
		{Opponent: "Joan", Winner: "Ozzy"},
		{Opponent: "Stevie", Winner: "Ozzy"},
		{Opponent: "Freddie", Winner: "Ozzy"},
	}

	resp := archetypeHistory([]*storage.Deck{short, threeOh}, defaultSmoothness)
	assert.Equal(t, []HistoryPoint{{Draft: 1, Value: 100, Weight: 1}}, resp.Groups["aggro"]["trophy"].Points)
	assert.Equal(t, []HistoryPoint{{Draft: 1, Value: 0, Weight: 1}}, resp.Groups["aggro"]["last_place"].Points)
}
