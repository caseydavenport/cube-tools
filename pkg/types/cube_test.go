package types

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeCubeFile(t *testing.T, path, body string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
}

func TestLoadCubeCountsCopies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cube-snapshot.json")
	writeCubeFile(t, path, `{
		"cards": [
			{"name": "Lightning Bolt"},
			{"name": "Counterspell"},
			{"name": "Plains"},
			{"name": "Plains"}
		]
	}`)

	c, err := LoadCube(path)
	require.NoError(t, err)
	require.Equal(t, 3, len(c.Names()))
	numCopies := map[string]int{
		"lightning bolt": 1,
		"counterspell":   1,
		"plains":         2,
	}
	require.Equal(t, numCopies, c.CopiesByName())
}

func TestCopiesByNameLowercasesNonASCII(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cube-snapshot.json")
	writeCubeFile(t, path, `{
		"cards": [
			{"name": "Lim-Dûl's Vault"},
			{"name": "Jötun Grunt"}
		]
	}`)
	c, err := LoadCube(path)
	require.NoError(t, err)
	numCopies := map[string]int{
		"lim-dûl's vault": 1,
		"jötun grunt":     1,
	}
	require.Equal(t, numCopies, c.CopiesByName())
}

func TestLoadCube_ParseError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cube.json")
	writeCubeFile(t, path, "{not json}")
	_, err := LoadCube(path)
	require.ErrorContains(t, err, path)
}

// TestCheckDraftConcurrent checks one shared cube from many goroutines at
// once, the way concurrent import requests do. Run it with -race.
func TestCheckDraftConcurrent(t *testing.T) {
	c := &Cube{Cards: []Card{{Name: "Lightning Bolt"}, {Name: "Plains"}, {Name: "Plains"}}}
	draft := []CountedCard{{Name: "Lightning Bolt", Count: 1}}

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			check := c.CheckDraft(draft)
			assert.Equal(t, 3, check.CubeTotal)
		}()
	}
	wg.Wait()
}
