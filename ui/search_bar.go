package ui

import "github.com/xmhrnx/giode/v2"

// SearchBar is the rounded search field at the top of a screen, with a
// clear button while it holds text.
type SearchBar struct {
	input *giode.InputElement
	clear *giode.IconButtonElement
}

func newSearchBar(placeholder string) *SearchBar {
	b := &SearchBar{}
	b.input = giode.Input.Text(placeholder, giode.Styles{Background: "transparent", BorderColor: "transparent",
		Padding: giode.SymmetricInset(4, 12), FontSize: 15, FlexGrow: 1}).Label("Search")
	b.clear = giode.IconButton(glyph("close", 18, "theme.muted"),
		giode.Styles{Background: "theme.text", Color: "theme.muted", BorderRadius: 99, Padding: giode.UniformInset(6)}).
		Variant(giode.IconButtonGhost).Label("Clear search").OnClick(func() {
		b.input.SetText("")
		b.input.Blur()
	})
	return b
}

// Query is the text searched for, trimmed.
func (b *SearchBar) Query() string { return trimmed(b.input.Text()) }

// View is the field.
func (b *SearchBar) View() giode.Element {
	border := hairline
	if b.input.Focused() {
		border = "theme.primary"
	}
	kids := []giode.Element{glyph("search", 20, "theme.muted"), b.input}
	if b.input.Text() != "" {
		kids = append(kids, b.clear)
	}
	return giode.Row(giode.Styles{FlexGrow: 1, Align: giode.AlignCenter, Gap: 4, Wrap: giode.WrapNoWrap, Height: 48,
		Background: "theme.surface", BorderRadius: 14, BorderWidth: 1, BorderColor: border,
		Padding: giode.Inset{Left: 14, Right: 6}}, kids...)
}
