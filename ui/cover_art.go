package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// coverArt fills its box with a container's cover image, or with its
// seal: a gradient in the group's color with the name's first letter.
func coverArt(s *Shell, cover string, sealIndex int, name string, monoSize int) giode.Element {
	if img := s.images.get(cover); img != nil {
		return giode.Image(img, giode.Styles{Width: -1, Height: -1, Fit: giode.FitCover})
	}
	sl := sealOf(sealIndex)
	return giode.Box(giode.Styles{Width: -1, Height: -1, BackgroundGradient: giode.Linear(155, giode.Color(sl.to), giode.Color(sl.from)),
		Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		giode.Box(giode.Styles{Position: giode.PositionAbsolute, Top: -18, Right: -18, Width: 96, Height: 96, BorderRadius: 99,
			BorderWidth: 10, BorderColor: giode.Mix("#FFFFFF", giode.Color(sl.to), 0.07)}),
		mark(name, monoSize),
	)
}

// mark is the name's first letter, or a picture mark for a container
// without a name.
func mark(name string, size int) giode.Element {
	if m := monogram(name); m != "" {
		return giode.Text(m, giode.Styles{FontSize: properties.FontSize(size), FontWeight: giode.FontWeightBold, Color: onSeal, Opacity: 0.92})
	}
	return glyph("cover", size, onSeal)
}
