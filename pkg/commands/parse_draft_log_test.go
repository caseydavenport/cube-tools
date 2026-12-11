package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/players"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

func TestParseDraftLogResolvesNicknames(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"Casey", "Dom"} {
		_, err := players.Add("data", name)
		require.NoError(t, err)
	}
	log := &types.DraftLog{Users: map[string]types.User{
		"u1": {UserName: "maserstorm"},
	}}

	decks, err := decksFromDraftLog(log, "2026-01-02")
	require.NoError(t, err)
	require.Len(t, decks, 1)
	require.Equal(t, 2, decks[0].PlayerID)

	log.Users["u2"] = types.User{UserName: "AnythingForDogs"}
	_, err = decksFromDraftLog(log, "2026-01-02")
	require.ErrorContains(t, err, "players add")
}

func TestParseDraftLogRejectsTwoUsersForOnePlayer(t *testing.T) {
	t.Chdir(t.TempDir())
	_, err := players.Add("data", "Dom")
	require.NoError(t, err)
	log := &types.DraftLog{Users: map[string]types.User{
		"u1": {UserName: "maserstorm"},
		"u2": {UserName: "Dom"},
	}}

	_, err = decksFromDraftLog(log, "2026-01-02")
	require.ErrorContains(t, err, "both")
}

// TestDraftLogSkipsCardsItCantName checks that a card the log has no name for,
// or one the oracle data doesn't know, is left out instead of added blank.
func TestDraftLogSkipsCardsItCantName(t *testing.T) {
	require.NoError(t, types.LoadOracleData("testdata/oracle-mini.json"))
	anon = true
	defer func() { anon = false }()
	log := &types.DraftLog{
		Users: map[string]types.User{
			"u1": {UserName: "Freddie", Decklist: types.Decklist{
				Main: []string{"c1", "c2", "missing"},
				Side: []string{"c3", "missing"},
			}},
		},
		CardData: map[string]types.DraftCard{
			"c1": {ID: "c1", Name: "Plains"},
			"c2": {ID: "c2", Name: "Not A Real Card"},
			"c3": {ID: "c3", Name: "Snapcaster Mage"},
		},
	}

	decks, err := decksFromDraftLog(log, "2026-01-02")
	require.NoError(t, err)
	require.Len(t, decks, 1)
	require.Equal(t, []string{"Plains"}, cardNames(decks[0].Mainboard))
	require.Equal(t, []string{"Snapcaster Mage"}, cardNames(decks[0].Sideboard))
}

// TestDraftLogDecksComeInUserNameOrder checks that decks come out sorted by
// user name, so deck ids don't depend on Go's random map order.
func TestDraftLogDecksComeInUserNameOrder(t *testing.T) {
	require.NoError(t, types.LoadOracleData("testdata/oracle-mini.json"))
	anon = true
	defer func() { anon = false }()
	log := &types.DraftLog{
		Users: map[string]types.User{
			"u1": {UserName: "Ozzy", Decklist: types.Decklist{Main: []string{"c1"}}},
			"u2": {UserName: "Freddie", Decklist: types.Decklist{Main: []string{"c2"}}},
			"u3": {UserName: "Joan", Decklist: types.Decklist{Main: []string{"c3"}}},
		},
		CardData: map[string]types.DraftCard{
			"c1": {ID: "c1", Name: "Plains"},
			"c2": {ID: "c2", Name: "Monastery Mentor"},
			"c3": {ID: "c3", Name: "Snapcaster Mage"},
		},
	}

	// Map order changes from run to run, so one lucky run proves nothing.
	for range 20 {
		decks, err := decksFromDraftLog(log, "2026-01-02")
		require.NoError(t, err)
		var firstCards []string
		for _, deck := range decks {
			firstCards = append(firstCards, deck.Mainboard[0].Name)
		}
		require.Equal(t, []string{"Monastery Mentor", "Snapcaster Mage", "Plains"}, firstCards)
	}
}

// TestAnonymousDraftLogRerunNeedsForce checks that parsing an anonymous log
// into a draft that already has anonymous decks is refused, since it would add
// every deck a second time.
func TestAnonymousDraftLogRerunNeedsForce(t *testing.T) {
	require.NoError(t, types.LoadOracleData("testdata/oracle-mini.json"))
	draft := newDraft(t)
	anon = true
	defer func() { anon = false }()
	logFile := filepath.Join(t.TempDir(), "log.json")
	logJSON := `{"users": {"u1": {"userName": "Freddie", "decklist": {"main": ["c1"]}}},
		"carddata": {"c1": {"id": "c1", "name": "Plains"}}}`
	require.NoError(t, os.WriteFile(logFile, []byte(logJSON), 0o644))

	// The first run writes the seat; the second would add it again.
	require.NoError(t, parseDraftLog(logFile, draft))
	require.ErrorContains(t, parseDraftLog(logFile, draft), "--force")
	decks, err := draft.Decks()
	require.NoError(t, err)
	require.Len(t, decks, 1)
}

// cardNames returns the name of each card, in order.
func cardNames(cards []types.Card) []string {
	names := []string{}
	for _, card := range cards {
		names = append(names, card.Name)
	}
	return names
}
