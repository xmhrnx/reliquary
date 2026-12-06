package ui

import "github.com/xmhrnx/giode/v2"

// topBar is a screen's header: an optional leading button, a title
// with an eyebrow above it, and trailing actions.
func topBar(leading giode.Element, eyebrow, title string, actions ...giode.Element) giode.Element {
	heading := []giode.Element{}
	if eyebrow != "" {
		heading = append(heading, giode.Text(eyebrow, styleEyebrow.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})))
	}
	heading = append(heading, giode.Text(title, styleTitle.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})))
	kids := []giode.Element{}
	if leading != nil {
		kids = append(kids, leading)
	}
	kids = append(kids, giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2}, heading...))
	kids = append(kids, actions...)
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 6, Wrap: giode.WrapNoWrap,
		Padding: giode.Inset{Top: 10, Bottom: 10, Left: 10, Right: 10}}, kids...)
}
