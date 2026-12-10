package storage

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/caseydavenport/cube-tools/pkg/design"
	"github.com/caseydavenport/cube-tools/pkg/players"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// Store adds enrichment, caching, and filtering on top of a Backend. It
// implements DeckStorage, so server handlers depend on it, not on any concrete
// backend.
type Store struct {
	backend  Backend
	players  PlayerSource
	readOnly bool
	caches   cubeCaches
}

// cubeCache is one cube's enriched decks, indexed by (draft, deck ID), and
// when they were loaded.
type cubeCache struct {
	decks    []*Deck
	lookup   map[deckKey]*Deck
	loadedAt time.Time
}

// lockedCache holds one cube's lock and its cache, which is nil before the
// first load. The cache is only read or changed inside cubeCaches.withCube,
// which holds the lock.
type lockedCache struct {
	mu    sync.Mutex
	cache *cubeCache
}

// cubeCaches gives each cube a lock of its own, so a slow load of one cube,
// such as a CubeCobra fetch, never holds up a request for another. A cube's
// lock covers loading it and each write's read, change and save, so two writes
// to one cube never interleave.
type cubeCaches struct {
	mu     sync.Mutex
	byCube map[string]*lockedCache
}

// withCube runs fn while holding the cube's lock, creating the cube's entry on
// first use. The lock on the whole map is held only for the lookup.
func (ce *cubeCaches) withCube(cube string, fn func(e *lockedCache) error) error {
	ce.mu.Lock()
	if ce.byCube == nil {
		ce.byCube = map[string]*lockedCache{}
	}
	e, ok := ce.byCube[cube]
	if !ok {
		e = &lockedCache{}
		ce.byCube[cube] = e
	}
	ce.mu.Unlock()

	e.mu.Lock()
	defer e.mu.Unlock()
	return fn(e)
}

// dropAll clears every cube's cache. It waits for any load or write in
// progress on a cube before clearing that cube, so a load that began before
// the call can't put stale decks back afterward.
func (ce *cubeCaches) dropAll() {
	ce.mu.Lock()
	entries := slices.Collect(maps.Values(ce.byCube))
	ce.mu.Unlock()
	for _, e := range entries {
		e.mu.Lock()
		e.cache = nil
		e.mu.Unlock()
	}
}

// cacheTTL is how long a cube's cache is served before the next access
// reloads it from the backend. A read-only Store never reloads a cube whose
// files only a deploy changes; see changesOnlyOnDeploy.
const cacheTTL = 10 * time.Second

var _ DeckStorage = (*Store)(nil)

// NewStore wraps a backend with caching, name resolution and enrichment.
func NewStore(backend Backend, opts ...StoreOption) *Store {
	s := &Store{backend: backend}
	for _, o := range opts {
		o(s)
	}
	if s.readOnly {
		s.backend = newFrozenBackend(s.backend)
		if s.players != nil {
			s.players = &frozenPlayers{PlayerSource: s.players, memo: map[string]readResult{}}
		}
	}
	return s
}

// playerList returns the current player list, or nil when the Store has no
// source.
func (s *Store) playerList() (*players.List, error) {
	if s.players == nil {
		return nil, nil
	}
	return s.players.Players()
}

// resolve fills in display names on decks, which may span several drafts.
func (s *Store) resolve(decks []*Deck) error {
	pl, err := s.playerList()
	if err != nil {
		return err
	}
	byDraft := map[int][]*types.Deck{}
	var order []int
	for _, d := range decks {
		if _, ok := byDraft[d.Metadata.DraftID]; !ok {
			order = append(order, d.Metadata.DraftID)
		}
		byDraft[d.Metadata.DraftID] = append(byDraft[d.Metadata.DraftID], &d.Deck)
	}
	for _, id := range order {
		pl.ResolveDraft(byDraft[id])
	}
	return nil
}

// Players returns the global player list, empty when the Store has no source.
func (s *Store) Players() (*players.List, error) {
	pl, err := s.playerList()
	if err != nil {
		return nil, err
	}
	if pl == nil {
		pl = &players.List{}
	}

	// Copy rather than fill in the source's list, which a read-only Store
	// shares between callers.
	out := *pl
	if out.Players == nil {
		out.Players = []players.Player{}
	}
	return &out, nil
}

