//go:build ocr_cv

package ocr

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/types"
)

func TestKeptMatches_EveryCardFailingIsAnError(t *testing.T) {
	failed := errors.New("tesseract failed: exit status 1")
	_, err := keptMatches([]cardOCR{{err: failed}, {err: failed}})
	assert.ErrorIs(t, err, failed)
}

func TestKeptMatches_SomeCardsFailingKeepsTheRest(t *testing.T) {
	bolt := MatchResult{DetectedText: "Lightning Bolt", Band: ConfidenceHigh}
	got, err := keptMatches([]cardOCR{{err: errors.New("tesseract failed")}, {result: bolt}})
	require.NoError(t, err)
	assert.Equal(t, []MatchResult{bolt}, got)
}

func TestKeptMatches_NothingToReadIsNotAnError(t *testing.T) {
	got, err := keptMatches(nil)
	require.NoError(t, err)
	assert.Empty(t, got)

	got, err = keptMatches([]cardOCR{{empty: true}, {result: MatchResult{Band: ConfidenceUnmatched}}})
	require.NoError(t, err, "blank strips and unmatched text are results, not failures")
	assert.Empty(t, got)
}

func TestDetectAndMatch_MissingTesseractIsAnError(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := DetectAndMatch(filepath.Join(t.TempDir(), "deck-1.jpg"), &types.Cube{}, DetectOptions{})
	assert.ErrorContains(t, err, "tesseract binary not found")
}
