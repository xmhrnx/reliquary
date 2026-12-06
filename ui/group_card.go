package ui

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// groupCard is a group on the home screen: its cover filling a tall
// card, with the name and what it holds over a shade at the bottom.
func groupCard(s *Shell, g vault.Group) giode.Element {
	counts := countsLabel(s.vault.CountsOf(g.ID))
	name := vault.DisplayName(vault.Container{Name: g.Name})
	p := giode.Keyed("group-card", g.ID, func() *giode.PressableElement {
		return giode.Pressable(nil)
	})
	id := g.ID
	return p.Label(name).
		OnClick(func(giode.ClickEvent) { s.openContainer(id) }).
		OnLongPress(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		OnSecondaryClick(func(giode.ClickEvent) { s.containerActions.Open(id) }).
		Content(func(st giode.PressState) giode.Element {
			scale := float32(1)
			if st.Pressed {
				scale = 0.97
			}
			return giode.Box(giode.Styles{Width: -1, AspectRatio: 0.82, BorderRadius: cardRadius, Overflow: giode.OverflowHidden,
				BoxShadow: softShadow, Transform: giode.Transform{Scale: scale},
				Transition: giode.StyleTransition{Duration: 140 * time.Millisecond}},
				coverArt(s, g.Cover, g.Seal, g.Name, 44),
				giode.Box(giode.Styles{Position: giode.PositionAbsolute, Left: giode.Flush, Right: giode.Flush, Bottom: giode.Flush,
					BackgroundGradient: giode.Linear(180, "#00000000", "#000000C8"),
					Padding:            giode.Inset{Top: 34, Left: 14, Right: 14, Bottom: 14}},
					giode.Stack(giode.Styles{Gap: 3, Width: -1}, cardCaption(g.Name, counts)...)),
			).Animate("group-" + id)
		})
}

// cardCaption is a card's name and counts; a group with only a cover
// shows just its counts.
func cardCaption(name, counts string) []giode.Element {
	var kids []giode.Element
	if trimmed(name) != "" {
		kids = append(kids, giode.Text(name, giode.Styles{FontSize: 16, FontWeight: giode.FontWeightSemiBold, Color: onSeal,
			MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}))
	}
	return append(kids, giode.Text(counts, giode.Styles{FontSize: 12.5, Color: giode.Mix("#000000", onSeal, 0.22), MaxLines: 1}))
}
