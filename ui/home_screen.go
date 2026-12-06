package ui

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
	"github.com/xmhrnx/reliquary/ui/art"
)

// HomeScreen lists the groups.
type HomeScreen struct {
	s        *Shell
	scroll   *giode.ScrollElement
	settings *giode.IconButtonElement
	sort     *giode.IconButtonElement
	search   *SearchBar
	fab      *Fab
}

func newHomeScreen(s *Shell) *HomeScreen {
	h := &HomeScreen{s: s}
	h.scroll = giode.Scroll(h.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	h.settings = newRoundButton("sliders", "Settings", s.openSettings)
	h.sort = s.sorter.newButton()
	h.search = newSearchBar("Search everything")
	h.fab = newFab("plus", "New group", s.editor.NewGroup)
	return h
}

// View is the home screen.
func (h *HomeScreen) View() giode.Element {
	return giode.Box(giode.Styles{Width: -1, Height: -1},
		giode.Stack(giode.Styles{Width: -1, Height: -1},
			giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap,
				Padding: giode.Inset{Top: 16, Left: pagePad, Right: 10, Bottom: 4}},
				giode.Image(art.Mark(), giode.Styles{Width: 24, Height: 30, Fit: giode.FitContain}),
				giode.Text("Reliquary", styleDisplay.With(giode.Styles{FontSize: 22, FlexGrow: 1})),
				h.settings,
			),
			searchToolbar(pagePad, h.search, h.sort),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, h.scroll),
		),
		h.fab.View(),
	)
}

func (h *HomeScreen) content() giode.Element {
	groups := h.s.vault.Groups()
	kids := []giode.Element{importBanner(h.s.progress)}
	if q := h.search.Query(); q != "" {
		kids = append(kids, searchResults(h.s, h.s.vault.Search("", q))...)
	} else if len(groups) == 0 {
		kids = append(kids, emptyState("layers", "No groups yet", "A group holds photos, videos, documents and notes, in folders if you like."))
	} else {
		summary := fmt.Sprintf("%s · %s", plural(len(groups), "group", "groups"), plural(len(h.s.vault.AllItems()), "thing kept", "things kept"))
		kids = append(kids, giode.Box(giode.Styles{Padding: giode.Inset{Bottom: 14}},
			giode.Text(summary, styleCaption.With(giode.Styles{FontSize: 13.5}))))
		vault.SortGroups(groups, h.s.sorter.Order())
		cards := make([]giode.Element, len(groups))
		for i, g := range groups {
			cards[i] = groupCard(h.s, g)
		}
		kids = append(kids, giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(auto-fill, minmax(150, 1fr))", Gap: 12}, cards...))
	}
	kids = append(kids, giode.Box(giode.Styles{Height: 110}))
	return giode.Stack(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: pagePad, Right: pagePad, Top: 2}}, kids...)
}

// Close does nothing: the home screen lives as long as the app.
func (h *HomeScreen) Close() {}