// AddPlayer adds a player to the global list and returns it.
func (s *Store) AddPlayer(name string) (players.Player, error) {
	ps, err := s.playerStore()
	if err != nil {
		return players.Player{}, err
	}
	return ps.AddPlayer(name)
}

// RenamePlayer changes a player's display name, then drops every cached cube
// so the next read shows the new name.
func (s *Store) RenamePlayer(id int, name string) (players.Player, error) {
	ps, err := s.playerStore()
	if err != nil {
		return players.Player{}, err
	}
	p, err := ps.RenamePlayer(id, name)
	if err != nil {
		return players.Player{}, err
	}
	s.invalidateAll()
	return p, nil
}

// SetPlayerGroup sets a player's play group, then drops every cached cube so
// the next read groups decks by it.
func (s *Store) SetPlayerGroup(id int, group string) (players.Player, error) {
	ps, err := s.playerStore()
	if err != nil {
		return players.Player{}, err
	}
	p, err := ps.SetPlayerGroup(id, group)
	if err != nil {
		return players.Player{}, err
	}
	s.invalidateAll()
	return p, nil
}

// playerStore returns the source to send a player edit to. It returns
// ErrReadOnly for a read-only Store and ErrUnsupported when the source can't
// change the list.
func (s *Store) playerStore() (PlayerStore, error) {
	if s.readOnly {
		return nil, ErrReadOnly
	}
	ps, ok := s.players.(PlayerStore)
	if !ok {
		return nil, ErrUnsupported
	}
	return ps, nil
}

// invalidateAll drops every cached cube, so the next read resolves the
// current player names and groups.
func (s *Store) invalidateAll() {
	s.caches.dropAll()
}

// CreateDraft saves a new draft of decks played with the snapshot cube list
// and returns its ID. Every deck's player must be in the list, and no player
// may hold two decks; anonymous decks (player zero) always pass. It returns
// ErrReadOnly if the cube can't be written, ErrUnknownPlayer for a player ID
// not in the list, and ErrPlayerExists for a player picked twice.
func (s *Store) CreateDraft(cube string, meta types.DraftMetadata, snapshot *types.Cube, decks []*Deck) (int, error) {
	if !s.Writable(cube) {
		return 0, ErrReadOnly
	}

	// Check every player exists and appears at most once before writing.
	pl, err := s.playerList()
	if err != nil {
		return 0, err
	}
	seen := map[int]bool{}
	for _, d := range decks {
		if d.PlayerID == 0 {
			continue
		}
		if _, ok := pl.ByID(d.PlayerID); !ok {
			return 0, fmt.Errorf("%w: id %d", ErrUnknownPlayer, d.PlayerID)
		}
		if seen[d.PlayerID] {
			return 0, fmt.Errorf("%w: id %d", ErrPlayerExists, d.PlayerID)
		}
		seen[d.PlayerID] = true
	}

	var id int
	err = s.caches.withCube(cube, func(locked *lockedCache) error {
		var err error
		id, err = s.backend.CreateDraft(cube, meta, snapshot, decks)
		if err != nil {
			return err
		}
		locked.cache = nil
		return nil
	})
	return id, err
}

// List returns the cube's enriched decks matching req, which may be nil for
// all of them. The decks come from a cache shared between callers, so they
// must not be modified.
func (s *Store) List(cube string, req *DecksRequest) ([]*Deck, error) {
	var out []*Deck
	err := s.caches.withCube(cube, func(locked *lockedCache) error {
		c, err := s.cached(cube, locked)
		if err != nil {
			return err
		}
		out = filter(c.decks, req)
		return nil
	})
	return out, err
}

