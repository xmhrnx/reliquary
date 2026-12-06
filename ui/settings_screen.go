package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
	"github.com/xmhrnx/reliquary/ui/platform"
)

// SettingsScreen holds the theme, the lock and how sharing works.
// Loosening any security setting asks for the device lock first.
type SettingsScreen struct {
	s           *Shell
	scroll      *giode.ScrollElement
	back        *giode.IconButtonElement
	theme       *giode.SegmentedElement
	lock        *giode.SwitchElement
	lockOnLeave *giode.SwitchElement
	sharePlace  *giode.SegmentedElement
	shareAuth   *giode.SwitchElement
}

var themePrefs = []string{themeSystem, themeDark, themeLight}

func newSettingsScreen(s *Shell) *SettingsScreen {
	st := &SettingsScreen{s: s}
	st.scroll = giode.Scroll(st.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	st.back = newRoundButton("back", "Back", s.pop)
	seg := giode.Styles{Width: -1, Background: "theme.raised", BorderColor: "theme.surface", FontSize: 14}
	st.theme = giode.Input.Segmented("System", "Dark", "Light").Styles(seg).
		OnChange(func(i int) { s.setThemePref(themePrefs[i]) })
	sw := giode.Styles{FontSize: 15, Color: "theme.text"}
	st.lock = giode.Input.Switch("Lock with biometrics", sw).OnChange(func(on bool) {
		st.change(on, func(sec *vault.Security) { sec.Lock = on })
	})
	st.lockOnLeave = giode.Input.Switch("Lock when I leave the app", sw).OnChange(func(on bool) {
		st.change(false, func(sec *vault.Security) { sec.LockOnLeave = on })
	})
	st.sharePlace = giode.Input.Segmented("Send out only", "Also in viewer").Styles(seg).OnChange(func(i int) {
		st.change(false, func(sec *vault.Security) { sec.ShareInViewer = i == 1 })
	})
	st.shareAuth = giode.Input.Switch("Confirm it's me before anything leaves", sw).OnChange(func(on bool) {
		st.change(false, func(sec *vault.Security) { sec.ShareNeedsAuth = on })
	})
	return st
}

// change applies a security setting after the device lock passes. The
// controls are drawn from the saved settings each frame, so a failed or
// canceled check leaves them as they were. Turning the lock on checks
// it works first, so nobody locks themselves out.
func (st *SettingsScreen) change(enablingLock bool, apply func(*vault.Security)) {
	commit := func() {
		sec := st.s.vault.Security()
		apply(&sec)
		st.s.saveSecurity(sec)
	}
	if enablingLock {
		st.s.authenticate("Confirm the lock works", commit, func(err error) { st.s.fail("", err) })
		return
	}
	st.s.guarded("Confirm it's you to change security", commit)
}

// View is the settings screen.
func (st *SettingsScreen) View() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		topBar(st.back, "Reliquary", "Settings"),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, st.scroll),
	)
}

func (st *SettingsScreen) sync() vault.Security {
	sec := st.s.vault.Security()
	for i, p := range themePrefs {
		if p == themePref() {
			st.theme.SetSelected(i)
		}
	}
	st.lock.SetChecked(sec.Lock)
	st.lockOnLeave.SetChecked(sec.Lock && sec.LockOnLeave)
	st.lockOnLeave.Disabled(!sec.Lock)
	if sec.ShareInViewer {
		st.sharePlace.SetSelected(1)
	} else {
		st.sharePlace.SetSelected(0)
	}
	st.shareAuth.SetChecked(sec.ShareNeedsAuth)
	st.shareAuth.Disabled(!sec.Lock)
	return sec
}

func (st *SettingsScreen) content() giode.Element {
	sec := st.sync()
	importing := importBanner(st.s.progress)
	lockHint := "Your fingerprint, face or device passcode opens Reliquary."
	if !sec.Lock {
		lockHint = "Off: anyone holding this device can open Reliquary. What's inside stays encrypted on disk either way."
	}
	if !platform.LockAvailable() {
		lockHint = "This device has no biometric lock Reliquary can use."
	}
	sharingHint := "Share lives only in Settings › Send out, so nothing goes out by accident."
	if sec.ShareInViewer {
		sharingHint = "A Share button also shows on every item you open."
	}
	keyLine := "The encryption key is kept in this device's secure keystore."
	if st.s.keyStorage == platform.KeyInAppFolder {
		keyLine = "This device has no secure keystore Reliquary can reach, so the key is kept in the app's private folder."
	}
	return giode.Stack(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: pagePad, Right: pagePad, Bottom: 48}},
		importing,
		settingsCard("Appearance", st.theme),
		settingsCard("Lock",
			st.lock, settingHint(lockHint),
			st.lockOnLeave, settingHint("Pickers and share sheets Reliquary opens don't count as leaving."),
		),
		settingsCard("Sharing & saving",
			giode.Text("Where Share appears", styleLabel), giode.Box(giode.Styles{Height: 4}), st.sharePlace, settingHint(sharingHint),
			st.shareAuth, settingHint("Asks for your lock again before sharing, saving to the device, exports and backups."),
			listRow("settings", "release", rowSpec{icon: "send", label: "Send out", detail: "Pick something to share from the vault",
				chevron: true, onClick: st.s.openRelease}),
		),
		settingsCard("Backup & export",
			listRow("settings", "backup", rowSpec{icon: "lock", label: "Protected backup",
				detail: "Everything, encrypted with a password. For backups and moving to another device", chevron: true, onClick: st.s.backup.Open}),
			listRow("settings", "restore", rowSpec{icon: "import", label: "Restore a backup",
				detail: "Add a protected backup's contents to this vault", chevron: true, onClick: st.s.restore.Open}),
			listRow("settings", "export", rowSpec{icon: "external", label: "Export everything",
				detail: "Every file as a plain zip. Not encrypted", chevron: true, onClick: st.s.exportEverything}),
		),
		settingsCard("Vault",
			giode.Row(giode.Styles{Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
				glyph("shield", 22, "theme.accent"),
				giode.Text("Everything is encrypted with AES-256 before it touches storage.", styleBody.With(giode.Styles{FlexGrow: 1}))),
			giode.Box(giode.Styles{Padding: giode.Inset{Left: 34}}, giode.Text(keyLine, styleCaption.With(giode.Styles{LineHeight: 18}))),
		),
	)
}

// Close does nothing: the screen holds no resources.
func (st *SettingsScreen) Close() {}
