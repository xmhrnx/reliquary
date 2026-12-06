package ui

import "github.com/xmhrnx/giode/v2"

// centered places an element in the middle of the space it's given.
func centered(el giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter}, el)
}
