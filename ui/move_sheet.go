package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// MoveSheet moves an item or a folder into another group or folder,
// picked from every group with its folders indented beneath it.
type MoveSheet struct {
	s        *Shell
	open     bool
	id       string
	isFolder bool
	from     string
	sheet    *giode.SheetElement
}

func newMoveSheet(s *Shell) *MoveSheet {
	m := &MoveSheet{s: s}
	m.sheet = giode.Sheet(&m.open, m.content, giode.Styles{Background: "theme.surface"}).
		Detents(giode.DetentMedium, giode.DetentLarge).Adaptive(true)
	return m
}

// MoveItem picks a new place for an item.
func (m *MoveSheet) MoveItem(id string) {
	it, ok := m.s.vault.Item(id)
	if !ok {
		return
	}
	m.id, m.isFolder, m.from = id, false, it.Parent
	m.sheet.Title("Move “" + it.Name + "”")
	m.open = true
}

// MoveFolder picks a new place for a folder and everything in it.
func (m *MoveSheet) MoveFolder(id string) {
	c, ok := m.s.vault.Container(id)
	if !ok || c.IsGroup {
		return
	}
	m.id, m.isFolder, m.from = id, true, c.Parent
	m.sheet.Title("Move “" + vault.DisplayName(c) + "”")
	m.open = true
}

func (m *MoveSheet) content() giode.Element {
	rows := []giode.Element{giode.Box(giode.Styles{Padding: giode.Inset{Left: 4, Bottom: 6}},
		giode.Text("Choose where it goes.", styleCaption))}
	for _, d := range m.s.vault.Destinations() {
		if m.isFolder && d.ID != m.from && !m.s.vault.CanMoveFolderTo(m.id, d.ID) {
			continue // the folder itself and the folders inside it
		}
		rows = append(rows, m.row(d))
	}
	return giode.Stack(giode.Styles{Gap: 2, Width: -1, Padding: giode.Inset{Top: ringRoom, Bottom: 12, Left: ringRoom, Right: ringRoom}}, rows...)
}

// row is one destination, indented under its group; the current place
// is shown but can't be picked.
func (m *MoveSheet) row(d vault.Destination) giode.Element {
	icon, ink := "folder", sealOf(d.Seal)
	if d.IsGroup {
		icon = "layers"
	}
	here := d.ID == m.from
	label := vault.DisplayName(d.Container)
	body := func(bg giode.Color) giode.Element {
		kids := []giode.Element{
			glyph(icon, 20, ink),
			giode.Text(label, styleLabel.With(giode.Styles{FontSize: 15, FlexGrow: 1, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis})),
		}
		if here {
			kids = append(kids, giode.Text("Here now", styleCaption))
		}
		st := giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Background: bg, BorderRadius: 12,
			Padding: giode.Inset{Top: 12, Bottom: 12, Right: 12, Left: 12 + d.Depth*22}}
		if here {
			st.Opacity = 0.55
		}
		if d.IsGroup {
			st.Margin = giode.Inset{Top: 6}
		}
		return giode.Row(st, kids...)
	}
	if here {
		return body("transparent")
	}
	id := d.ID
	p := giode.Keyed("move-dest", d.ID, func() *giode.PressableElement { return giode.Pressable(nil) })
	return p.Label("Move to " + label).OnClick(func(giode.ClickEvent) { m.moveTo(id, label) }).
		Content(func(st giode.PressState) giode.Element {
			if st.Pressed || st.Hovered {
				return body(pressedTint)
			}
			return body("transparent")
		})
}

func (m *MoveSheet) moveTo(parent, label string) {
	var err error
	if m.isFolder {
		err = m.s.vault.MoveFolder(m.id, parent)
	} else {
		err = m.s.vault.MoveItem(m.id, parent)
	}
	if err != nil {
		m.s.fail("Couldn't move it: ", err)
		return
	}
	m.open = false
	m.s.toasts.Show(giode.ToastSuccess, "Moved to "+label)
}

// View lays out the sheet; it takes no space.
func (m *MoveSheet) View() giode.Element { return m.sheet }
