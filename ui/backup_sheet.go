package ui

import (
	"fmt"
	"io"
	"time"
	"unicode/utf8"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// BackupSheet makes a protected backup: everything in the vault in one
// file encrypted with a password, to keep elsewhere or restore on
// another device.
type BackupSheet struct {
	s        *Shell
	open     bool
	password *giode.InputElement
	repeat   *giode.InputElement
	create   *giode.ButtonElement
	sheet    *giode.SheetElement
}

func newBackupSheet(s *Shell) *BackupSheet {
	b := &BackupSheet{s: s}
	b.password = newPasswordField("Password")
	b.repeat = newPasswordField("Repeat password")
	b.create = giode.Button("Create backup", primaryButton().With(giode.Styles{Width: -1})).OnClick(b.commit)
	b.sheet = giode.Sheet(&b.open, b.content, giode.Styles{Background: "theme.surface"}).Title("Protected backup").
		Footer(func() giode.Element {
			return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: 8, Bottom: 12, Left: ringRoom, Right: ringRoom}}, b.create)
		}).
		Adaptive(true)
	return b
}

// Open starts a backup.
func (b *BackupSheet) Open() {
	b.password.SetText("")
	b.repeat.SetText("")
	b.open = true
	b.password.Focus()
}

// problem says what's wrong with the passwords, or "" when they'll do.
func (b *BackupSheet) problem() string {
	p := b.password.Text()
	switch {
	case utf8.RuneCountInString(p) < vault.MinPasswordLength:
		return fmt.Sprintf("At least %d characters.", vault.MinPasswordLength)
	case b.repeat.Text() != p:
		return "The passwords don't match."
	}
	return ""
}

func (b *BackupSheet) commit() {
	if b.problem() != "" {
		return
	}
	password := b.password.Text()
	b.open = false
	b.password.SetText("")
	b.repeat.SetText("")
	b.s.leaving("Confirm it's you to back up the vault", func() {
		name := "Reliquary backup " + time.Now().Format("2006-01-02") + ".reliquary"
		b.s.saveOut(name, "Backing up", "Backup saved", func(w io.Writer, p vault.Progress) error {
			return b.s.vault.WriteBackup(w, password, p)
		})
	})
}

func (b *BackupSheet) content() giode.Element {
	problem := b.problem()
	b.create.Disabled(problem != "")
	hint := giode.Text("There's no way to recover a forgotten password.", styleCaption)
	if problem != "" && b.password.Text() != "" {
		hint = giode.Text(problem, styleCaption.With(giode.Styles{Color: "theme.warning"}))
	}
	return giode.Stack(giode.Styles{Gap: 12, Width: -1, Padding: giode.Inset{Top: 4, Bottom: 8, Left: ringRoom, Right: ringRoom}},
		giode.Text("Everything in the vault, in one file encrypted with this password. Restore it here or on another device.",
			styleBody.With(giode.Styles{Color: "theme.muted"})),
		b.password, b.repeat, hint,
	)
}

// View lays out the sheet; it takes no space.
func (b *BackupSheet) View() giode.Element { return b.sheet }
