package file

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/caseydavenport/cube-tools/pkg/design"
	"github.com/caseydavenport/cube-tools/pkg/drafts"
	"github.com/caseydavenport/cube-tools/pkg/players"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

func TestFileBackend_ListPolyverse(t *testing.T) {
	if _, err := os.Stat("data/polyverse"); err != nil {
		t.Chdir("../../..")
	}
	s := NewStore(nil)
	decks, err := s.List("polyverse", nil)
	assert.NoError(t, err)
	assert.NotEmpty(t, decks)
}

func TestFileRawDecksReadsIDFromFile(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	b := New(nil)
	got, err := b.RawDecks("conf")
	assert.NoError(t, err)
	deckIDByPlayerID := map[int]int{}
	for _, d := range got {
		deckIDByPlayerID[d.PlayerID] = d.ID
	}
	assert.Equal(t, map[int]int{
		1: 1,
		2: 2,
	}, deckIDByPlayerID)
}

func TestFileConformance(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	writeConfDraftLog(t, root)
	s := NewStore(nil)
	storage.RunConformance(t, s, "")
}

func TestFileRawDecksBlanksPath(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	b := New(nil)
	got, err := b.RawDecks("conf")
	assert.NoError(t, err)
	assert.NotEmpty(t, got)
	for _, d := range got {
		assert.Empty(t, d.Metadata.Path)
	}
}

func TestFileSaveDecksKeepsFileAndPath(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	s := NewStore(nil)

	stevie := 3
	_, err := s.SaveDeckRecord("conf", storage.RecordEdit{DraftID: 1, DeckID: 1, PlayerID: &stevie})
	assert.NoError(t, err)

	freddie, err := types.LoadDeck(filepath.Join(root, "data/conf/0001_2024-01-01/freddie.json"))
	assert.NoError(t, err)
	assert.Equal(t, 3, freddie.PlayerID)
	assert.Equal(t, 1, freddie.ID)
	assert.Equal(t, "data/conf/0001_2024-01-01/freddie.json", freddie.Metadata.Path)

	draft, err := drafts.Find(filepath.Join(root, "data/conf"), 1)
	assert.NoError(t, err)
	decks, err := draft.Decks()
	assert.NoError(t, err)
	assert.Len(t, decks, 2)
}

func TestFileSaveDecksUnknownID(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	b := New(nil)

	d := &storage.Deck{}
	d.ID = 9
	assert.ErrorIs(t, b.SaveDecks("conf", 1, []*storage.Deck{d}), storage.ErrDeckNotFound)
	assert.ErrorIs(t, b.SaveDecks("conf", 99, []*storage.Deck{d}), storage.ErrDeckNotFound)
	_, err := b.LoadDraft("conf", 99)
	assert.ErrorIs(t, err, storage.ErrDeckNotFound)
}

func TestFileRefusesDraftWithDuplicateOrMissingIDs(t *testing.T) {
	for name, joanID := range map[string]string{
		"duplicate": `"id": 1,`,
		"missing":   ``,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			writeConfFixture(t, root)
			joanPath := filepath.Join(root, "data/conf/0001_2024-01-01/joan.json")
			raw, err := os.ReadFile(joanPath)
			assert.NoError(t, err)
			assert.NoError(t, os.WriteFile(joanPath, []byte(strings.Replace(string(raw), `"id": 2,`, joanID, 1)), 0o644))
			b := New(nil)

			_, err = b.LoadDraft("conf", 1)
			assert.ErrorContains(t, err, "joan.json")

			freddie := &storage.Deck{}
			freddie.ID = 1
			freddie.Notes = "overwritten"
			assert.Error(t, b.SaveDecks("conf", 1, []*storage.Deck{freddie}))
			after, err := os.ReadFile(joanPath)
			assert.NoError(t, err)
			assert.NotContains(t, string(after), "overwritten")
		})
	}
}

func TestFileRawDecksCarryDraftInfo(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)

	got, err := New(nil).RawDecks("conf")
	assert.NoError(t, err)
	assert.NotEmpty(t, got)
	for _, d := range got {
		assert.Equal(t, storage.DraftLabel{ID: 1, Date: "2024-01-01", EventName: "Conf", EventCode: "local"}, d.Draft)
	}
}

