package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The palettes: deep navy and cool slate, with an electric blue accent
// and cyan for media.
var (
	darkPalette = giode.Palette{
		Primary: "#4C8DFF", OnPrimary: "#FFFFFF", Secondary: "#8A9BB8",
		Background: "#0B1220", Surface: "#111A2C", Border: "#22304A",
		Text: "#E6EDF7", Muted: "#8A9BB8", Accent: "#22D3EE",
		Success: "#34D399", Warning: "#FBBF24", Danger: "#F87171", Info: "#60A5FA",
		Custom: map[string]giode.Color{
			"raised": "#18233A", "sunken": "#070C16",
			"primarySoft": "#15274A", "accentSoft": "#0F2A36", "dangerSoft": "#3A1A22",
		},
	}
	lightPalette = giode.Palette{
		Primary: "#2563EB", OnPrimary: "#FFFFFF", Secondary: "#526079",
		Background: "#F4F7FB", Surface: "#FFFFFF", Border: "#D6DEEA",
		Text: "#0F172A", Muted: "#526079", Accent: "#0891B2",
		Success: "#059669", Warning: "#B45309", Danger: "#DC2626", Info: "#2563EB",
		Custom: map[string]giode.Color{
			"raised": "#EAF0F8", "sunken": "#E2E8F2",
			"primarySoft": "#DCE8FD", "accentSoft": "#D5F1F7", "dangerSoft": "#FDE2E2",
		},
	}
)

// seals are the cool colors that tell groups apart: a small mark on a
// group without a cover, never a fill.
var seals = []string{
	"#3B82F6", // blue
	"#06B6D4", // cyan
	"#6366F1", // indigo
	"#14B8A6", // teal
	"#8B5CF6", // violet
	"#0EA5E9", // sky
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
	cardRadius = 16
	tileRadius = 12
	maxContent = 760
	// ringRoom pads a sheet's content so the focus ring drawn outside its
	// controls (the first one is focused as the sheet opens) isn't cut
	// off by the sheet's edge.
	ringRoom = 4
)

// Shared text styles.
var (
	styleDisplay = giode.Styles{FontSize: 26, FontWeight: giode.FontWeightBold, Color: "theme.text"}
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
	buttonShadow = giode.BoxShadow{Y: 6, Blur: 18, Color: "#1D4ED855"}
)

// primaryButton styles a filled blue button.
func primaryButton() giode.Styles {
	return giode.Styles{Background: "theme.primary", Color: "theme.onprimary", BorderRadius: 14,
		Padding: giode.SymmetricInset(20, 14), FontSize: 15, FontWeight: giode.FontWeightSemiBold}
}

// quietButton styles a button on a raised tint.
func quietButton() giode.Styles {
	return giode.Styles{Background: "theme.raised", Color: "theme.text", BorderRadius: 14,
		Padding: giode.SymmetricInset(18, 13), FontSize: 15, FontWeight: giode.FontWeightMedium}
}

// glyph is one of the app's icons.
func glyph(name string, size int, color string) giode.Element {
	return giode.Icon(name, giode.Styles{Width: properties.Width(size), Height: properties.Height(size), Color: giode.Color(color)})
}
