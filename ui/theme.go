package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The palettes: aubergine ink and antique brass in the dark, vellum and
// deep brass in the light, with verdigris as the second accent.
var (
	darkPalette = giode.Palette{
		Primary: "#D9AE62", OnPrimary: "#1C1306", Secondary: "#8C7A96",
		Background: "#110D15", Surface: "#1B1520", Border: "#3B2F45",
		Text: "#F2EADF", Muted: "#A898AE", Accent: "#62B5A6",
		Success: "#84C38F", Warning: "#E9B44F", Danger: "#E2675C", Info: "#86A9DA",
		Custom: map[string]giode.Color{
			"raised": "#261E2D", "sunken": "#0B080E", "scrim": "#07050A",
			"brassSoft": "#3A2E1C", "verdigrisSoft": "#18302C", "dangerSoft": "#3A1C1A",
		},
	}
	lightPalette = giode.Palette{
		Primary: "#85601F", OnPrimary: "#FFF8EB", Secondary: "#7A6A80",
		Background: "#F3ECE1", Surface: "#FFFAF2", Border: "#D6C7B3",
		Text: "#231B29", Muted: "#6C5F72", Accent: "#2C7568",
		Success: "#3D7A49", Warning: "#9A6A12", Danger: "#A8362D", Info: "#3B5F95",
		Custom: map[string]giode.Color{
			"raised": "#EADFCF", "sunken": "#E6DCCB", "scrim": "#1A141E",
			"brassSoft": "#F1E3C6", "verdigrisSoft": "#D6EAE5", "dangerSoft": "#F5DDD9",
		},
	}
)

// seal is a group's color when it has no cover: a two-stop gradient
// that white text reads on in both themes.
type seal struct{ from, to string }

var seals = []seal{
	{"#6E2536", "#B04A5C"}, // garnet
	{"#22605A", "#4C9C8E"}, // verdigris
	{"#283A73", "#4E68B0"}, // lapis
	{"#7C4F16", "#C08A36"}, // ochre
	{"#4C2F66", "#8A5FA8"}, // amethyst
	{"#3C5025", "#6F8C46"}, // moss
}

func sealOf(i int) seal {
	if i < 0 {
		i = -i
	}
	return seals[i%len(seals)]
}

// onSeal is the text drawn on covers and seals.
const onSeal = "#FFF6E8"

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
	cardRadius = 20
	tileRadius = 16
	maxContent = 760
)

// Shared text styles.
var (
	styleDisplay = giode.Styles{FontSize: 30, FontWeight: giode.FontWeightBold, Color: "theme.text", LetterSpacing: -0.4}
	styleTitle   = giode.Styles{FontSize: 20, FontWeight: giode.FontWeightSemiBold, Color: "theme.text"}
	styleBody    = giode.Styles{FontSize: 15, Color: "theme.text", LineHeight: 22}
	styleLabel   = giode.Styles{FontSize: 14, FontWeight: giode.FontWeightMedium, Color: "theme.text"}
	styleCaption = giode.Styles{FontSize: 12.5, Color: "theme.muted"}
	styleEyebrow = giode.Styles{FontSize: 11.5, FontWeight: giode.FontWeightSemiBold, Color: "theme.primary",
		LetterSpacing: 1.4, TextTransform: giode.TextTransformUppercase}
)

// Shared surfaces.
var (
	hairline     = giode.Mix("theme.text", "theme.surface", 0.08)
	pressedTint  = giode.Mix("theme.text", "theme.surface", 0.06)
	softShadow   = giode.BoxShadow{Y: 10, Blur: 28, Color: "#0000004D"}
	buttonShadow = giode.BoxShadow{Y: 8, Blur: 22, Color: "#00000059"}
)

// primaryButton styles a filled brass button.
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