func TestFileClearedColorOverrideIsAbsentOnDisk(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	s := NewStore(nil)

	_, err := s.UpdateDeckMeta("conf", storage.DeckMetaWrite{DraftID: 1, DeckID: 1, Colors: []string{"R"}})
	assert.NoError(t, err)
	_, err = s.UpdateDeckMeta("conf", storage.DeckMetaWrite{DraftID: 1, DeckID: 1, Colors: []string{}})
	assert.NoError(t, err)

	raw, err := os.ReadFile(filepath.Join(root, "data/conf/0001_2024-01-01/freddie.json"))
	assert.NoError(t, err)
	var onDisk map[string]any
	assert.NoError(t, json.Unmarshal(raw, &onDisk))
	_, present := onDisk["colors"]
	assert.False(t, present, "cleared color override should be absent on disk")
}

// writeConfFixture writes a throwaway "conf" cube under root/data, matching
// the canonical conformance dataset: players Freddie (1), Joan (2) and Stevie
// (3), and draft 1 with Freddie's deck (id 1, 2-0 vs Joan in round 1, two
// games) and Joan's (id 2, the mirror).
func writeConfFixture(t *testing.T, root string) {
	t.Helper()

	roster := `{"players": [{"id": 1, "name": "Freddie"}, {"id": 2, "name": "Joan"}, {"id": 3, "name": "Stevie"}]}`
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatalf("mkdir data: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", players.Filename), []byte(roster), 0o644); err != nil {
		t.Fatalf("write players.json: %v", err)
	}

	cubeDir := filepath.Join(root, "data", "conf")
	draftDir := filepath.Join(cubeDir, "0001_2024-01-01")
	if err := os.MkdirAll(draftDir, 0o755); err != nil {
		t.Fatalf("mkdir draft dir: %v", err)
	}
	meta := types.DraftMetadata{ID: 1, Date: "2024-01-01", EventName: "Conf", EventCode: "local"}
	if err := (drafts.Draft{Dir: draftDir, DraftMetadata: meta}).SaveMetadata(); err != nil {
		t.Fatalf("write draft metadata: %v", err)
	}

	freddiePath := "data/conf/0001_2024-01-01/freddie.json"
	joanPath := "data/conf/0001_2024-01-01/joan.json"

	freddie := `{
 "metadata": {"path": "` + freddiePath + `", "draft_id": 1},
 "id": 1,
 "labels": [],
 "player_id": 1,
 "date": "2024-01-01",
 "matches": [{"opponent_id": 2, "round": 1, "wins": 2, "losses": 0, "draws": 0,
   "games": [{"won": true}, {"won": true}]}],
 "mainboard": [],
 "sideboard": []
}`
	if err := os.WriteFile(filepath.Join(root, freddiePath), []byte(freddie), 0o644); err != nil {
		t.Fatalf("write freddie.json: %v", err)
	}

	joan := `{
 "metadata": {"path": "` + joanPath + `", "draft_id": 1},
 "id": 2,
 "labels": [],
 "player_id": 2,
 "date": "2024-01-01",
 "matches": [{"opponent_id": 1, "round": 1, "wins": 0, "losses": 2, "draws": 0,
   "games": [{}, {}]}],
 "mainboard": [],
 "sideboard": []
}`
	if err := os.WriteFile(filepath.Join(root, joanPath), []byte(joan), 0o644); err != nil {
		t.Fatalf("write joan.json: %v", err)
	}
}

// writeConfDraftLog extends the conf fixture with a draft log for draft 1.
func writeConfDraftLog(t *testing.T, root string) {
	t.Helper()

	logPath := filepath.Join(root, "data/conf/0001_2024-01-01/draft-log.json")
	if err := os.WriteFile(logPath, []byte(`{"picks":[]}`), 0o644); err != nil {
		t.Fatalf("write draft-log.json: %v", err)
	}
}

func TestFileRulesRoundTrip(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	b := New(nil)

	rules := &design.DesignMapConfig{
		Groups: []design.Group{{Name: "Aggro"}},
	}
	assert.NoError(t, b.PutRules("conf", rules))

	got, err := b.GetRules("conf")
	assert.NoError(t, err)
	assert.Equal(t, rules, got)
}

func TestFileIndex(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	writeConfDraftLog(t, root)

	b := New(nil)
	got, err := b.Index("conf")
	assert.NoError(t, err)
	assert.Len(t, got.Drafts, 1)
	draft := got.Drafts[0]
	assert.Equal(t, 1, draft.ID)
	assert.Equal(t, "2024-01-01", draft.Date)
	assert.True(t, draft.HasLog)
	assert.ElementsMatch(t, []storage.IndexedDeck{{ID: 1}, {ID: 2}}, draft.Decks)
}