// cached returns the cube's cache held in locked, loading it from the backend
// and enriching on a miss. The caller must be inside withCube for this cube.
func (s *Store) cached(cube string, locked *lockedCache) (*cubeCache, error) {
	// Serve the cache while it's fresh, or for good when this read-only Store's
	// copy can only go stale on a deploy.
	if locked.cache != nil && ((s.readOnly && changesOnlyOnDeploy(s.backend, cube)) || time.Since(locked.cache.loadedAt) < cacheTTL) {
		return locked.cache, nil
	}

	// Miss: load, name and enrich the whole cube, since opponent win rates
	// need every deck.
	loaded, err := s.backend.RawDecks(cube)
	if err != nil {
		return nil, err
	}
	if err := s.resolve(loaded); err != nil {
		return nil, err
	}
	Enrich(loaded)
	c := &cubeCache{decks: loaded, lookup: map[deckKey]*Deck{}, loadedAt: time.Now()}
	for _, d := range loaded {
		c.lookup[deckKey{draft: d.Metadata.DraftID, id: d.ID}] = d
	}
	locked.cache = c
	return c, nil
}

// UpdateDeckMeta applies an annotation write to one deck, saves it,
// invalidates the cube's cache, and returns the freshly enriched deck. It
// returns ErrReadOnly if the cube can't be written and ErrDeckNotFound if the
// draft has no deck with w.DeckID.
func (s *Store) UpdateDeckMeta(cube string, w DeckMetaWrite) (*Deck, error) {
	if !s.Writable(cube) {
		return nil, ErrReadOnly
	}
	var out *Deck
	err := s.caches.withCube(cube, func(locked *lockedCache) error {
		var err error
		out, err = s.updateDeckMeta(cube, locked, w)
		return err
	})
	return out, err
}

// updateDeckMeta does UpdateDeckMeta's work. The caller must be inside
// withCube for this cube, so no other write to it can interleave.
func (s *Store) updateDeckMeta(cube string, locked *lockedCache, w DeckMetaWrite) (*Deck, error) {
	decks, err := s.backend.LoadDraft(cube, w.DraftID)
	if err != nil {
		return nil, err
	}
	if err := s.resolve(decks); err != nil {
		return nil, err
	}
	target := findDeck(decks, w.DeckID)
	if target == nil {
		return nil, ErrDeckNotFound
	}

	// Apply the annotation fields; nil Notes leaves the existing notes.
	target.MacroArchetype = w.MacroArchetype
	target.Labels = w.Labels
	target.Colors = w.Colors
	if w.Notes != nil {
		target.Notes = *w.Notes
	}
	if err := s.backend.SaveDecks(cube, w.DraftID, []*Deck{target}); err != nil {
		return nil, err
	}
	changed, err := s.reload(cube, locked, w.DraftID, []*Deck{target})
	if err != nil {
		return nil, err
	}
	return changed[0], nil
}

// SaveDeckRecord applies a record edit: it reassigns the deck's player and
// replaces its matches, mirroring the per-round results onto its opponents.
// It saves every changed deck, invalidates the cube's cache, and returns them
// freshly enriched. It returns ErrReadOnly if the cube can't be written,
// ErrDeckNotFound if the draft has no deck with e.DeckID, ErrUnknownPlayer for
// a player ID not in the list, and ErrPlayerExists if another deck in the
// draft already has that player.
func (s *Store) SaveDeckRecord(cube string, e RecordEdit) ([]*Deck, error) {
	if !s.Writable(cube) {
		return nil, ErrReadOnly
	}
	var out []*Deck
	err := s.caches.withCube(cube, func(locked *lockedCache) error {
		var err error
		out, err = s.saveDeckRecord(cube, locked, e)
		return err
	})
	return out, err
}

// saveDeckRecord does SaveDeckRecord's work. The caller must be inside
// withCube for this cube, so no other write to it can interleave.
func (s *Store) saveDeckRecord(cube string, locked *lockedCache, e RecordEdit) ([]*Deck, error) {
	decks, err := s.backend.LoadDraft(cube, e.DraftID)
	if err != nil {
		return nil, err
	}
	target := findDeck(decks, e.DeckID)
	if target == nil {
		return nil, ErrDeckNotFound
	}

	// Reassign the player, then resolve names so the reconcile below sees them.
	if e.PlayerID != nil {
		if err := s.assignPlayer(decks, target, *e.PlayerID); err != nil {
			return nil, err
		}
	}
	if err := s.resolve(decks); err != nil {
		return nil, err
	}

	changed := []*Deck{target}
	if e.Matches != nil {
		// Reconcile the new record across the draft, collecting every deck it
		// changes, including opponents whose matches mirror it.
		rawDecks := make([]*types.Deck, len(decks))
		deckByRaw := make(map[*types.Deck]*Deck, len(decks))
		for i, d := range decks {
			rawDecks[i] = &d.Deck
			deckByRaw[&d.Deck] = d
		}
		changed = changed[:0]
		for _, raw := range types.ReconcileRecord(rawDecks, e.DeckID, e.Matches) {
			changed = append(changed, deckByRaw[raw])
		}
	}
	if err := s.backend.SaveDecks(cube, e.DraftID, changed); err != nil {
		return nil, err
	}
	return s.reload(cube, locked, e.DraftID, changed)
}

