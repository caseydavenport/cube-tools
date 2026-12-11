package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestParseManapoolCardsSkipsOwnedAndMaybeboard uses the status words CubeCobra
// writes in its CSV export.
func TestParseManapoolCardsSkipsOwnedAndMaybeboard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cards.csv")
	csv := "name,Set,Collector Number,status,maybeboard\n" +
		"Shock,m19,156,Not Owned,false\n" +
		"Counterspell,mh2,267,Owned,false\n" +
		"Lightning Bolt,m10,146,Premium Owned,false\n" +
		"Ponder,lrw,79,Ordered,false\n" +
		"Preordain,m11,70,Borrowed,false\n" +
		"Brainstorm,ice,61,Not Owned,true\n"
	require.NoError(t, os.WriteFile(path, []byte(csv), 0o644))

	cards, err := parseManapoolCards(path)
	require.NoError(t, err)
	require.Equal(t, []manapoolCard{{name: "Shock", set: "m19", number: "156"}}, cards)
}

// TestParseManapoolCardsListsProxiedAndBlankStatus checks that a proxy, or a
// card with no status set, still goes on the order.
func TestParseManapoolCardsListsProxiedAndBlankStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cards.csv")
	csv := "name,Set,Collector Number,status,maybeboard\n" +
		"Shock,m19,156,Proxied,false\n" +
		"Opt,xln,65,,false\n"
	require.NoError(t, os.WriteFile(path, []byte(csv), 0o644))

	cards, err := parseManapoolCards(path)
	require.NoError(t, err)
	want := []manapoolCard{
		{name: "Shock", set: "m19", number: "156"},
		{name: "Opt", set: "xln", number: "65"},
	}
	require.Equal(t, want, cards)
}

func TestParseManapoolCardsNeedsEveryColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cards.csv")
	require.NoError(t, os.WriteFile(path, []byte("name,Set\nShock,m19\n"), 0o644))

	_, err := parseManapoolCards(path)
	require.ErrorContains(t, err, "needs name")
}

func TestParseManapoolCardsMissingFile(t *testing.T) {
	_, err := parseManapoolCards(filepath.Join(t.TempDir(), "nope.csv"))
	require.Error(t, err)
}
