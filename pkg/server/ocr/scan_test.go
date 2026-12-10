package ocr

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/caseydavenport/cube-tools/pkg/drafts"
	ocrpkg "github.com/caseydavenport/cube-tools/pkg/ocr"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// scanFakeDetector is stateless so the worker pool can call it concurrently
// without racing on shared fields.
type scanFakeDetector struct{}

func (scanFakeDetector) DetectPhoto(_ string, _ *types.Cube, _ string) ([]ocrpkg.MatchResult, error) {
	return []ocrpkg.MatchResult{
		{
			DetectedText: "Brainstom",
			Band:         ocrpkg.ConfidenceHigh,
			Candidates:   []ocrpkg.Candidate{{Name: "Brainstorm", Score: 0.92}},
			Bbox:         ocrpkg.Bbox{X: 5, Y: 6, Width: 7, Height: 8},
		},
	}, nil
}

func (scanFakeDetector) MatchRegion(_ string, box ocrpkg.Bbox, _ *types.Cube) (ocrpkg.MatchResult, error) {
	return ocrpkg.MatchResult{Bbox: box}, nil
}

// emptyDetector finds no cards in any photo.
type emptyDetector struct {
	scanFakeDetector
}

func (emptyDetector) DetectPhoto(string, *types.Cube, string) ([]ocrpkg.MatchResult, error) {
	return nil, nil
}

func startScan(t *testing.T, root string, draft drafts.Draft) {
	t.Helper()
	startScanWith(t, scanFakeDetector{}, root, draft)
}

func startScanWith(t *testing.T, det Detector, root string, draft drafts.Draft) {
	t.Helper()
	h := ScanStartHandler(det, root)
	r := draftReq(t, "POST", "/scan", draft)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("scan start status = %draft body=%s", w.Code, w.Body.String())
	}
}

func waitScanDone(t *testing.T, draftID int) scanStatus {
	t.Helper()
	for range 200 {
		scanJobsMu.Lock()
		j := scanJobs[scanKey("polyverse", draftID)]
		scanJobsMu.Unlock()
		if j != nil {
			if st := j.status(); st.State == scanDone {
				return st
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("scan did not finish in time")
	return scanStatus{}
}

func TestScanFillsSession(t *testing.T) {
	root := t.TempDir()
	draft := setupCube(t, root)
	checkin := "img/p3/checkin-1.jpg"
	deck := "img/p3/deck-1.jpg"
	writeFile(t, filepath.Join(draft.Dir, checkin), "x")
	writeFile(t, filepath.Join(draft.Dir, deck), "x")

	startScan(t, root, draft)
	st := waitScanDone(t, draft.ID)
	if st.Total != 2 {
		t.Fatalf("total = %draft, want 2", st.Total)
	}

	s, err := LoadSession(draft)
	if err != nil {
		t.Fatal(err)
	}
	pw := s.Players["p3"]
	if pw == nil {
		t.Fatalf("p3 has no work: %+v", s.Players)
	}
	if len(pw.Boxes[checkin]) != 1 || pw.Boxes[checkin][0].Chosen != "Brainstorm" {
		t.Fatalf("pool boxes = %+v", pw.Boxes)
	}
	if len(pw.DeckBoxes[deck]) != 1 || pw.DeckBoxes[deck][0].Chosen != "Brainstorm" {
		t.Fatalf("deck boxes = %+v", pw.DeckBoxes)
	}
}

// A scan that finds no cards saves nothing, so the player still reads as
// unstarted rather than in progress with no work to show.
func TestScanFindingNothingLeavesPlayerUnstarted(t *testing.T) {
	root := t.TempDir()
	draft := setupCube(t, root)
	writeFile(t, filepath.Join(draft.Dir, "img/p3/checkin-1.jpg"), "x")

	startScanWith(t, emptyDetector{}, root, draft)
	waitScanDone(t, draft.ID)

	s, err := LoadSession(draft)
	if err != nil {
		t.Fatal(err)
	}
	if got := playerStatus(s.Players["p3"], false); got != statusUnstarted {
		t.Fatalf("status = %s, want %s; work = %+v", got, statusUnstarted, s.Players["p3"])
	}
}

// A photo that already has boxes (scanned or hand-corrected) must be left alone:
// the worklist skips it, so a re-run never re-detects or clobbers it.
func TestScanSkipsExistingBoxes(t *testing.T) {
	root := t.TempDir()
	draft := setupCube(t, root)
	checkin := "img/p3/checkin-1.jpg"
	deck := "img/p3/deck-1.jpg"
	writeFile(t, filepath.Join(draft.Dir, checkin), "x")
	writeFile(t, filepath.Join(draft.Dir, deck), "x")

	// Seed the pool photo with a hand-corrected box.
	manual := Box{ID: checkin + ":0", Status: "high", Chosen: "Ponder", Bbox: ocrpkg.Bbox{X: 1, Y: 2, Width: 3, Height: 4}}
	seed := &Session{
		DraftID: draft.ID,
		Players: map[string]*PlayerWork{
			"p3": {Boxes: map[string][]Box{checkin: {manual}}},
		},
	}
	if err := seed.Save(draft); err != nil {
		t.Fatal(err)
	}

	startScan(t, root, draft)
	st := waitScanDone(t, draft.ID)

	// Only the deck photo is unscanned, so the worklist should be just that one.
	if st.Total != 1 {
		t.Fatalf("total = %draft, want 1 (only the unscanned deck photo)", st.Total)
	}

	s, err := LoadSession(draft)
	if err != nil {
		t.Fatal(err)
	}
	pw := s.Players["p3"]
	if len(pw.Boxes[checkin]) != 1 || pw.Boxes[checkin][0].Chosen != "Ponder" {
		t.Fatalf("hand-corrected box was overwritten: %+v", pw.Boxes[checkin])
	}
	if len(pw.DeckBoxes[deck]) != 1 {
		t.Fatalf("deck photo not scanned: %+v", pw.DeckBoxes)
	}
}
