package ui

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// RestoreSheet adds a protected backup's contents to the vault: the
// password first, then the file.
type RestoreSheet struct {
	s        *Shell
	open     bool
	password *giode.InputElement
	choose   *giode.ButtonElement
	sheet    *giode.SheetElement
}

func newRestoreSheet(s *Shell) *RestoreSheet {
	r := &RestoreSheet{s: s}
	r.password = newPasswordField("Backup password").Autofill(giode.AutofillPassword)
	r.choose = giode.Button("Choose backup file", primaryButton().With(giode.Styles{Width: -1})).OnClick(r.commit)
	r.sheet = giode.Sheet(&r.open, r.content, giode.Styles{Background: "theme.surface"}).Title("Restore a backup").
		Footer(func() giode.Element {
			return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: 8, Bottom: 12, Left: ringRoom, Right: ringRoom}}, r.choose)
		}).
		Adaptive(true)
	return r
}

// Open starts a restore.
func (r *RestoreSheet) Open() {
	r.password.SetText("")
	r.open = true
	r.password.Focus()
}

func (r *RestoreSheet) commit() {
	password := r.password.Text()
	if password == "" || r.s.progress.active {
		return
	}
	r.open = false
	r.password.SetText("")
	s := r.s
	s.systemSheets.Add(1)
	go func() {
		picked, err := files.Pick(context.Background(), s.app, files.PickOptions{})
		s.app.Post(func() { s.systemSheets.Add(-1) })
		if err != nil || len(picked) == 0 {
			s.app.Post(func() { s.fail("Couldn't open the backup: ", err) })
			return
		}
		f := picked[0]
		defer f.Close()
		s.app.Post(func() { s.progress = jobProgress{active: true, label: "Restoring"} })
		res, err := s.vault.RestoreBackup(f, password, func(d, t int) { s.app.Post(func() { s.progress.done = d }) })
		s.app.Post(func() {
			s.progress = jobProgress{}
			if err != nil {
				s.fail("Couldn't restore: ", err)
				return
			}
			s.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Restored %s and %s", plural(res.Groups, "group", "groups"), plural(res.Items, "item", "items")))
		})
	}()
}

func (r *RestoreSheet) content() giode.Element {
	r.choose.Disabled(r.password.Text() == "")
	return giode.Stack(giode.Styles{Gap: 12, Width: -1, Padding: giode.Inset{Top: 4, Bottom: 8, Left: ringRoom, Right: ringRoom}},
		giode.Text("What's in the backup is added alongside what's already here; nothing is replaced.",
			styleBody.With(giode.Styles{Color: "theme.muted"})),
		r.password,
		giode.Text(fmt.Sprintf("Backups are the files named “Reliquary backup”, protected with a password of at least %d characters.", vault.MinPasswordLength), styleCaption),
	)
}

// View lays out the sheet; it takes no space.
func (r *RestoreSheet) View() giode.Element { return r.sheet }
