// Package atomicfile writes files so that a reader, or a crash mid-write,
// never sees half a file.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

// Write replaces the file at path with data. It writes a temporary file beside
// path and renames it into place, so readers see either the old contents or
// the new, never part. The file ends up readable by everyone (0644), and the
// directory must already exist.
func Write(path string, data []byte) error {
	// The temp file sits in the same directory, since a rename is only atomic
	// within one filesystem.
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}

	// Write the temp file and flush it to disk, removing it on failure. Without
	// the flush, a power cut after the rename could leave an empty file.
	if _, err := tmp.Write(data); err != nil {
		closeAndRemove(tmp)
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		closeAndRemove(tmp)
		return fmt.Errorf("sync %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		removeTemp(tmp.Name())
		return fmt.Errorf("write %s: %w", path, err)
	}

	// CreateTemp makes the file private to its owner, so open it up to match
	// an ordinary write before it takes the real file's place.
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		removeTemp(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		removeTemp(tmp.Name())
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// closeAndRemove discards a temporary file after a failed write.
func closeAndRemove(f *os.File) {
	if err := f.Close(); err != nil {
		logrus.WithError(err).WithField("file", f.Name()).Warn("Failed to close temporary file")
	}
	removeTemp(f.Name())
}

// removeTemp deletes a temporary file, logging rather than returning a
// failure since the caller is already returning the error that matters.
func removeTemp(path string) {
	if err := os.Remove(path); err != nil {
		logrus.WithError(err).WithField("file", path).Warn("Failed to remove temporary file")
	}
}