func TestFileGetDraftLog(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	writeConfDraftLog(t, root)

	b := New(nil)
	got, err := b.GetDraftLog("conf", 1)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"picks":[]}`, string(got))
}

func TestFileGetDraftLogMissing(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)

	b := New(nil)
	_, err := b.GetDraftLog("conf", 1)
	assert.ErrorIs(t, err, storage.ErrDeckNotFound)
}

func TestFileIndexEmptyCube(t *testing.T) {
	t.Chdir(t.TempDir())

	got, err := New(nil).Index("empty")
	assert.NoError(t, err)
	encoded, err := json.Marshal(got)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"drafts":[]}`, string(encoded))
}

func TestFileRawDecksSeesNewDeckWithoutReindex(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	b := New(nil)

	draft, err := drafts.Find(filepath.Join(root, "data/conf"), 1)
	assert.NoError(t, err)
	deck := types.NewDeck()
	deck.ID = 3
	assert.NoError(t, draft.SaveDeck(deck))

	got, err := b.RawDecks("conf")
	assert.NoError(t, err)
	assert.Len(t, got, 3)
}

func TestFileReadsSkipOnlyTheUnreadableDeck(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	broken := filepath.Join(root, "data/conf/0001_2024-01-01/stevie.json")
	assert.NoError(t, os.WriteFile(broken, []byte("{not json"), 0o644))
	b := New(nil)

	got, err := b.RawDecks("conf")
	assert.NoError(t, err)
	assert.Len(t, got, 2)
	for _, d := range got {
		assert.Equal(t, 3, d.DraftSize, "the unreadable deck still took a seat")
	}

	index, err := b.Index("conf")
	assert.NoError(t, err)
	if !assert.Len(t, index.Drafts, 1) {
		return
	}
	assert.ElementsMatch(t, []storage.IndexedDeck{{ID: 1}, {ID: 2}}, index.Drafts[0].Decks)
}

func TestFileGetSnapshot(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	snapPath := filepath.Join(root, "data/conf/0001_2024-01-01/cube-snapshot.json")
	if err := os.WriteFile(snapPath, []byte(`{"cards":[{"name":"Lightning Bolt"}]}`), 0o644); err != nil {
		t.Fatalf("write cube-snapshot.json: %v", err)
	}

	got, err := New(nil).GetSnapshot("conf", 1)
	assert.NoError(t, err)
	assert.Len(t, got.Cards, 1)
	assert.Equal(t, "Lightning Bolt", got.Cards[0].Name)
}

func TestFileGetSnapshotMissing(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)

	_, err := New(nil).GetSnapshot("conf", 1)
	assert.ErrorIs(t, err, storage.ErrDeckNotFound)
}

// writeRules writes a rules file with one package of the given name to
// data/<dir>/cube-rules.json under the working directory.
func writeRules(t *testing.T, dir, pkg string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join("data", dir), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	rules := design.DesignMapConfig{Packages: []design.Package{{Name: pkg}}}
	data, err := json.Marshal(rules)
	if err != nil {
		t.Fatalf("marshal rules: %v", err)
	}
	if err := os.WriteFile(filepath.Join("data", dir, "cube-rules.json"), data, 0o644); err != nil {
		t.Fatalf("write rules: %v", err)
	}
}

