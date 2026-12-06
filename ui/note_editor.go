package ui

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
)

// maxNoteBytes is the largest text the note editor opens.
const maxNoteBytes = 1 << 20

// NoteEditor writes a new note or edits a text item.
type NoteEditor struct {
	s      *Shell
	open   bool
	parent string
	itemID string // empty for a new note
	title  *giode.InputElement
	body   *giode.InputElement
	save   *giode.ButtonElement
	sheet  *giode.SheetElement
}

func newNoteEditor(s *Shell) *NoteEditor {
	n := &NoteEditor{s: s}
	field := giode.Styles{BorderRadius: 14, Background: "theme.background", Padding: giode.SymmetricInset(16, 14), FontSize: 16}
	n.title = giode.Input.Text("Title", field)
	n.body = giode.Input.Text("Write anything…", field.With(giode.Styles{FontSize: 15})).Lines(8, 16)
	n.save = giode.Button("Save note", primaryButton().With(giode.Styles{Width: -1})).OnClick(n.commit)
	n.sheet = giode.Sheet(&n.open, func() giode.Element {
		n.save.Disabled(strings.TrimSpace(n.body.Text()) == "" && strings.TrimSpace(n.title.Text()) == "")
		return giode.Stack(giode.Styles{Gap: 12, Width: -1, Padding: giode.Inset{Top: 4, Bottom: 8, Left: ringRoom, Right: ringRoom}}, n.title, n.body)
	}, giode.Styles{Background: "theme.surface"}).
		Footer(func() giode.Element {
			return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: 8, Bottom: 12, Left: ringRoom, Right: ringRoom}}, n.save)
		}).
		Detents(giode.DetentLarge).Adaptive(true)
	return n
}

// New starts a note in parent.
func (n *NoteEditor) New(parent string) {
	n.parent, n.itemID = parent, ""
	n.title.SetText("")
	n.body.SetText("")
	n.sheet.Title("New note")
	n.open = true
	n.title.Focus()
}

// Edit opens a text item for editing.
func (n *NoteEditor) Edit(itemID string) {
	it, ok := n.s.vault.Item(itemID)
	if !ok {
		return
	}
	data, err := n.s.vault.ReadBlobBytes(it.Blob, maxNoteBytes)
	if err != nil {
		n.s.fail("Couldn't open the note: ", err)
		return
	}
	n.parent, n.itemID = it.Parent, itemID
	n.title.SetText(strings.TrimSuffix(it.Name, ".txt"))
	n.body.SetText(string(data))
	n.sheet.Title("Edit note")
	n.open = true
}

func (n *NoteEditor) commit() {
	title := strings.TrimSpace(n.title.Text())
	if title == "" {
		title = firstLine(n.body.Text())
	}
	name := title + ".txt"
	var err error
	if n.itemID == "" {
		_, err = n.s.vault.AddItem(n.parent, name, "text/plain; charset=utf-8", strings.NewReader(n.body.Text()), nil)
	} else {
		it, _ := n.s.vault.Item(n.itemID)
		if !strings.HasSuffix(it.Name, ".txt") {
			name = title
		}
		err = n.s.vault.ReplaceContent(n.itemID, name, strings.NewReader(n.body.Text()))
	}
	if err != nil {
		n.s.fail("Couldn't save the note: ", err)
		return
	}
	n.open = false
}

// firstLine is the start of a note's first line, for a note without a
// title.
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40])
	}
	if s == "" {
		return "Note"
	}
	return s
}

// View lays out the sheet; it takes no space.
func (n *NoteEditor) View() giode.Element { return n.sheet }
