package ui

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

// importBanner shows how far an import has come while files are being
// encrypted.
func importBanner(p jobProgress) giode.Element {
	if !p.active {
		return giode.Box(giode.Styles{Display: giode.DisplayNone})
	}
	frac := float32(-1)
	if p.total > 0 {
		frac = float32(p.done) / float32(p.total)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 10, Background: "theme.surface", BorderRadius: 16, BorderWidth: 1, BorderColor: "theme.border",
		Padding: giode.SymmetricInset(16, 14), Margin: giode.Inset{Bottom: 8}},
		giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 18, Height: 18, Color: "theme.primary"}),
			giode.Text(progressText(p), styleLabel),
		),
		progressBar(frac),
	)
}

// progressBar is a thin bar, or nothing while the total is unknown.
func progressBar(frac float32) giode.Element {
	if frac < 0 {
		return giode.Box(giode.Styles{Display: giode.DisplayNone})
	}
	return giode.Progress(frac, giode.Styles{Width: -1, Height: 4, Color: "theme.primary", Background: "theme.raised", BorderRadius: 2})
}

func progressText(p jobProgress) string {
	if p.total <= 0 {
		return fmt.Sprintf("%s… %d done", p.label, p.done)
	}
	return fmt.Sprintf("%s %d of %d…", p.label, min(p.done+1, p.total), p.total)
}