// chdirTemp moves the test into a fresh temp directory, the working
// directory the file backend resolves data/ from.
func chdirTemp(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func TestGetRules_FallsBackToGlobal(t *testing.T) {
	chdirTemp(t)
	writeRules(t, "global", "Shared")
	got, err := New(nil).GetRules("x")
	assert.NoError(t, err)
	assert.Equal(t, "Shared", got.Packages[0].Name)
}

func TestGetRules_PrefersOwnFile(t *testing.T) {
	chdirTemp(t)
	writeRules(t, "global", "Shared")
	writeRules(t, "x", "Own")
	got, err := New(nil).GetRules("x")
	assert.NoError(t, err)
	assert.Equal(t, "Own", got.Packages[0].Name)
}

func TestPutRules_WritesGlobalWithoutOwnFile(t *testing.T) {
	chdirTemp(t)
	writeRules(t, "global", "Shared")
	b := New(nil)
	assert.NoError(t, b.PutRules("x", &design.DesignMapConfig{Packages: []design.Package{{Name: "Edited"}}}))

	got, err := b.GetRules("global")
	assert.NoError(t, err)
	assert.Equal(t, "Edited", got.Packages[0].Name)
	_, err = os.Stat("data/x/cube-rules.json")
	assert.True(t, os.IsNotExist(err), "no per-cube file is created")
}

func TestPutRules_KeepsOwnFile(t *testing.T) {
	chdirTemp(t)
	writeRules(t, "global", "Shared")
	writeRules(t, "x", "Own")
	b := New(nil)
	assert.NoError(t, b.PutRules("x", &design.DesignMapConfig{Packages: []design.Package{{Name: "Edited"}}}))

	own, err := b.GetRules("x")
	assert.NoError(t, err)
	assert.Equal(t, "Edited", own.Packages[0].Name)
	global, err := b.GetRules("global")
	assert.NoError(t, err)
	assert.Equal(t, "Shared", global.Packages[0].Name, "the global file is untouched")
}

// TestPutRules_ReadersNeverSeeAPartialFile rewrites a large rules file while
// another goroutine reads it, as a save does while other pages load the rules.
func TestPutRules_ReadersNeverSeeAPartialFile(t *testing.T) {
	chdirTemp(t)
	writeRules(t, "global", "Shared")
	backend := New(nil)
	rules := &design.DesignMapConfig{}
	for i := range 3000 {
		rules.Groups = append(rules.Groups, design.Group{Name: fmt.Sprintf("Group %d", i), Conditions: []string{"t:creature"}})
	}

	// Read until the writes finish, keeping the first error a reader sees.
	done := make(chan struct{})
	readErr := make(chan error, 1)
	go func() {
		defer close(readErr)
		for {
			select {
			case <-done:
				return
			default:
			}
			if _, err := backend.GetRules("global"); err != nil {
				readErr <- err
				return
			}
		}
	}()

	for range 100 {
		assert.NoError(t, backend.PutRules("global", rules))
	}
	close(done)
	assert.NoError(t, <-readErr, "a reader saw a partly written rules file")
}

func TestOverrides_RoundTrip(t *testing.T) {
	chdirTemp(t)
	if err := os.MkdirAll("data/x", 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	b := New(nil)
	ov := design.PackageOverrides{On: []string{"Cauldron"}, Off: []string{"Snow"}}
	assert.NoError(t, b.PutOverrides("x", ov))
	got, err := b.GetOverrides("x")
	assert.NoError(t, err)
	assert.Equal(t, ov, got)

	_, err = os.Stat("data/x/package-overrides.json")
	assert.NoError(t, err)
}

func TestOverrides_MissingFileIsEmpty(t *testing.T) {
	chdirTemp(t)
	got, err := New(nil).GetOverrides("x")
	assert.NoError(t, err)
	assert.Equal(t, design.PackageOverrides{}, got)
}

func TestOverrides_NewCubeWithoutDirectory(t *testing.T) {
	chdirTemp(t)
	b := New(nil)
	assert.NoError(t, b.PutOverrides("fresh", design.PackageOverrides{On: []string{"Cauldron"}}), "a cube with no data directory yet can still force a package")
	got, err := b.GetOverrides("fresh")
	assert.NoError(t, err)
	assert.Equal(t, []string{"Cauldron"}, got.On)
}

// TestGetSnapshot_RereadsRewrittenFile checks that a snapshot saved again,
// such as a rebuilt one, is read fresh rather than served from memory.
func TestGetSnapshot_RereadsRewrittenFile(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	draft, err := drafts.Find(filepath.Join("data", "conf"), 1)
	if err != nil {
		t.Fatalf("find draft: %v", err)
	}
	b := New(nil)

	if err := draft.SaveSnapshot(&types.Cube{Cards: []types.Card{{Name: "Old"}}}); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	got, err := b.GetSnapshot("conf", 1)
	assert.NoError(t, err)
	assert.Equal(t, "Old", got.Cards[0].Name)

	if err := draft.SaveSnapshot(&types.Cube{Cards: []types.Card{{Name: "New"}, {Name: "Newer"}}}); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	got, err = b.GetSnapshot("conf", 1)
	assert.NoError(t, err)
	assert.Len(t, got.Cards, 2)
}

// TestGetSnapshot_CallersGetTheirOwnCopy checks that changing a returned
// snapshot doesn't change what the next caller reads.
func TestGetSnapshot_CallersGetTheirOwnCopy(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeConfFixture(t, root)
	draft, err := drafts.Find(filepath.Join("data", "conf"), 1)
	if err != nil {
		t.Fatalf("find draft: %v", err)
	}
	if err := draft.SaveSnapshot(&types.Cube{Cards: []types.Card{{Name: "Kept"}}}); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	b := New(nil)
	first, err := b.GetSnapshot("conf", 1)
	assert.NoError(t, err)
	first.Cards[0].Name = "Changed"
	first.Cards = append(first.Cards, types.Card{Name: "Extra"})

	again, err := b.GetSnapshot("conf", 1)
	assert.NoError(t, err)
	assert.Equal(t, []types.Card{{Name: "Kept"}}, again.Cards)
}
