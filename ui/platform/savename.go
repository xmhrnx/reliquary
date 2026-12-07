package platform

import (
	"path/filepath"
	"strings"
)

// fallbackExtensions are tried, in order, for a file whose own
// extension the system can't name a type for: plain binary data, then
// zip, which every Android version knows.
var fallbackExtensions = []string{"bin", "zip"}

// SaveName returns the name to offer the system's save dialog for a
// file called name. Android's dialog asks for a type found from the
// extension; with one it doesn't know (a backup's .reliquary, a file
// with no extension) the request names no type, and no app takes it.
// Such names get an extension the system knows added.
func SaveName(name string) string {
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	if ext != "" && knownExtension(ext) {
		return name
	}
	for _, fb := range fallbackExtensions {
		if knownExtension(fb) {
			return name + "." + fb
		}
	}
	return name
}
