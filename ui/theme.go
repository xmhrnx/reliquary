package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The palettes: graphite and warm grey, with one flat accent of muted
// brass and a quiet grey-green for media.
var (
	darkPalette = giode.Palette{
		Primary: "#C2A878", OnPrimary: "#15130E", Secondary: "#8E979D",
		Background: "#0F1214", Surface: "#161A1E", Border: "#2B3137",
		Text: "#E4E6E3", Muted: "#8E979D", Accent: "#8FA8A0",
		Success: "#8DB596", Warning: "#D0A85C", Danger: "#D9776C", Info: "#8EA6C2",
		Custom: map[string]giode.Color{
			"raised": "#1D2227", "sunken": "#0A0C0E",
			"primarySoft": "#26231C", "accentSoft": "#1C2523", "dangerSoft": "#2E1E1C",
		},
	}
	lightPalette = giode.Palette{
		Primary: "#7A6233", OnPrimary: "#FFFFFF", Secondary: "#5E656B",
		Background: "#F2F1EE", Surface: "#FBFAF8", Border: "#D3D0C8",
		Text: "#1A1D20", Muted: "#5E656B", Accent: "#46635B",
		Success: "#3F6B4B", Warning: "#8A6414", Danger: "#9E3B31", Info: "#3E5878",
		Custom: map[string]giode.Color{
			"raised": "#E8E6E1", "sunken": "#E4E2DC",
			"primarySoft": "#ECE5D6", "accentSoft": "#DFE7E3", "dangerSoft": "#F1DEDA",
		},
	}
)

// seals are the muted colors that tell groups apart: a small mark on a
// group without a cover, never a fill.
var seals = []string{
	"#6B7C8C", // slate
	"#7A8F7E", // sage
	"#9A7B66", // clay
	"#85748C", // heather
	"#6A8794", // steel
	"#8A8662", // olive
}

func sealOf(i int) string {
	if i < 0 {
		i = -i
	}
	return seals[i%len(seals)]
}

// Theme preferences, saved with settings.
const (
	themeSystem = "system"
	themeDark   = "dark"
	themeLight  = "light"
	themeKey    = "theme"
)

// installPalettes registers both palettes.
func installPalettes() {
	giode.SetPalette(giode.ModeDark, darkPalette)
	giode.SetPalette(giode.ModeLight, lightPalette)
}

// themePref is the saved theme preference, dark by default.
func themePref() string {
	return settings.Value(themeKey, themeDark)
}

// applyTheme switches to the mode for a preference; systemDark is the
// platform's appearance, used for themeSystem.
func applyTheme(pref string, systemDark bool) {
	switch {
	case pref == themeLight, pref == themeSystem && !systemDark:
		giode.SetMode(giode.ModeLight)
	default:
		giode.SetMode(giode.ModeDark)
	}
}

// Shared sizes, in dp.
const (
	pagePad    = 20
	cardRadius = 12
	tileRadius = 10
	maxContent = 760
)

// Shared text styles.
var (
	styleDisplay = giode.Styles{FontSize: 26, FontWeight: giode.FontWeightSemiBold, Color: "theme.text"}
	styleTitle   = giode.Styles{FontSize: 20, FontWeight: giode.FontWeightSemiBold, Color: "theme.text"}
	styleBody    = giode.Styles{FontSize: 15, Color: "theme.text", LineHeight: 22}
	styleLabel   = giode.Styles{FontSize: 14, FontWeight: giode.FontWeightMedium, Color: "theme.text"}
	styleCaption = giode.Styles{FontSize: 12.5, Color: "theme.muted"}
	styleEyebrow = giode.Styles{FontSize: 11.5, FontWeight: giode.FontWeightMedium, Color: "theme.muted",
		LetterSpacing: 1.1, TextTransform: giode.TextTransformUppercase}
)

// Shared surfaces.
var (
	hairline     = giode.Mix("theme.text", "theme.surface", 0.08)
	pressedTint  = giode.Mix("theme.text", "theme.surface", 0.06)
	buttonShadow = giode.BoxShadow{Y: 4, Blur: 12, Color: "#00000040"}
)

// primaryButton styles a filled brass button.
func primaryButton() giode.Styles {
	return giode.Styles{Background: "theme.primary", Color: "theme.onprimary", BorderRadius: 10,
		Padding: giode.SymmetricInset(20, 14), FontSize: 15, FontWeight: giode.FontWeightSemiBold}
}

// quietButton styles a button on a raised tint.
func quietButton() giode.Styles {
	return giode.Styles{Background: "theme.raised", Color: "theme.text", BorderRadius: 10,
		Padding: giode.SymmetricInset(18, 13), FontSize: 15, FontWeight: giode.FontWeightMedium}
}

// glyph is one of the app's icons.
func glyph(name string, size int, color string) giode.Element {
	return giode.Icon(name, giode.Styles{Width: properties.Width(size), Height: properties.Height(size), Color: giode.Color(color)})
}
