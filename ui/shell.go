// Package ui is Reliquary's interface: the lock, the vault's groups and
// folders, the viewers and the settings.
package ui

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/reliquary/internal/vault"
	"github.com/xmhrnx/reliquary/ui/glyphs"
	"github.com/xmhrnx/reliquary/ui/platform"
)

// page is a screen on the navigation stack.
type page interface {
	View() giode.Element
	// Close releases what the page holds (a player, decrypted copies).
	Close()
}

// Shell owns the app's state: the vault, the lock, the navigation stack
// and the sheets and dialogs every screen shares.
type Shell struct {
	app        *giode.App
	vault      *vault.Vault
	dirs       platform.Dirs
	keyStorage platform.KeyStorage
	images     *imageCache
	toasts     *giode.ToasterElement

	locked     bool
	authBusy   bool
	authError  string
	systemDark bool
	// systemSheets counts system sheets showing over the app (pickers,
	// the share sheet, the biometric prompt), which send it to the
	// background without the user leaving.
	systemSheets atomic.Int32
	// lockOnLeave mirrors the setting for OnBackground, which runs off
	// the UI goroutine.
	lockOnLeave atomic.Bool

	stack    []page
	progress jobProgress
	// obscured hides the vault while the app isn't in front.
	obscured bool
	// captured hides the vault while the screen is recorded or
	// mirrored, where the system can't keep the window out of it.
	captured bool

	lock             *LockScreen
	editor           *ContainerEditor
	adder            *AddSheet
	itemActions      *ItemActions
	containerActions *ContainerActions
	notes            *NoteEditor
	backup           *BackupSheet
	restore          *RestoreSheet
	mover            *MoveSheet
	renamer          *RenameDialog
	confirm          *ConfirmDialog
	sorter           *SortSheet
}

// jobProgress is what the progress banner shows for an import, an
// export or a restore.
type jobProgress struct {
	active bool
	// label is the verb shown: "Encrypting", "Exporting".
	label       string
	done, total int
}

// NewShell builds the interface for an open vault.
func NewShell(app *giode.App, v *vault.Vault, dirs platform.Dirs, storage platform.KeyStorage) (*Shell, error) {
	if err := giode.RegisterIconsFS(glyphs.FS, "."); err != nil {
		return nil, err
	}
	installPalettes()
	s := &Shell{
		app: app, vault: v, dirs: dirs, keyStorage: storage,
		toasts: giode.Toaster(giode.Styles{BorderRadius: 14}).Placement(giode.ToastTopCenter).
			Duration(4 * time.Second).Inset(giode.Inset{Top: 12}),
	}
	if dark, err := giode.SystemDarkMode(); err == nil {
		s.systemDark = dark
	}
	applyTheme(themePref(), s.systemDark)
	s.images = newImageCache(app, v)
	s.firstRunDefaults()
	sec := v.Security()
	s.lockOnLeave.Store(sec.Lock && sec.LockOnLeave)
	s.locked = sec.Lock

	s.lock = newLockScreen(s)
	s.editor = newContainerEditor(s)
	s.adder = newAddSheet(s)
	s.itemActions = newItemActions(s)
	s.containerActions = newContainerActions(s)
	s.notes = newNoteEditor(s)
	s.backup = newBackupSheet(s)
	s.restore = newRestoreSheet(s)
	s.mover = newMoveSheet(s)
	s.renamer = newRenameDialog(s)
	s.confirm = newConfirmDialog()
	s.sorter = newSortSheet(s)
	s.stack = []page{newHomeScreen(s)}
	if err := dirs.ClearOpen(); err != nil {
		s.toasts.Show(giode.ToastWarning, "Couldn't clear old temporary copies: "+err.Error())
	}
	return s, nil
}

// firstRunDefaults turns the lock off on a device that has none the
// app can use, so nobody is locked out of their own vault.
func (s *Shell) firstRunDefaults() {
	if s.vault.SecuritySaved() || platform.LockAvailable() {
		return
	}
	sec := s.vault.Security()
	sec.Lock = false
	if err := s.vault.SetSecurity(sec); err != nil {
		s.toasts.Show(giode.ToastError, err.Error())
	}
}

// View is the whole window for the current frame.
func (s *Shell) View() giode.Element {
	if s.obscured || s.captured {
		return privacyCover()
	}
	var body giode.Element
	if s.locked {
		body = s.lock.View()
	} else {
		if len(s.stack) > 1 {
			giode.HandleBack(s.pop)
		}
		body = s.stack[len(s.stack)-1].View()
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.background"},
		body,
		s.editor.View(), s.adder.View(), s.itemActions.View(), s.containerActions.View(),
		s.notes.View(), s.mover.View(), s.backup.View(), s.restore.View(), s.renamer.View(), s.confirm.View(), s.sorter.View(),
		s.toasts,
	)
}

func (s *Shell) push(p page) { s.stack = append(s.stack, p) }

// pop leaves the top screen.
func (s *Shell) pop() {
	if len(s.stack) < 2 {
		return
	}
	top := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	top.Close()
}

// popTo leaves screens until n remain.
func (s *Shell) popTo(n int) {
	for len(s.stack) > n {
		s.pop()
	}
}

