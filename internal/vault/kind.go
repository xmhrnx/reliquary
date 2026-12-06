package vault

import (
	"mime"
	"path/filepath"
	"strings"
)

// Kind is how an item is shown.
type Kind int

const (
	KindFile Kind = iota
	KindImage
	KindVideo
	KindAudio
	KindText
	KindPDF
)

// textExts are extensions shown as text whatever their MIME type says.
var textExts = map[string]bool{
	".txt": true, ".md": true, ".markdown": true, ".csv": true, ".tsv": true, ".json": true,
	".log": true, ".xml": true, ".yaml": true, ".yml": true, ".toml": true, ".ini": true,
	".go": true, ".py": true, ".js": true, ".ts": true, ".html": true, ".css": true, ".sh": true,
}

// KindOf classifies a MIME type, falling back to the name's extension.
func KindOf(mimeType, name string) Kind {
	ext := strings.ToLower(filepath.Ext(name))
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = mime.TypeByExtension(ext)
	}
	mt, _, _ := mime.ParseMediaType(mimeType)
	switch {
	case strings.HasPrefix(mt, "image/"):
		return KindImage
	case strings.HasPrefix(mt, "video/"):
		return KindVideo
	case strings.HasPrefix(mt, "audio/"):
		return KindAudio
	case mt == "application/pdf":
		return KindPDF
	case strings.HasPrefix(mt, "text/"), textExts[ext]:
		return KindText
	}
	return KindFile
}

// IsMarkdown reports whether a text item should be rendered as
// Markdown.
func IsMarkdown(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".md" || ext == ".markdown"
}
