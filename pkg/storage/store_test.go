package storage

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/design"
	"github.com/caseydavenport/cube-tools/pkg/players"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// fakeBackend serves fixed decks. Methods it doesn't define panic through the
// nil embedded Backend, so a test that reaches one fails loudly.
type fakeBackend struct {
	Backend
	decks    []*Deck
	readOnly bool
	putRules bool
}

func (f *fakeBackend) Writable(string) bool {
	return !f.readOnly
}

func (f *fakeBackend) PutRules(string, *design.DesignMapConfig) error {
	f.putRules = true
	return nil
}

func (f *fakeBackend) RawDecks(cube string) ([]*Deck, error) {
	out := make([]*Deck, len(f.decks))
	copy(out, f.decks)
	return out, nil
}

// failingIndexBackend fails its first Index read with a transient error.
type failingIndexBackend struct {
	fakeBackend
	indexReads int
}

func (f *failingIndexBackend) Index(string) (*CubeIndex, error) {
	f.indexReads++
	if f.indexReads == 1 {
		return nil, errors.New("bucket mount hiccup")
	}
	return &CubeIndex{}, nil
}

func TestReadOnlyStoreRetriesTransientErrors(t *testing.T) {
	b := &failingIndexBackend{}
	s := NewStore(b, WithReadOnly())

	_, err := s.Index("c")
	require.Error(t, err)
	_, err = s.Index("c")
	require.NoError(t, err)
	assert.Equal(t, 2, b.indexReads, "a transient error isn't remembered")
}

func TestStorePlayersLeavesSourceListUntouched(t *testing.T) {
	source := &players.List{}
	s := NewStore(&fakeBackend{}, WithPlayers(listSource{source}))

	got, err := s.Players()
	require.NoError(t, err)
	assert.NotNil(t, got.Players)
	assert.Nil(t, source.Players, "the source's list is shared, so Players works on a copy")

	empty, err := NewStore(&fakeBackend{}).Players()
	require.NoError(t, err)
	assert.Empty(t, empty.Players)
	assert.NotNil(t, empty.Players)
}

func TestReadOnlyStoreReadsPlayersOnce(t *testing.T) {
	source := &countingSource{}
	s := NewStore(&fakeBackend{}, WithReadOnly(), WithPlayers(source))
	for range 3 {
		_, err := s.Players()
		require.NoError(t, err)
	}
	assert.Equal(t, 1, source.reads)

	live := &countingSource{}
	writable := NewStore(&fakeBackend{}, WithPlayers(live))
	for range 3 {
		_, err := writable.Players()
		require.NoError(t, err)
	}
	assert.Equal(t, 3, live.reads)
}

// listSource serves one list as the Store's player source.
type listSource struct{ list *players.List }

func (l listSource) Players() (*players.List, error) {
	return l.list, nil
}

// countingSource counts how often the player list is read.
type countingSource struct{ reads int }

func (c *countingSource) Players() (*players.List, error) {
	c.reads++
	return &players.List{}, nil
}

func TestStore_ListEnriches(t *testing.T) {
	freddie := makeStorageDeck("Freddie", 1, "2024-01-01", nil, []types.Match{{Opponent: "Joan", Wins: 2, Losses: 1}}, nil)
	joan := makeStorageDeck("Joan", 1, "2024-01-01", nil, []types.Match{{Opponent: "Freddie", Wins: 1, Losses: 2}}, nil)

	s := NewStore(&fakeBackend{decks: []*Deck{freddie, joan}})
	got, err := s.List("anycube", nil)
	assert.NoError(t, err)
	assert.Len(t, got, 2)

	var a *Deck
	for _, d := range got {
		if d.Player == "Freddie" {
			a = d
		}
	}
	assert.NotNil(t, a)
	assert.Equal(t, 1, a.Stats.MatchWins)
}

func TestStoreWritesRefuseReadOnlyCube(t *testing.T) {
	s := NewStore(&fakeBackend{readOnly: true})
	assert.False(t, s.Writable("c"))
	_, err := s.UpdateDeckMeta("c", DeckMetaWrite{DraftID: 1, DeckID: 1, MacroArchetype: "aggro"})
	assert.ErrorIs(t, err, ErrReadOnly)
	id := 1
	_, err = s.SaveDeckRecord("c", RecordEdit{DraftID: 1, DeckID: 1, PlayerID: &id})
	assert.ErrorIs(t, err, ErrReadOnly)
	assert.ErrorIs(t, s.PutOverrides("c", design.PackageOverrides{}), ErrReadOnly)
}

// TestPutRules_ReadOnlyCubeAllowed checks that rules save on a cube whose
// decks are read-only, since rules live in a shared file, not with the decks.
func TestPutRules_ReadOnlyCubeAllowed(t *testing.T) {
	b := &fakeBackend{readOnly: true}
	s := NewStore(b)
	assert.NoError(t, s.PutRules("c", &design.DesignMapConfig{}))
	assert.True(t, b.putRules)
}

