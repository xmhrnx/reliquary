package ui

import "github.com/xmhrnx/giode/v2"

// ConfirmDialog asks before something can't be undone.
type ConfirmDialog struct {
	open        bool
	title, body string
	onYes       func()
	dialog      *giode.DialogElement
	yes, cancel *giode.ButtonElement
}

func newConfirmDialog() *ConfirmDialog {
	d := &ConfirmDialog{}
	d.yes = giode.Button("Delete", giode.Styles{Background: "theme.danger", Color: "#FFF6F2", BorderRadius: 12,
		Padding: giode.SymmetricInset(18, 12), FontWeight: giode.FontWeightSemiBold}).
		OnClick(func() {
			d.open = false
			if d.onYes != nil {
				d.onYes()
			}
		})
	d.cancel = giode.Button("Cancel", giode.Styles{Background: "theme.text", Color: "theme.text", BorderRadius: 12,
		Padding: giode.SymmetricInset(18, 12)}).Variant(giode.VariantGhost).OnClick(func() { d.open = false })
	d.dialog = giode.Dialog(&d.open, func() giode.Element {
		return giode.Stack(giode.Styles{Gap: 10, MaxWidth: 340},
			giode.Text(d.title, styleTitle),
			giode.Text(d.body, styleBody.With(giode.Styles{Color: "theme.muted"})),
			giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 10}}, d.cancel, d.yes),
		)
	}, giode.Styles{Background: "theme.surface", BorderRadius: 22, Padding: giode.UniformInset(22)})
	return d
}

// Ask opens the dialog; yes runs when the user confirms. The confirm
// button is red: Ask is for what can't be undone or puts data at risk.
func (d *ConfirmDialog) Ask(title, body, yesLabel string, yes func()) {
	d.title, d.body, d.onYes = title, body, yes
	d.yes.Label(yesLabel)
	d.open = true
}

// View lays out the dialog; it takes no space.
func (d *ConfirmDialog) View() giode.Element { return d.dialog }
