package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/cubes"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// coverSource is a CubeSource that hands back one fixed cube, or one fixed
// error, for every cube id.
type coverSource struct {
	cube *types.Cube
	err  error
}

// Current returns the source's fixed cube or error.
func (s coverSource) Current(string) (*types.Cube, error) {
	return s.cube, s.err
}

// Refresh returns the source's fixed cube or error.
func (s coverSource) Refresh(string) (*types.Cube, error) {
	return s.cube, s.err
}

// serveCover runs GET /api/plain/cover against src and returns the recorder.
func serveCover(t *testing.T, src types.CubeSource) *httptest.ResponseRecorder {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("data", 0o755))
	regFile := filepath.Join("data", "cubes.json")
	require.NoError(t, os.WriteFile(regFile, []byte(`{"cubes":[{"id":"plain","name":"Plain"}]}`), 0o644))
	reg, err := cubes.Load(regFile)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle("GET /api/{cube}/cover", WithCube(reg, CubeCoverHandler(src)))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/plain/cover", nil))
	return rec
}

func TestCubeCoverHandlerServesTheCover(t *testing.T) {
	cover := &types.CubeCover{Image: "https://example.test/a.webp", Artist: "Joan Jett", Card: "Celestial Colonnade"}
	rec := serveCover(t, coverSource{cube: &types.Cube{Cover: cover}})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"image":"https://example.test/a.webp","artist":"Joan Jett","card":"Celestial Colonnade"}`, rec.Body.String())
}

func TestCubeCoverHandlerGivesNullForACubeWithoutCubeCobra(t *testing.T) {
	src := coverSource{err: fmt.Errorf("cube %q: %w", "plain", cubes.ErrNoCubeCobra)}
	rec := serveCover(t, src)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `null`, rec.Body.String())
}

func TestCubeCoverHandlerReportsAFailedFetch(t *testing.T) {
	// Any other error is CubeCobra failing, which the UI should hear about.
	rec := serveCover(t, coverSource{err: errors.New("cubecobra down")})
	assert.Equal(t, http.StatusBadGateway, rec.Code)
}
