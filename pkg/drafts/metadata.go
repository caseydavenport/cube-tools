package drafts

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/caseydavenport/cube-tools/pkg/atomicfile"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// metadataFile is the name of a draft's metadata file.
const metadataFile = "metadata.json"

// loadMetadata reads a draft directory's metadata.json. A missing file gives
// zero-valued metadata and no error, so callers can tell a directory that
// isn't a draft from one whose metadata is broken.
func loadMetadata(dir string) (*types.DraftMetadata, error) {
	bs, err := os.ReadFile(filepath.Join(dir, metadataFile))
	if os.IsNotExist(err) {
		return &types.DraftMetadata{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := &types.DraftMetadata{}
	if err := json.Unmarshal(bs, m); err != nil {
		return nil, err
	}
	return m, nil
}

// SaveMetadata writes the draft's metadata to its metadata.json. The write is
// atomic, so a crash never leaves a half-written file that would drop the
// draft from List.
func (d Draft) SaveMetadata() error {
	bs, err := json.MarshalIndent(d.DraftMetadata, "", " ")
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(d.Dir, metadataFile), bs)
}
