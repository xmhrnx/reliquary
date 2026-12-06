package ui

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

// importBanner shows how far an import has come while files are being
// encrypted.
func importBanner(p importProgress) giode.Element {
	if !p.active {
		return giode.Box(giode.Styles{Display: giode.DisplayNone})
	}
	frac := float32(0)
	if p.total > 0 {
		frac = float32(p.done) / float32(p.total)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 10, Background: "theme.surface", BorderRadius: 16, BorderWidth: 1, BorderColor: "theme.border",
		Padding: giode.SymmetricInset(16, 14), Margin: giode.Inset{Bottom: 8}},
		giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 18, Height: 18, Color: "theme.primary"}),
			giode.Text(fmt.Sprintf("Sealing %d of %d…", min(p.done+1, p.total), p.total), styleLabel),
		),
		giode.Progress(frac, giode.Styles{Width: -1, Height: 4, Color: "theme.primary", Background: "theme.raised", BorderRadius: 2}),
	)
}
