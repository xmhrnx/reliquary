package ui

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/reliquary/internal/vault"
)

// humanSize formats a byte count the way file managers do.
func humanSize(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "kMGTPE"[exp])
}

// countsLabel describes what a container holds: "3 folders · 12 items".
func countsLabel(c vault.Counts) string {
	var parts []string
	if c.Folders > 0 {
		parts = append(parts, plural(c.Folders, "folder", "folders"))
	}
	if c.Items > 0 || c.Folders == 0 {
		parts = append(parts, plural(c.Items, "item", "items"))
	}
	return strings.Join(parts, " · ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// kindGlyph is the icon for a kind of item.
func kindGlyph(k vault.Kind) string {
	switch k {
	case vault.KindImage:
		return "image"
	case vault.KindVideo:
		return "video"
	case vault.KindAudio:
		return "audio"
	case vault.KindText:
		return "note"
	case vault.KindPDF:
		return "pdf"
	}
	return "file"
}

// kindLabel names a kind of item.
func kindLabel(k vault.Kind) string {
	switch k {
	case vault.KindImage:
		return "Photo"
	case vault.KindVideo:
		return "Video"
	case vault.KindAudio:
		return "Audio"
	case vault.KindText:
		return "Text"
	case vault.KindPDF:
		return "PDF"
	}
	return "File"
}

// monogram is the first letter of a name, for seals without a cover.
func monogram(name string) string {
	for _, r := range strings.TrimSpace(name) {
		return strings.ToUpper(string(r))
	}
	return ""
}

func trimmed(s string) string { return strings.TrimSpace(s) }
