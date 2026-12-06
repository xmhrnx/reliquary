package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// folderTile is a folder in a container's grid: a compact card with
// its cover, or a folder mark in the group's color, beside its name and
// contents.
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
			bg, border := giode.Color("theme.surface"), hairline
			if st.Pressed || st.Hovered {
				bg, border = pressedTint, "theme.border"
			}
			return giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
				Background: bg, BorderRadius: cardRadius, BorderWidth: 1, BorderColor: border, Padding: giode.UniformInset(10)},
				giode.Box(giode.Styles{Width: 44, Height: 44, BorderRadius: tileRadius, Overflow: giode.OverflowHidden},
					coverArt(s, f.Cover, sealIndex, "folder", 24)),
				giode.Stack(giode.Styles{Gap: 2, FlexGrow: 1},
					giode.Text(name, styleLabel.With(giode.Styles{MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
					giode.Text(counts, styleCaption.With(giode.Styles{MaxLines: 1})),
				),
			)
		})
}
