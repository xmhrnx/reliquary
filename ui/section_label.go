package ui

import "github.com/xmhrnx/giode/v2"

// sectionLabel heads a group of tiles or settings.
func sectionLabel(text string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.Inset{Top: 18, Bottom: 8, Left: 4}},
		giode.Text(text, styleEyebrow.With(giode.Styles{Color: "theme.muted"})))
}
