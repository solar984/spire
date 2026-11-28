// Package configfile provides the file operations shared by Spire's config writers.
package configfile

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Replace publishes complete contents beside the existing file before renaming.
func Replace(path string, data []byte, original fs.FileInfo, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := preserveOwner(tmp, original); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
