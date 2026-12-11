package cubecobra

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/commands"
	"github.com/caseydavenport/cube-tools/pkg/cubes"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// fetchTTL is how long a fetched analysisdata response is reused before the
// next access re-fetches from CubeCobra. It sits under Store's own 10s cache.
const fetchTTL = 60 * time.Second

// Backend is a read-only deck source for a public CubeCobra cube, loaded on
// demand via the analysisdata endpoint. It only reads decks and the index; the
// router answers everything else for cc: cubes, refusing writes with
// ErrReadOnly.
type Backend struct {
	baseURL string
	src     types.CubeSource

	// mu guards only the cache map; each cube's fetch holds its own lock, so
	// a slow fetch of one cube never holds up another.
	mu     sync.Mutex
	cache  map[string]*cachedResponse
	client *http.Client
}

// cachedResponse is a cube's fetched analysisdata response and when it was
// fetched. Its lock is held across the fetch, so concurrent requests for the
// same cube wait for one fetch instead of each sending their own.
type cachedResponse struct {
	mu      sync.Mutex
	resp    analysisResponse
	fetched time.Time
}

// New returns a CubeCobra-backed read-only backend. src overlays deck cards
// with the cube's live printings and tags (pass nil to fall back to oracle
// printings and no tags).
func New(baseURL string, src types.CubeSource) *Backend {
	return &Backend{
		baseURL: baseURL,
		src:     src,
		cache:   map[string]*cachedResponse{},
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// analysisResponse is the analysisdata payload. It reuses the round/match/player
// shapes from the export path but adds the per-player mainboard decks and the
// oracle-id card map, which the export structs don't carry.
type analysisResponse struct {
	Success string                  `json:"success"`
	Records []analysisRecord        `json:"records"`
	Cards   map[string]analysisCard `json:"cards"`
}

// analysisRecord is one recorded draft: its players, round-by-round matches,
// and each player's mainboard as oracle IDs.
type analysisRecord struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Date    int64               `json:"date"`
	Players []commands.CCPlayer `json:"players"`
	Matches []commands.CCRound  `json:"matches"`
	Trophy  []string            `json:"trophy"`
	Decks   map[string][]string `json:"decks"`
}

// analysisCard is an entry in the analysisdata oracle-id card map.
type analysisCard struct {
	Name string `json:"name"`
}

// fetch returns the cube's analysisdata, served from the TTL cache when fresh.
func (b *Backend) fetch(cube string) (analysisResponse, error) {
	// Find or create the cube's cache entry, holding the map lock only for that.
	ccid := cubes.CubeCobraID(cube)
	b.mu.Lock()
	cached, ok := b.cache[ccid]
	if !ok {
		cached = &cachedResponse{}
		b.cache[ccid] = cached
	}
	b.mu.Unlock()

	// A fresh response is reused. A never-fetched entry has a zero time, which
	// is always past the TTL.
	cached.mu.Lock()
	defer cached.mu.Unlock()
	if time.Since(cached.fetched) < fetchTTL {
		return cached.resp, nil
	}
	url := fmt.Sprintf("%s/cube/records/analysisdata/%s", b.baseURL, ccid)
	resp, err := b.client.Get(url)
	if err != nil {
		return analysisResponse{}, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logrus.WithError(err).Warn("Failed to close the CubeCobra response body")
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return analysisResponse{}, fmt.Errorf("cubecobra analysisdata %s: status %d", ccid, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return analysisResponse{}, err
	}
	var out analysisResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return analysisResponse{}, err
	}
	cached.resp, cached.fetched = out, time.Now()
	return out, nil
}

// RawDecks builds one deck per player per record from the cube's records. It
// does not enrich; Store does that.
func (b *Backend) RawDecks(cube string) ([]*storage.Deck, error) {
	data, err := b.fetch(cube)
	if err != nil {
		return nil, err
	}
	byName := b.cubeCardsByName(cube)

	var decks []*storage.Deck
	for _, nr := range numberRecords(data.Records) {
		rec := nr.rec
		for i, p := range rec.Players {
			d := &storage.Deck{}
			d.Player = p.Name
			d.ID = i + 1
			d.Date = nr.info.Date
			d.Metadata.DraftID = nr.info.ID
			d.Draft = nr.info
			d.DraftSize = len(rec.Players)
			d.Labels = []string{}
			d.Mainboard = buildMainboard(rec.Decks[p.Name], data.Cards, byName)

			// analysisdata is mainboard-only; keep Sideboard a non-nil empty
			// slice so the UI can iterate it like any other deck.
			d.Sideboard = []types.Card{}
			d.Matches = matchesFor(p.Name, rec.Matches)
			decks = append(decks, d)
		}
	}
	return decks, nil
}

// numberedRecord is a CubeCobra record with the draft identity it is served
// under.
type numberedRecord struct {
	rec  analysisRecord
	info storage.DraftLabel
}

// numberRecords gives each record a draft ID, numbering them 1..N by date and
// then record ID so the numbering is stable however CubeCobra orders them. The
// record's name becomes the draft's event name.
func numberRecords(recs []analysisRecord) []numberedRecord {
	sorted := slices.Clone(recs)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Date != sorted[j].Date {
			return sorted[i].Date < sorted[j].Date
		}
		return sorted[i].ID < sorted[j].ID
	})
	out := make([]numberedRecord, len(sorted))
	for i, rec := range sorted {
		out[i] = numberedRecord{rec: rec, info: storage.DraftLabel{
			ID:        i + 1,
			Date:      time.UnixMilli(rec.Date).UTC().Format("2006-01-02"),
			EventName: rec.Name,
		}}
	}
	return out
}

