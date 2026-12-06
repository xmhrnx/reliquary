package ui

import (
	"time"

	"github.com/xmhrnx/giode/v2"
)

// Fab is the floating brass button that adds things, pinned to the
// bottom corner of a screen.
type Fab struct {
	press *giode.PressableElement
	label string
	icon  string
}

func newFab(icon, label string, onClick func()) *Fab {
	f := &Fab{icon: icon, label: label}
	f.press = giode.Pressable(func(st giode.PressState) giode.Element {
		scale := float32(1)
		if st.Pressed {
			scale = 0.97
		}
		return giode.Row(giode.Styles{Background: "theme.primary", Color: "theme.onprimary", BorderRadius: 12,
			Padding: giode.Inset{Top: 14, Bottom: 14, Left: 16, Right: 20}, Gap: 8, Align: giode.AlignCenter,
			BoxShadow: buttonShadow, Transform: giode.Transform{Scale: scale},
			Transition: giode.StyleTransition{Duration: 120 * time.Millisecond}},
			glyph(f.icon, 22, "theme.onprimary"),
			giode.Text(f.label, giode.Styles{FontSize: 15, FontWeight: giode.FontWeightSemiBold, Color: "theme.onprimary"}),
		).Animate(f)
	}).Label(label).OnClick(func(giode.ClickEvent) { onClick() })
	return f
}

// View places the button in the screen's bottom end corner.
func (f *Fab) View() giode.Element {
	return giode.Box(giode.Styles{Position: giode.PositionAbsolute, Right: 20, Bottom: 24, ZIndex: 5}, f.press)
}
