package ui

import "github.com/xmhrnx/giode/v2"

// newRoundButton is a ghost icon button with a screen-reader label,
// used in top bars.
func newRoundButton(icon, label string, onClick func()) *giode.IconButtonElement {
	return giode.IconButton(glyph(icon, 22, "theme.text"),
		giode.Styles{Background: "theme.text", Color: "theme.text", BorderRadius: 99, Padding: giode.UniformInset(9)}).
		Variant(giode.IconButtonGhost).Label(label).OnClick(onClick)
}
