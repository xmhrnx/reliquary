// Package glyphs embeds the app's icons, drawn for it on a 24-unit
// grid.
package glyphs

import "embed"

// FS holds one SVG per icon, named after the file.
//
//go:embed *.svg
var FS embed.FS
