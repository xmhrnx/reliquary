package ui

import "github.com/xmhrnx/giode/v2"

// pageBanner places the progress banner above a screen's list while a
// job runs, lined up with the list's content.
func pageBanner(p jobProgress, pad int) giode.Element {
	if !p.active {
		return giode.Box(giode.Styles{Display: giode.DisplayNone})
	}
	return giode.Stack(giode.Styles{Width: -1, Align: giode.AlignCenter},
		giode.Box(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: pad, Right: pad}}, importBanner(p)))
}
