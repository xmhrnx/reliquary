package ui

import "github.com/xmhrnx/giode/v2"

// searchToolbar is the row under a screen's header: the search field
// and the button that picks the order, pad from the sides.
func searchToolbar(pad int, search *SearchBar, sort *giode.IconButtonElement) giode.Element {
	return giode.Row(giode.Styles{Width: -1, MaxWidth: maxContent, Align: giode.AlignCenter, Gap: 8, Wrap: giode.WrapNoWrap,
		Padding: giode.Inset{Left: pad, Right: pad, Top: 4, Bottom: 8}},
		search.View(),
		giode.Box(giode.Styles{Width: 48, Height: 48, Background: "theme.surface", BorderRadius: 14, BorderWidth: 1, BorderColor: hairline,
			Align: giode.AlignCenter, Justify: giode.JustifyCenter}, sort),
	)
}
