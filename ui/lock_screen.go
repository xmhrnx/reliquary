package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/ui/art"
)

// LockScreen covers the vault until the device lock passes.
type LockScreen struct {
	s *Shell
	// armed asks for the lock once as the screen shows, so unlocking is
	// a single touch of the sensor.
	armed  bool
	button *giode.ButtonElement
}

func newLockScreen(s *Shell) *LockScreen {
	l := &LockScreen{s: s, armed: true}
	l.button = giode.Button("Unlock", primaryButton().With(giode.Styles{Padding: giode.SymmetricInset(28, 16), BorderRadius: 99})).
		Icon(glyph("fingerprint", 22, "theme.onprimary")).OnClick(s.unlock)
	return l
}

// View is the lock screen.
func (l *LockScreen) View() giode.Element {
	if l.armed {
		l.armed = false
		giode.AfterLayout(l.s.unlock)
	}
	l.button.Loading(l.s.authBusy)
	status := giode.Text("Sealed. Only you can open it.", styleBody.With(giode.Styles{Color: "theme.muted", TextAlign: giode.TextAlignCenter}))
	if l.s.authError != "" {
		status = giode.Text(l.s.authError, styleBody.With(giode.Styles{Color: "theme.danger", TextAlign: giode.TextAlignCenter, MaxWidth: 300}))
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Gap: 18,
		BackgroundGradient: giode.Linear(180, "theme.background", giode.Mix("theme.primary", "theme.background", 0.10)),
		Padding:            giode.UniformInset(32)},
		giode.Image(art.Crest(), giode.Styles{Width: 132, Height: 132, Fit: giode.FitContain}),
		giode.Text("Reliquary", styleDisplay.With(giode.Styles{TextAlign: giode.TextAlignCenter})),
		status,
		giode.Box(giode.Styles{Height: 18}),
		l.button,
	)
}
