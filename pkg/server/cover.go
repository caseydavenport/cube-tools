package server

import (
	"errors"
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/cubes"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// CubeCoverHandler serves GET /api/{cube}/cover: the cube's CubeCobra cover
// art, its artist and card, read from the source's cached copy of the cube.
// A cube with no CubeCobra id, or no cover set there, gets null, so the UI
// falls back to its plain look.
func CubeCoverHandler(src types.CubeSource) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		c, err := src.Current(CubeFromRequest(r))

		// No CubeCobra id means no cover, which isn't a failure.
		if errors.Is(err, cubes.ErrNoCubeCobra) {
			writeJSON(rw, http.StatusOK, nil)
			return
		}
		if err != nil {
			logrus.WithError(err).Error("Failed to load cube cover from Cube Cobra")
			http.Error(rw, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(rw, http.StatusOK, c.Cover)
	})
}
