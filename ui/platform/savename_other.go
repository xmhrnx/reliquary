//go:build !android

package platform

// knownExtension is Android's concern: other systems' save dialogs take
// any name.
func knownExtension(string) bool { return true }