// cubeCardsByName indexes the cube's live card list (printing + tags) by name.
// Returns nil when there is no live cube to overlay.
func (b *Backend) cubeCardsByName(cube string) map[string]types.Card {
	if b.src == nil {
		return nil
	}
	c, err := b.src.Current(cube)
	if err != nil {
		return nil
	}
	out := make(map[string]types.Card, len(c.Cards))
	for _, card := range c.Cards {
		out[card.Name] = card
	}
	return out
}

// buildMainboard resolves each oracle id to a card, preferring the cube's live
// printing and tags and falling back to the oracle dataset for cards the cube
// has since dropped.
func buildMainboard(oracleIDs []string, cards map[string]analysisCard, byName map[string]types.Card) []types.Card {
	out := make([]types.Card, 0, len(oracleIDs))
	for _, id := range oracleIDs {
		name := cards[id].Name
		if name == "" {
			continue
		}
		if card, ok := byName[name]; ok {
			out = append(out, card)
			continue
		}
		out = append(out, types.HydrateCard(name))
	}
	return out
}

// matchesFor extracts a player's matches across all rounds, flipping each
// result to the player's perspective.
func matchesFor(player string, rounds []commands.CCRound) []types.Match {
	var matches []types.Match
	for i, round := range rounds {
		for _, m := range round.Matches {
			if len(m.Results) < 3 {
				continue
			}
			w, l, draws := m.Results[0], m.Results[1], m.Results[2]
			switch player {
			case m.P1:
				matches = append(matches, types.Match{Opponent: m.P2, Round: i + 1, Wins: w, Losses: l, Draws: draws})
			case m.P2:
				matches = append(matches, types.Match{Opponent: m.P1, Round: i + 1, Wins: l, Losses: w, Draws: draws})
			}
		}
	}
	return matches
}

// Index returns the path-free index of the cube's records and their decks.
func (b *Backend) Index(cube string) (*storage.CubeIndex, error) {
	data, err := b.fetch(cube)
	if err != nil {
		return nil, err
	}
	out := &storage.CubeIndex{}
	for _, nr := range numberRecords(data.Records) {
		draft := storage.IndexedDraft{DraftLabel: nr.info}
		for i := range nr.rec.Players {
			draft.Decks = append(draft.Decks, storage.IndexedDeck{ID: i + 1})
		}
		out.Drafts = append(out.Drafts, draft)
	}
	return out, nil
}
