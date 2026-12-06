package ui

import "github.com/xmhrnx/giode/v2"

// rowSpec describes a tappable row in a sheet or a settings card.
type rowSpec struct {
	icon, label, detail string
	danger, chevron     bool
	// selected marks the current choice with a check.
	selected bool
	onClick  func()
}

// listRow is a tappable row: an icon in a tinted square, a label with
// an optional detail line, and an optional chevron.
func listRow(scope, key any, r rowSpec) giode.Element {
	p := giode.Keyed(scope, key, func() *giode.PressableElement { return giode.Pressable(nil) })
	ink, tint := giode.Color("theme.primary"), giode.Color("theme.primarySoft")
	if r.danger {
		ink, tint = "theme.danger", "theme.dangerSoft"
	}
	return p.Label(r.label).OnClick(func(giode.ClickEvent) { r.onClick() }).
		Content(func(st giode.PressState) giode.Element {
			bg := giode.Color("transparent")
			if st.Pressed || st.Hovered {
				bg = pressedTint
			}
			labelInk := giode.Color("theme.text")
			if r.danger {
				labelInk = "theme.danger"
			}
			text := []giode.Element{giode.Text(r.label, styleLabel.With(giode.Styles{FontSize: 15, Color: labelInk}))}
			if r.detail != "" {
				text = append(text, giode.Text(r.detail, styleCaption.With(giode.Styles{MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis})))
			}
			kids := []giode.Element{
				giode.Box(giode.Styles{Width: 36, Height: 36, BorderRadius: 8, Background: tint, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
					glyph(r.icon, 20, string(ink))),
				giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2}, text...),
			}
			if r.selected {
				kids = append(kids, glyph("check", 20, "theme.primary"))
			}
			if r.chevron {
				kids = append(kids, glyph("chevron", 18, "theme.muted"))
			}
			return giode.Row(giode.Styles{Width: -1, Gap: 14, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Background: bg, BorderRadius: 14,
				Padding: giode.SymmetricInset(10, 10)}, kids...)
		})
}
