package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caseydavenport/cube-tools/pkg/types"
)

// cubeWithCover is a cube export whose cover art is a lowercase-labeled
// printing of a maybeboard card.
const cubeWithCover = `{
	"cards": {
		"mainboard": [{"details": {"name": "Monastery Mentor"}}],
		"maybeboard": [{"details": {"name": "Celestial Colonnade"}}]
	},
	"image": {
		"uri": "https://example.test/art_crop.webp",
		"artist": "Joan Jett",
		"imageName": "celestial colonnade [eos-142]"
	}
}`

func TestCoverNamesTheCardFromTheCubeLists(t *testing.T) {
	cube := ccCubeJSON{
		Cards: ccBoards{Maybeboard: []ccCubeCard{{Details: ccHydratedCard{Name: "Celestial Colonnade"}}}},
		Image: ccCoverImage{URI: "https://example.test/a.webp", Artist: "Joan Jett", ImageName: "celestial colonnade [eos-142]"},
	}
	want := &types.CubeCover{Image: "https://example.test/a.webp", Artist: "Joan Jett", Card: "Celestial Colonnade"}
	assert.Equal(t, want, cube.cover())
}

func TestCoverLeavesACardOffTheListsUnnamed(t *testing.T) {
	// The art's card isn't on either list, so there's no proper name to use.
	cube := ccCubeJSON{
		Cards: ccBoards{Mainboard: []ccCubeCard{{Details: ccHydratedCard{Name: "Monastery Mentor"}}}},
		Image: ccCoverImage{URI: "https://example.test/a.webp", Artist: "Joan Jett", ImageName: "celestial colonnade [eos-142]"},
	}
	cover := cube.cover()
	require.NotNil(t, cover)
	assert.Empty(t, cover.Card)
	assert.Equal(t, "Joan Jett", cover.Artist)
}

func TestCoverIsNilWithoutArt(t *testing.T) {
	cube := ccCubeJSON{Image: ccCoverImage{Artist: "Joan Jett", ImageName: "celestial colonnade [eos-142]"}}
	assert.Nil(t, cube.cover())
}

func TestFetchCubeCarriesTheCover(t *testing.T) {
	require.NoError(t, types.LoadOracleData("testdata/oracle-mini.json"))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte(cubeWithCover))
		assert.NoError(t, err)
	}))
	defer srv.Close()

	cube, err := fetchCube(srv.URL, "xyz")
	require.NoError(t, err)
	require.NotNil(t, cube.Cover)
	assert.Equal(t, "Celestial Colonnade", cube.Cover.Card)
	assert.Equal(t, "https://example.test/art_crop.webp", cube.Cover.Image)
}
