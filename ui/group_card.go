package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// groupCard is a group on the home screen: its cover (or its mark)
// above its name and what it holds.
func groupCard(s *Shell, g vault.Group) giode.Element {
	counts := countsLabel(s.vault.CountsOf(g.ID))
	name := vault.DisplayName(vault.Container{Name: g.Name})
	id := g.ID
	p := giode.Keyed("group-card", g.ID, func() *giode.PressableElement { return giode.Pressable(nil) })
	return p.Label(name).
		OnClick(func(giode.ClickEvent) { s.openContainer(id) }).
		OnLongPress(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		OnSecondaryClick(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		Content(func(st giode.PressState) giode.Element {
			border := hairline
			if st.Pressed || st.Hovered {
				border = "theme.border"
			}
			text := []giode.Element{}
			if trimmed(g.Name) != "" {
				text = append(text, giode.Text(g.Name, styleLabel.With(giode.Styles{FontSize: 15, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})))
			}
			text = append(text, giode.Text(counts, styleCaption.With(giode.Styles{MaxLines: 1})))
			return giode.Stack(giode.Styles{Width: -1, Background: "theme.surface", BorderRadius: cardRadius, BorderWidth: 1, BorderColor: border,
				Overflow: giode.OverflowHidden},
				giode.Box(giode.Styles{Width: -1, AspectRatio: 1.45}, coverArt(s, g.Cover, g.Seal, "layers", 30)),
				giode.Stack(giode.Styles{Width: -1, Gap: 2, Padding: giode.SymmetricInset(12, 10)}, text...),
			)
		})
}
