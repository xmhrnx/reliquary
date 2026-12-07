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
	list     *TileList
	settings *giode.IconButtonElement
	sort     *giode.IconButtonElement
	search   *SearchBar
	fab      *Fab
}

func newHomeScreen(s *Shell) *HomeScreen {
	h := &HomeScreen{s: s}
	h.settings = newRoundButton("sliders", "Settings", s.openSettings)
	h.sort = s.sorter.newButton()
	h.search = newSearchBar("Search everything")
	h.fab = newFab("plus", "New group", s.editor.NewGroup)
	h.list = newTileList(s, pagePad, func() listDeps { return currentDeps(s, h.search) }, h.rows)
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
			pageBanner(h.s.progress, pagePad),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, h.list.View()),
		),
		h.fab.View(),
	)
}

// rows are the groups, or what a search found.
func (h *HomeScreen) rows(width int) []tileRow {
	var rows []tileRow
	if q := h.search.Query(); q != "" {
		rows = searchResults(h.s, h.s.vault.Search("", q), width)
	} else if groups := h.s.vault.Groups(); len(groups) == 0 {
		rows = []tileRow{elementRow("empty", func() giode.Element {
			return emptyState("layers", "No groups yet", "A group holds photos, videos, documents and notes, in folders if you like.")
		})}
	} else {
		summary := fmt.Sprintf("%s · %s", plural(len(groups), "group", "groups"), plural(h.s.vault.ItemCount(), "thing kept", "things kept"))
		rows = append(rows, elementRow("summary", func() giode.Element {
			return giode.Box(giode.Styles{Padding: giode.Inset{Bottom: 14}}, giode.Text(summary, styleCaption.With(giode.Styles{FontSize: 13.5})))
		}))
		vault.SortGroups(groups, h.s.sorter.Order())
		rows = append(rows, gridRows("groups", len(groups), width, 150, 12,
			func(i int) any { return groups[i].ID },
			func(i int) giode.Element { return groupCard(h.s, groups[i]) })...)
	}
	return append(rows, bottomSpace())
}

// Close does nothing: the home screen lives as long as the app.
func (h *HomeScreen) Close() {}
