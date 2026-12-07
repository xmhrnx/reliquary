package ui

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// ContainerScreen shows what a group or folder holds: its folders, then
// its items.
type ContainerScreen struct {
	s      *Shell
	id     string
	list   *TileList
	back   *giode.IconButtonElement
	more   *giode.IconButtonElement
	sort   *giode.IconButtonElement
	search *SearchBar
	fab    *Fab
}

func newContainerScreen(s *Shell, id string) *ContainerScreen {
	c := &ContainerScreen{s: s, id: id}
	c.back = newRoundButton("back", "Back", s.pop)
	c.more = newRoundButton("more", "Name, cover and delete", func() { s.containerActions.Open(id) })
	c.sort = s.sorter.newButton()
	c.search = newSearchBar("Search in here")
	c.fab = newFab("plus", "Add", func() { s.adder.Open(id) })
	c.list = newTileList(s, pagePad-4, func() listDeps { return currentDeps(s, c.search) }, c.rows)
	return c
}

// Stale reports whether the container was deleted.
func (c *ContainerScreen) Stale() bool {
	_, ok := c.s.vault.Container(c.id)
	return !ok
}

// View is the container screen.
func (c *ContainerScreen) View() giode.Element {
	path := c.s.vault.Path(c.id)
	if len(path) == 0 {
		return giode.Box(giode.Styles{})
	}
	self := path[len(path)-1]
	var crumbs []string
	for _, p := range path[:len(path)-1] {
		crumbs = append(crumbs, vault.DisplayName(p))
	}
	eyebrow := strings.Join(crumbs, " / ")
	if self.IsGroup {
		eyebrow = "Group"
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1},
		giode.Stack(giode.Styles{Width: -1, Height: -1},
			topBar(c.back, eyebrow, vault.DisplayName(self), c.more),
			searchToolbar(pagePad-4, c.search, c.sort),
			pageBanner(c.s.progress, pagePad-4),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, c.list.View()),
		),
		c.fab.View(),
	)
}

// rows are the folders and items the container holds, or what a search
// found.
func (c *ContainerScreen) rows(width int) []tileRow {
	var rows []tileRow
	if q := c.search.Query(); q != "" {
		rows = searchResults(c.s, c.s.vault.Search(c.id, q), width)
	} else {
		rows = c.contents(width)
	}
	return append(rows, bottomSpace())
}

// contents lists the folders and items the container holds.
func (c *ContainerScreen) contents(width int) []tileRow {
	folders := c.s.vault.Folders(c.id)
	items := c.s.vault.Items(c.id)
	if len(folders) == 0 && len(items) == 0 {
		return []tileRow{elementRow("empty", func() giode.Element {
			return emptyState("folder-plus", "Nothing here yet", "Tap Add to make a folder, or keep photos, videos, files and notes here.")
		})}
	}
	var rows []tileRow
	if len(folders) > 0 {
		rows = append(rows, elementRow("folders-label", func() giode.Element { return sectionLabel("Folders") }))
		rows = append(rows, folderRows(c.s, folders, width)...)
	}
	if len(items) > 0 {
		rows = append(rows, elementRow("items-label", func() giode.Element { return sectionLabel("Files") }))
		rows = append(rows, itemRows(c.s, items, width)...)
	}
	return rows
}

// Close does nothing: the screen holds no resources.
func (c *ContainerScreen) Close() {}
