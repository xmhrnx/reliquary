package ui

import (
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// itemTile is an item in a container's grid: a photo's preview, or the
// mark of its kind, with its name and size below.
func itemTile(s *Shell, it vault.Item) giode.Element {
	id := it.ID
	kind := it.Kind()
	p := giode.Keyed("item-tile", it.ID, func() *giode.PressableElement { return giode.Pressable(nil) })
	return p.Label(it.Name).
		OnClick(func(giode.ClickEvent) { s.openItem(id) }).
		OnLongPress(func(giode.ClickEvent) { s.itemActions.Open(id) }).
		OnSecondaryClick(func(giode.ClickEvent) { s.itemActions.Open(id) }).
		Content(func(st giode.PressState) giode.Element {
			bg := giode.Color("transparent")
			if st.Pressed {
				bg = pressedTint
			}
			return giode.Stack(giode.Styles{Width: -1, Gap: 7, Background: bg, BorderRadius: tileRadius + 4, Padding: giode.UniformInset(4)},
				giode.Box(giode.Styles{Width: -1, AspectRatio: 1, BorderRadius: tileRadius, Overflow: giode.OverflowHidden,
					BorderWidth: 1, BorderColor: hairline}, itemArt(s, it, kind)),
				giode.Stack(giode.Styles{Gap: 1, Width: -1, Padding: giode.SymmetricInset(2, 0)},
					giode.Text(it.Name, styleLabel.With(giode.Styles{FontSize: 13, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
					giode.Text(humanSize(it.Size), styleCaption.With(giode.Styles{FontSize: 11.5, MaxLines: 1})),
				),
			)
		})
}

// itemArt is the square picture of an item.
func itemArt(s *Shell, it vault.Item, kind vault.Kind) giode.Element {
	if img := s.images.get(it.Preview); img != nil {
		return giode.Image(img, giode.Styles{Width: -1, Height: -1, Fit: giode.FitCover})
	}
	tint, ink := giode.Color("theme.raised"), giode.Color("theme.muted")
	switch kind {
	case vault.KindVideo, vault.KindAudio:
		tint, ink = "theme.verdigrisSoft", "theme.accent"
	case vault.KindText, vault.KindPDF:
		tint, ink = "theme.brassSoft", "theme.primary"
	}
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(it.Name), "."))
	kids := []giode.Element{glyph(kindGlyph(kind), 34, string(ink))}
	if ext != "" && len(ext) <= 5 {
		kids = append(kids, giode.Text(ext, giode.Styles{FontSize: 10.5, FontWeight: giode.FontWeightSemiBold, Color: ink, LetterSpacing: 1}))
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: tint, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Gap: 6}, kids...)
}
