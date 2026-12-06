package ui

import "github.com/xmhrnx/giode/v2"

// settingsCard groups related settings under a heading.
func settingsCard(title string, rows ...giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Width: -1},
		sectionLabel(title),
		giode.Stack(giode.Styles{Width: -1, Gap: 4, Background: "theme.surface", BorderRadius: cardRadius, BorderWidth: 1, BorderColor: hairline,
			Padding: giode.UniformInset(14)}, rows...),
	)
}

// settingHint explains the setting above it.
func settingHint(text string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.Inset{Bottom: 8, Right: 56}},
		giode.Text(text, styleCaption.With(giode.Styles{LineHeight: 18})))
}