func (s *Shell) openContainer(id string) { s.push(newContainerScreen(s, id)) }
func (s *Shell) openItem(id string)      { s.push(newViewerScreen(s, id)) }
func (s *Shell) openSettings()           { s.push(newSettingsScreen(s)) }
func (s *Shell) openRelease()            { s.push(newReleaseScreen(s)) }

// afterDelete leaves screens showing things that no longer exist.
func (s *Shell) afterDelete() {
	for i := 1; i < len(s.stack); i++ {
		if st, ok := s.stack[i].(interface{ Stale() bool }); ok && st.Stale() {
			s.popTo(i)
			return
		}
	}
}

// LeftScreen is called from Config.OnBackground, off the UI goroutine
// on Android: it locks when the user really left, not when a system
// sheet came up over the app.
func (s *Shell) LeftScreen() {
	s.app.Post(func() { s.obscured = true })
	if s.systemSheets.Load() > 0 || !s.lockOnLeave.Load() {
		return
	}
	s.app.Post(s.lockNow)
}

// ReturnedToScreen is called from Config.OnForeground, off the UI
// goroutine on Android: it takes the cover LeftScreen put up away, since
// the window's focus doesn't always change and FocusChanged may not
// follow.
func (s *Shell) ReturnedToScreen() {
	s.app.Post(func() { s.obscured = false })
}

// FocusChanged hides the vault behind a plain cover whenever the app
// isn't the window in front: in the app switcher, under the
// notification shade, behind another window.
func (s *Shell) FocusChanged(focused bool) {
	s.obscured = !focused
}

// CaptureChanged hides the vault while the screen is being recorded,
// mirrored or shared.
func (s *Shell) CaptureChanged(captured bool) {
	s.captured = captured
}

// SystemThemeChanged follows the platform's appearance when the theme
// preference is "system".
func (s *Shell) SystemThemeChanged(dark bool) {
	s.systemDark = dark
	applyTheme(themePref(), dark)
}

// lockNow locks the app: viewers close, decrypted copies and pictures
// are dropped.
func (s *Shell) lockNow() {
	if !s.vault.Security().Lock || s.locked {
		return
	}
	s.popTo(1)
	s.images.clear()
	if err := s.dirs.ClearOpen(); err != nil {
		s.toasts.Show(giode.ToastWarning, "Couldn't erase temporary copies: "+err.Error())
	}
	s.locked = true
	s.authError = ""
	s.lock.armed = true
}

// unlock asks for the device lock and opens the vault.
func (s *Shell) unlock() {
	if !s.vault.Security().Lock {
		s.locked = false
		return
	}
	s.authenticate("Open Reliquary", func() {
		s.locked = false
		s.authError = ""
	}, func(err error) {
		if !errors.Is(err, platform.ErrCanceled) {
			s.authError = err.Error()
		}
	})
}

// guarded runs fn after the device lock passes, or at once when the app
// isn't locked with one.
func (s *Shell) guarded(reason string, fn func()) {
	if !s.vault.Security().Lock {
		fn()
		return
	}
	s.authenticate(reason, fn, func(err error) {
		if !errors.Is(err, platform.ErrCanceled) {
			s.toasts.Show(giode.ToastError, err.Error())
		}
	})
}

// authenticate shows the biometric prompt and calls ok or fail on the
// UI goroutine.
func (s *Shell) authenticate(reason string, ok func(), fail func(error)) {
	if s.authBusy {
		return
	}
	s.authBusy = true
	s.background(func() error {
		return platform.Authenticate(context.Background(), s.app, reason)
	}, func(err error) {
		s.authBusy = false
		if err != nil {
			fail(err)
			return
		}
		ok()
	})
}

// background runs work off the UI goroutine, counted as a system sheet
// so the app doesn't lock under it, then calls done on the UI goroutine.
func (s *Shell) background(work func() error, done func(error)) {
	s.systemSheets.Add(1)
	go func() {
		err := work()
		s.app.Post(func() {
			s.systemSheets.Add(-1)
			done(err)
		})
	}()
}

// saveSecurity stores new security settings, reporting failures.
func (s *Shell) saveSecurity(sec vault.Security) bool {
	if err := s.vault.SetSecurity(sec); err != nil {
		s.toasts.Show(giode.ToastError, "Couldn't save: "+err.Error())
		return false
	}
	s.lockOnLeave.Store(sec.Lock && sec.LockOnLeave)
	return true
}

// setThemePref saves and applies a theme preference.
func (s *Shell) setThemePref(pref string) {
	if err := settings.Save(themeKey, pref); err != nil {
		s.toasts.Show(giode.ToastError, "Couldn't save the theme: "+err.Error())
	}
	applyTheme(pref, s.systemDark)
}

// fail shows an error, unless the user just canceled a system sheet.
func (s *Shell) fail(prefix string, err error) {
	if err == nil || errors.Is(err, platform.ErrCanceled) || errors.Is(err, context.Canceled) || errors.Is(err, giode.ErrCanceled) {
		return
	}
	s.toasts.Show(giode.ToastError, prefix+err.Error())
}
