package files

import (
	"os"
	"path/filepath"
)

// Keep the previous file until the entire replacement is ready in the same directory.
func replace(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".vyshpos-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