func TestReadOnlyStoreRefusesEveryWrite(t *testing.T) {
	b := &fakeBackend{}
	s := NewStore(b, WithReadOnly())
	assert.False(t, s.Writable("c"))
	_, err := s.UpdateDeckMeta("c", DeckMetaWrite{DraftID: 1, DeckID: 1})
	assert.ErrorIs(t, err, ErrReadOnly)
	assert.ErrorIs(t, s.PutOverrides("c", design.PackageOverrides{}), ErrReadOnly)
	assert.ErrorIs(t, s.PutRules("c", &design.DesignMapConfig{}), ErrReadOnly)
	assert.False(t, b.putRules)
	_, err = s.CreateDraft("c", types.DraftMetadata{}, &types.Cube{}, nil)
	assert.ErrorIs(t, err, ErrReadOnly)
	_, err = s.AddPlayer("Freddie")
	assert.ErrorIs(t, err, ErrReadOnly)
	_, err = s.RenamePlayer(1, "Freddie")
	assert.ErrorIs(t, err, ErrReadOnly)
}

// cachedCubes lists, sorted, the cubes the Store holds a cache for.
func cachedCubes(s *Store) []string {
	var out []string
	for cube, e := range s.caches.byCube {
		if e.cache != nil {
			out = append(out, cube)
		}
	}
	slices.Sort(out)
	return out
}

// renamingPlayers is a player list with no players that accepts every rename.
// The PlayerStore methods it doesn't define panic through the nil embedded
// interface.
type renamingPlayers struct {
	PlayerStore
}

func (renamingPlayers) Players() (*players.List, error) {
	return &players.List{}, nil
}

func (renamingPlayers) RenamePlayer(id int, name string) (players.Player, error) {
	return players.Player{ID: id, Name: name}, nil
}

func TestStore_RenameDropsEveryCubeCache(t *testing.T) {
	s := NewStore(&fakeBackend{}, WithPlayers(renamingPlayers{}))
	for _, cube := range []string{"aurora", "polyverse"} {
		_, err := s.List(cube, nil)
		require.NoError(t, err)
	}
	require.Equal(t, []string{"aurora", "polyverse"}, cachedCubes(s))

	_, err := s.RenamePlayer(1, "Freddie")
	require.NoError(t, err)
	assert.Empty(t, cachedCubes(s))
}

// blockingBackend holds up loading the "slow" cube until release is closed,
// and counts how many times it loaded it.
type blockingBackend struct {
	fakeBackend
	entered   chan struct{}
	release   chan struct{}
	slowLoads atomic.Int32
}

func (b *blockingBackend) RawDecks(cube string) ([]*Deck, error) {
	if cube == "slow" {
		b.slowLoads.Add(1)
		b.entered <- struct{}{}
		<-b.release
	}
	return b.fakeBackend.RawDecks(cube)
}

// listInBackground lists the cube on another goroutine and returns a channel
// that receives the error once the list returns.
func listInBackground(s *Store, cube string) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := s.List(cube, nil)
		done <- err
	}()
	return done
}

func TestStore_SlowCubeDoesNotBlockOthers(t *testing.T) {
	b := &blockingBackend{entered: make(chan struct{}, 1), release: make(chan struct{})}
	s := NewStore(b)
	slow := listInBackground(s, "slow")
	<-b.entered

	select {
	case err := <-listInBackground(s, "fast"):
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Error("listing one cube waited on another cube's load")
	}
	close(b.release)
	assert.NoError(t, <-slow)
}

func TestStore_ConcurrentMissesOnOneCubeLoadItOnce(t *testing.T) {
	b := &blockingBackend{entered: make(chan struct{}, 2), release: make(chan struct{})}
	s := NewStore(b)
	first := listInBackground(s, "slow")
	<-b.entered
	second := listInBackground(s, "slow")

	close(b.release)
	assert.NoError(t, <-first)
	assert.NoError(t, <-second)
	assert.Equal(t, int32(1), b.slowLoads.Load(), "the second list waits for the first load and reuses it")
}

func TestReadOnlyStoreKeepsCache(t *testing.T) {
	b := &fakeBackend{decks: []*Deck{{}}}
	s := NewStore(b, WithReadOnly())
	first, err := s.List("c", &DecksRequest{})
	require.NoError(t, err)
	s.caches.byCube["c"].cache.loadedAt = time.Now().Add(-time.Hour)
	b.decks = nil
	again, err := s.List("c", &DecksRequest{})
	require.NoError(t, err)
	assert.Len(t, again, len(first))
}

// countingBackend counts reads, to show which ones reach the backend.
type countingBackend struct {
	fakeBackend
	indexReads    int
	snapshotReads int
}

