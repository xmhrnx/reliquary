package ui

import (
	"github.com/xmhrnx/giode/v2"
)

// RenameDialog renames an item.
type RenameDialog struct {
	s      *Shell
	open   bool
	itemID string
	field  *giode.InputElement
	save   *giode.ButtonElement
	cancel *giode.ButtonElement
	dialog *giode.DialogElement
}

func newRenameDialog(s *Shell) *RenameDialog {
	d := &RenameDialog{s: s}
	d.field = giode.Input.Text("Name", giode.Styles{BorderRadius: 12, Background: "theme.background", Padding: giode.SymmetricInset(14, 12), FontSize: 15}).
		Submit(func(string) { d.commit() })
	d.save = giode.Button("Save", primaryButton()).OnClick(d.commit)
	d.cancel = giode.Button("Cancel", giode.Styles{Background: "theme.text", Color: "theme.text", BorderRadius: 12}).
		Variant(giode.VariantGhost).OnClick(func() { d.open = false })
	d.dialog = giode.Dialog(&d.open, func() giode.Element {
		return giode.Stack(giode.Styles{Gap: 14, Width: 320},
			giode.Text("Rename", styleTitle),
			d.field,
			giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8}, d.cancel, d.save),
		)
	}, giode.Styles{Background: "theme.surface", BorderRadius: 22, Padding: giode.UniformInset(22)})
	return d
}

// Open starts renaming an item.
func (d *RenameDialog) Open(itemID string) {
	it, ok := d.s.vault.Item(itemID)
	if !ok {
		return
	}
	d.itemID = itemID
	d.field.SetText(it.Name)
	d.field.SelectAll()
	d.field.Focus()
	d.open = true
}

func (d *RenameDialog) commit() {
	if err := d.s.vault.RenameItem(d.itemID, d.field.Text()); err != nil {
		d.s.fail("Couldn't rename: ", err)
		return
	}
	d.open = false
}

// View lays out the dialog; it takes no space.
func (d *RenameDialog) View() giode.Element { return d.dialog }
