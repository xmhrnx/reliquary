package ui

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// ReleaseScreen ("Send out") is where things leave the vault by
// default: a searchable list of every item, each shared through the
// system share sheet after the device lock passes.
type ReleaseScreen struct {
	s      *Shell
	scroll *giode.ScrollElement
	back   *giode.IconButtonElement
	search *giode.InputElement
}

func newReleaseScreen(s *Shell) *ReleaseScreen {
	r := &ReleaseScreen{s: s}
	r.scroll = giode.Scroll(r.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	r.back = newRoundButton("back", "Back", s.pop)
	r.search = giode.Input.Text("Search the vault", giode.Styles{BorderRadius: 14, Background: "theme.surface", BorderColor: "theme.border",
		Padding: giode.SymmetricInset(16, 13), FontSize: 15})
	return r
}

// View is the Send out screen.
func (r *ReleaseScreen) View() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		topBar(r.back, "Settings", "Send out"),
		giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Left: pagePad, Right: pagePad, Bottom: 8}}, r.search),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, r.scroll),
	)
}

func (r *ReleaseScreen) content() giode.Element {
	q := strings.ToLower(strings.TrimSpace(r.search.Text()))
	var rows []giode.Element
	for _, it := range r.s.vault.AllItems() {
		if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.Path), q) {
			continue
		}
		rows = append(rows, r.row(it))
	}
	hint := "Choose something to send. "
	if r.s.vault.Security().ShareNeedsAuth && r.s.vault.Security().Lock {
		hint += "You'll confirm it's you first."
	}
	kids := []giode.Element{giode.Box(giode.Styles{Padding: giode.Inset{Left: 4, Bottom: 8}}, giode.Text(hint, styleCaption))}
	if len(rows) == 0 {
		msg := "Nothing in the vault yet."
		if q != "" {
			msg = "Nothing matches."
		}
		kids = append(kids, emptyState("send", msg, "Things you keep show up here, ready to send out on purpose."))
	}
	kids = append(kids, rows...)
	return giode.Stack(giode.Styles{Width: -1, MaxWidth: maxContent, Gap: 2, Padding: giode.Inset{Left: pagePad - 8, Right: pagePad - 8, Bottom: 48}}, kids...)
}

func (r *ReleaseScreen) row(it vault.Located) giode.Element {
	id := it.ID
	return listRow("release", it.ID, rowSpec{icon: kindGlyph(it.Kind()), label: it.Name,
		detail: it.Path + " · " + humanSize(it.Size), chevron: true, onClick: func() { r.s.shareItem(id) }})
}

// Close does nothing: the screen holds no resources.
func (r *ReleaseScreen) Close() {}
