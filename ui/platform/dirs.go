package platform

import (
	"os"
	"path/filepath"

	gioapp "gioui.org/app"
)

// Dirs are the folders the app works in, all private to it.
type Dirs struct {
	// Data holds the fallback key.
	Data string
	// Vault holds the sealed index and blobs.
	Vault string
	// Open holds decrypted copies handed to the media player or another
	// app. It's emptied on start, on lock and when a viewer closes.
	Open string
}

// AppDirs returns the app's folders, creating them.
func AppDirs() (Dirs, error) {
	base, err := gioapp.DataDir()
	if err != nil {
		return Dirs{}, err
	}
	data := filepath.Join(base, "reliquary")
	d := Dirs{Data: data, Vault: filepath.Join(data, "vault"), Open: filepath.Join(data, "open")}
	for _, p := range []string{d.Data, d.Vault, d.Open} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			return Dirs{}, err
		}
	}
	return d, nil
}

// ClearOpen removes every decrypted copy.
func (d Dirs) ClearOpen() error {
	entries, err := os.ReadDir(d.Open)
	if err != nil {
		return err
	}
	var first error
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(d.Open, e.Name())); err != nil && first == nil {
			first = err
		}
	}
	return first
}
