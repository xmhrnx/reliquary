package ui

import "github.com/xmhrnx/giode/v2"

// emptyState fills an empty screen with a mark, a line saying what goes
// here and a hint on how to start.
func emptyState(icon, title, hint string) giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 14, Padding: giode.Inset{Top: 56, Bottom: 40, Left: 32, Right: 32}},
		giode.Box(giode.Styles{Width: 92, Height: 92, BorderRadius: 18, Background: "theme.primarySoft",
			Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			glyph(icon, 40, "theme.primary")),
		giode.Text(title, styleTitle.With(giode.Styles{TextAlign: giode.TextAlignCenter})),
		giode.Text(hint, styleBody.With(giode.Styles{Color: "theme.muted", TextAlign: giode.TextAlignCenter, MaxWidth: 300})),
	)
}
