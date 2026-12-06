package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// ContainerActions is the sheet a long press on a group or folder
// opens.
type ContainerActions struct {
	s     *Shell
	open  bool
	id    string
	sheet *giode.SheetElement
}

func newContainerActions(s *Shell) *ContainerActions {
	a := &ContainerActions{s: s}
	a.sheet = giode.Sheet(&a.open, a.content, giode.Styles{Background: "theme.surface"}).Adaptive(true)
	return a
}

// Open shows the actions for a group or folder.
func (a *ContainerActions) Open(id string) {
	c, ok := a.s.vault.Container(id)
	if !ok {
		return
	}
	a.id = id
	a.sheet.Title(vault.DisplayName(c))
	a.open = true
}

func (a *ContainerActions) content() giode.Element {
	id := a.id
	return giode.Stack(giode.Styles{Gap: 2, Width: -1, Padding: giode.Inset{Bottom: 12}},
		listRow("cont-act", "edit", rowSpec{icon: "edit", label: "Name & cover", detail: "Change its name, its cover image, or both",
			onClick: func() { a.open = false; a.s.editor.Edit(id) }}),
		listRow("cont-act", "delete", rowSpec{icon: "trash", label: "Delete", detail: "With everything inside", danger: true,
			onClick: func() { a.open = false; a.s.deleteContainer(id) }}),
	)
}

// View lays out the sheet; it takes no space.
func (a *ContainerActions) View() giode.Element { return a.sheet }
