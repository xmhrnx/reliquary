package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/ui/art"
)

// privacyCover replaces the whole window while the app isn't in front,
// so the app switcher and anyone looking see only the mark.
func privacyCover() giode.Element {
	return centered(giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.background", Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		giode.Image(art.Crest(), giode.Styles{Width: 56, Height: 72, Fit: giode.FitContain})))
}
