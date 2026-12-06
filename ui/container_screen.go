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
	scroll *giode.ScrollElement
	back   *giode.IconButtonElement
	more   *giode.IconButtonElement
	sort   *giode.IconButtonElement
	search *SearchBar
	fab    *Fab
}

func newContainerScreen(s *Shell, id string) *ContainerScreen {
	c := &ContainerScreen{s: s, id: id}
	c.scroll = giode.Scroll(c.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	c.back = newRoundButton("back", "Back", s.pop)
	c.more = newRoundButton("more", "Name, cover and delete", func() { s.containerActions.Open(id) })
	c.sort = s.sorter.newButton()
	c.search = newSearchBar("Search in here")
	c.fab = newFab("plus", "Add", func() { s.adder.Open(id) })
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
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, c.scroll),
		),
		c.fab.View(),
	)
}

func (c *ContainerScreen) content() giode.Element {
	kids := []giode.Element{importBanner(c.s.progress)}
	if q := c.search.Query(); q != "" {
		kids = append(kids, searchResults(c.s, c.s.vault.Search(c.id, q))...)
	} else {
		kids = append(kids, c.contents()...)
	}
	kids = append(kids, giode.Box(giode.Styles{Height: 110}))
	return giode.Stack(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: pagePad - 4, Right: pagePad - 4}}, kids...)
}

// contents lists the folders and items the container holds.
func (c *ContainerScreen) contents() []giode.Element {
	folders := c.s.vault.Folders(c.id)
	items := c.s.vault.Items(c.id)
	if len(folders) == 0 && len(items) == 0 {
		return []giode.Element{emptyState("folder-plus", "Nothing here yet", "Tap Add to make a folder, or keep photos, videos, files and notes here.")}
	}
	var kids []giode.Element
	if len(folders) > 0 {
		kids = append(kids, sectionLabel("Folders"), folderGrid(c.s, folders))
	}
	if len(items) > 0 {
		kids = append(kids, sectionLabel("Files"), itemGrid(c.s, items))
	}
	return kids
}

// Close does nothing: the screen holds no resources.
func (c *ContainerScreen) Close() {}
