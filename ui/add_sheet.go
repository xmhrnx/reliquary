package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// AddSheet offers what can go into a group or folder: a folder, photos
// and videos, any files, or a note.
type AddSheet struct {
	s      *Shell
	open   bool
	parent string
	sheet  *giode.SheetElement
}

func newAddSheet(s *Shell) *AddSheet {
	a := &AddSheet{s: s}
	a.sheet = giode.Sheet(&a.open, a.content, giode.Styles{Background: "theme.surface"}).Adaptive(true)
	return a
}

// Open shows the sheet for a container.
func (a *AddSheet) Open(parent string) {
	a.parent = parent
	c, _ := a.s.vault.Container(parent)
	a.sheet.Title("Add to " + vault.DisplayName(c))
	a.open = true
}

func (a *AddSheet) content() giode.Element {
	run := func(fn func(string)) func() {
		return func() {
			a.open = false
			fn(a.parent)
		}
	}
	return giode.Stack(giode.Styles{Gap: 2, Width: -1, Padding: giode.Inset{Top: ringRoom, Bottom: 12, Left: ringRoom, Right: ringRoom}},
		listRow("add", "folder", rowSpec{icon: "folder-plus", label: "Folder", detail: "With a name, a cover image, or both",
			onClick: run(func(p string) { a.s.editor.NewFolder(p) })}),
		listRow("add", "media", rowSpec{icon: "image", label: "Photos & videos", detail: "Kept at full quality, as the originals",
			onClick: run(a.s.importMedia)}),
		listRow("add", "files", rowSpec{icon: "import", label: "Files", detail: "Documents, audio, archives, anything",
			onClick: run(a.s.importFiles)}),
		listRow("add", "note", rowSpec{icon: "note", label: "Note", detail: "Plain text, encrypted like everything else",
			onClick: run(func(p string) { a.s.notes.New(p) })}),
	)
}

// View lays out the sheet; it takes no space.
func (a *AddSheet) View() giode.Element { return a.sheet }