// assignPlayer points target at playerID, or makes it anonymous for zero,
// after checking the player exists and holds no other deck in the draft.
func (s *Store) assignPlayer(decks []*Deck, target *Deck, playerID int) error {
	if playerID != 0 {
		pl, err := s.playerList()
		if err != nil {
			return err
		}
		if _, ok := pl.ByID(playerID); !ok {
			return fmt.Errorf("%w: id %d", ErrUnknownPlayer, playerID)
		}
		for _, d := range decks {
			if d != target && d.PlayerID == playerID {
				return ErrPlayerExists
			}
		}
	}
	target.PlayerID = playerID

	// Clear the stale name so resolving gives the new player's name or, for
	// an anonymous deck, its seat label.
	target.Player = ""
	return nil
}

// reload drops the cube's cache after a write and returns the freshly enriched
// copies of the given decks. The caller must be inside withCube for this cube.
func (s *Store) reload(cube string, locked *lockedCache, draftID int, written []*Deck) ([]*Deck, error) {
	locked.cache = nil
	c, err := s.cached(cube, locked)
	if err != nil {
		return nil, err
	}
	out := make([]*Deck, 0, len(written))
	for _, w := range written {
		d, ok := c.lookup[deckKey{draft: draftID, id: w.ID}]
		if !ok {
			return nil, ErrDeckNotFound
		}
		out = append(out, d)
	}
	return out, nil
}

// findDeck returns the deck with the given ID, or nil.
func findDeck(decks []*Deck, id int) *Deck {
	for _, d := range decks {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// Writable reports whether the cube accepts writes. Nothing does on a
// read-only Store.
func (s *Store) Writable(cube string) bool {
	return !s.readOnly && s.backend.Writable(cube)
}

// GetRules returns the cube's design-map rules.
func (s *Store) GetRules(cube string) (*design.DesignMapConfig, error) {
	return s.backend.GetRules(cube)
}

// PutRules writes the cube's design-map rules. Rules live in a shared file
// rather than with a cube's decks, so a cube whose decks are read-only can
// still save them, unless the whole Store is read-only.
func (s *Store) PutRules(cube string, rules *design.DesignMapConfig) error {
	if s.readOnly {
		return ErrReadOnly
	}
	return s.backend.PutRules(cube, rules)
}

// GetOverrides returns the packages the cube forces on or off.
func (s *Store) GetOverrides(cube string) (design.PackageOverrides, error) {
	return s.backend.GetOverrides(cube)
}

// PutOverrides saves the packages the cube forces on or off, or returns
// ErrReadOnly if the cube can't be written.
func (s *Store) PutOverrides(cube string, ov design.PackageOverrides) error {
	if !s.Writable(cube) {
		return ErrReadOnly
	}
	return s.backend.PutOverrides(cube, ov)
}

// Index returns the cube's path-free draft/deck index.
func (s *Store) Index(cube string) (*CubeIndex, error) {
	return s.backend.Index(cube)
}

// GetSnapshot returns the cube list a draft was played with, or an error when
// the draft has none (ErrDeckNotFound) or the cube keeps none (ErrUnsupported).
func (s *Store) GetSnapshot(cube string, draftID int) (*types.Cube, error) {
	return s.backend.GetSnapshot(cube, draftID)
}

// GetDraftLog returns a draft's raw log, or ErrUnsupported if the cube keeps
// none.
func (s *Store) GetDraftLog(cube string, draftID int) (json.RawMessage, error) {
	return s.backend.GetDraftLog(cube, draftID)
}
