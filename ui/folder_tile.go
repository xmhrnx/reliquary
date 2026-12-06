package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// folderTile is a folder in a container's grid: its cover, or a folder
// mark in the group's color, with its name and contents below.
func folderTile(s *Shell, f vault.Folder, sealIndex int) giode.Element {
	name := vault.DisplayName(vault.Container{Name: f.Name})
	counts := countsLabel(s.vault.CountsOf(f.ID))
	id := f.ID
	p := giode.Keyed("folder-tile", f.ID, func() *giode.PressableElement { return giode.Pressable(nil) })
	return p.Label(name).
		OnClick(func(giode.ClickEvent) { s.openContainer(id) }).
		OnLongPress(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		OnSecondaryClick(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		Content(func(st giode.PressState) giode.Element {
			var art giode.Element
			if f.Cover != "" {
				art = coverArt(s, f.Cover, sealIndex, f.Name, 30)
			} else {
				sl := sealOf(sealIndex)
				art = giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.raised",
					Align: giode.AlignCenter, Justify: giode.JustifyCenter},
					glyph("folder", 40, sl.to))
			}
			bg := giode.Color("transparent")
			if st.Pressed {
				bg = pressedTint
			}
			return giode.Stack(giode.Styles{Width: -1, Gap: 8, Background: bg, BorderRadius: tileRadius + 4, Padding: giode.UniformInset(4)},
				giode.Box(giode.Styles{Width: -1, AspectRatio: 1, BorderRadius: tileRadius, Overflow: giode.OverflowHidden,
					BorderWidth: 1, BorderColor: hairline}, art),
				giode.Stack(giode.Styles{Gap: 1, Width: -1, Padding: giode.SymmetricInset(2, 0)},
					giode.Text(name, styleLabel.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
					giode.Text(counts, styleCaption.With(giode.Styles{MaxLines: 1})),
				),
			)
		})
}
