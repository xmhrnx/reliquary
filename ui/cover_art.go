package ui

import "github.com/xmhrnx/giode/v2"

// coverArt fills its box with a container's cover image or, without
// one, a plain tile with the container's mark in its group's color.
func coverArt(s *Shell, cover string, sealIndex int, icon string, size int) giode.Element {
	if img := s.images.get(cover); img != nil {
		return giode.Image(img, giode.Styles{Width: -1, Height: -1, Fit: giode.FitCover})
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.raised", Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		glyph(icon, size, sealOf(sealIndex)))
}