func (c *countingBackend) Index(string) (*CubeIndex, error) {
	c.indexReads++
	return &CubeIndex{}, nil
}

func (c *countingBackend) GetSnapshot(string, int) (*types.Cube, error) {
	c.snapshotReads++
	return nil, ErrDeckNotFound
}

func TestReadOnlyStoreReadsBackendOnce(t *testing.T) {
	b := &countingBackend{}
	s := NewStore(b, WithReadOnly())
	for range 3 {
		_, err := s.Index("c")
		require.NoError(t, err)
		_, err = s.GetSnapshot("c", 1)
		require.ErrorIs(t, err, ErrDeckNotFound)
	}
	assert.Equal(t, 1, b.indexReads)
	assert.Equal(t, 1, b.snapshotReads)

	w := &countingBackend{}
	writable := NewStore(w)
	for range 3 {
		_, err := writable.Index("c")
		require.NoError(t, err)
	}
	assert.Equal(t, 3, w.indexReads)
}

// TestReadOnlyStoreRefreshesRemoteCube covers a cube the backend can't write,
// like a CubeCobra cube: its data changes at its source, so even a read-only
// Store must pick up new decks and a new index.
func TestReadOnlyStoreRefreshesRemoteCube(t *testing.T) {
	b := &countingBackend{fakeBackend: fakeBackend{decks: []*Deck{{}}, readOnly: true}}
	s := NewStore(b, WithReadOnly())

	_, err := s.List("cc:remote", nil)
	require.NoError(t, err)
	s.caches.byCube["cc:remote"].cache.loadedAt = time.Now().Add(-time.Hour)
	b.decks = nil
	again, err := s.List("cc:remote", nil)
	require.NoError(t, err)
	assert.Empty(t, again, "an expired cache is reloaded from the source")

	for range 3 {
		_, err := s.Index("cc:remote")
		require.NoError(t, err)
	}
	assert.Equal(t, 3, b.indexReads, "the index is read through to the source each time")
}

// rosterSource is a fixed player list for Store tests.
type rosterSource struct{}

// Players returns Freddie (1) and Ozzy (2).
func (rosterSource) Players() (*players.List, error) {
	return &players.List{Players: []players.Player{{ID: 1, Name: "Freddie"}, {ID: 2, Name: "Ozzy"}}}, nil
}

func TestStoreResolvesNames(t *testing.T) {
	freddie := &Deck{}
	freddie.ID, freddie.PlayerID, freddie.Metadata.DraftID = 1, 1, 1
	freddie.Matches = []types.Match{{OpponentID: 2, Wins: 2, Losses: 1}}
	ozzy := &Deck{}
	ozzy.ID, ozzy.PlayerID, ozzy.Metadata.DraftID = 2, 2, 1
	ozzy.Matches = []types.Match{{OpponentID: 1, Wins: 1, Losses: 2}}
	other := &Deck{}
	other.ID, other.PlayerID, other.Metadata.DraftID = 2, 1, 2

	s := NewStore(&fakeBackend{decks: []*Deck{freddie, ozzy, other}}, WithPlayers(rosterSource{}))
	got, err := s.List("c", nil)
	assert.NoError(t, err)
	assert.Equal(t, "Freddie", got[0].Player)
	assert.Equal(t, "Ozzy", got[0].Matches[0].Opponent)
	assert.Equal(t, "Freddie", got[0].Matches[0].Winner)
	assert.Equal(t, 1, got[0].Stats.MatchWins)
	assert.Equal(t, "Ozzy", got[1].Player)
	assert.Equal(t, 1, got[1].Stats.MatchLosses)
	assert.Equal(t, "Freddie", got[2].Player)
}

func TestPersonLabel(t *testing.T) {
	seat := func(draft int) *Deck {
		d := &Deck{}
		d.ID, d.Player, d.Metadata.DraftID = 3, "p3", draft
		return d
	}
	assert.True(t, seat(1).IsAnonymous())
	moved := seat(1)
	moved.ID, moved.Seat = 2, 3
	assert.True(t, moved.IsAnonymous(), "the seat number, not the deck ID, names the seat")
	assert.Equal(t, "p3 (draft 1)", seat(1).PersonLabel())
	assert.NotEqual(t, seat(1).PersonLabel(), seat(2).PersonLabel())

	named := &Deck{}
	named.ID, named.PlayerID, named.Player = 3, 7, "Joan Jett"
	assert.False(t, named.IsAnonymous())
	assert.Equal(t, "Joan Jett", named.PersonLabel())

	remote := &Deck{}
	remote.ID, remote.Player = 3, "cc-user"
	assert.False(t, remote.IsAnonymous())
	assert.Equal(t, "cc-user", remote.PersonLabel())
}
