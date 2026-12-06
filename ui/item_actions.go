package ui

import (
	"github.com/xmhrnx/giode/v2"
)

// ItemActions is the sheet a long press on an item opens. Share is
// only here when the settings put it in the viewer.
type ItemActions struct {
	s      *Shell
	open   bool
	itemID string
	sheet  *giode.SheetElement
}

func newItemActions(s *Shell) *ItemActions {
	a := &ItemActions{s: s}
	a.sheet = giode.Sheet(&a.open, a.content, giode.Styles{Background: "theme.surface"}).Adaptive(true)
	return a
}

// Open shows the actions for an item.
func (a *ItemActions) Open(itemID string) {
	it, ok := a.s.vault.Item(itemID)
	if !ok {
		return
	}
	a.itemID = itemID
	a.sheet.Title(it.Name)
	a.open = true
}

func (a *ItemActions) content() giode.Element {
	it, ok := a.s.vault.Item(a.itemID)
	if !ok {
		return giode.Box(giode.Styles{})
	}
	id := it.ID
	do := func(fn func()) func() {
		return func() {
			a.open = false
			fn()
		}
	}
	rows := []giode.Element{
		listRow("item-act", "open", rowSpec{icon: "external", label: "Open in another app",
			detail: "Hands it a temporary copy; it stays in the vault", onClick: do(func() { a.s.openElsewhere(id) })}),
	}
	rows = append(rows, listRow("item-act", "save", rowSpec{icon: "import", label: "Save to device",
		detail: "The original file, outside the vault", onClick: do(func() { a.s.extractItem(id) })}))
	if it.Preview != "" {
		rows = append(rows, listRow("item-act", "cover", rowSpec{icon: "cover", label: "Use as cover",
			detail: "For the folder or group it's in", onClick: do(func() {
				if err := a.s.vault.UseAsCover(it.Parent, id); err != nil {
					a.s.fail("Couldn't set the cover: ", err)
					return
				}
				a.s.toasts.Show(giode.ToastSuccess, "Cover updated")
			})}))
	}
	rows = append(rows, listRow("item-act", "move", rowSpec{icon: "move", label: "Move",
		detail: "To another folder or group", onClick: do(func() { a.s.mover.MoveItem(id) })}))
	rows = append(rows, listRow("item-act", "rename", rowSpec{icon: "edit", label: "Rename", onClick: do(func() { a.s.renamer.Open(id) })}))
	if a.s.vault.Security().ShareInViewer {
		rows = append(rows, listRow("item-act", "share", rowSpec{icon: "share", label: "Share",
			detail: "Sends a copy out of Reliquary", onClick: do(func() { a.s.shareItem(id) })}))
	}
	rows = append(rows, listRow("item-act", "delete", rowSpec{icon: "trash", label: "Delete", danger: true, onClick: do(func() { a.s.deleteItem(id) })}))
	return giode.Stack(giode.Styles{Gap: 2, Width: -1, Padding: giode.Inset{Top: ringRoom, Bottom: 12, Left: ringRoom, Right: ringRoom}}, rows...)
}

// View lays out the sheet; it takes no space.
func (a *ItemActions) View() giode.Element { return a.sheet }
