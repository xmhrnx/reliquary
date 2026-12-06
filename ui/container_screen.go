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
	fab    *Fab
}

func newContainerScreen(s *Shell, id string) *ContainerScreen {
	c := &ContainerScreen{s: s, id: id}
	c.scroll = giode.Scroll(c.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	c.back = newRoundButton("back", "Back", s.pop)
	c.more = newRoundButton("more", "Name, cover and delete", func() { s.containerActions.Open(id) })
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
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, c.scroll),
		),
		c.fab.View(),
	)
}

func (c *ContainerScreen) content() giode.Element {
	self, ok := c.s.vault.Container(c.id)
	if !ok {
		return giode.Box(giode.Styles{})
	}
	folders := c.s.vault.Folders(c.id)
	items := c.s.vault.Items(c.id)
	kids := []giode.Element{importBanner(c.s.progress)}
	if self.Cover != "" {
		kids = append(kids, giode.Box(giode.Styles{Width: -1, Height: 150, BorderRadius: cardRadius, Overflow: giode.OverflowHidden,
			Margin: giode.Inset{Bottom: 6}}, coverArt(c.s, self.Cover, self.Seal, self.Name, 48)))
	}
	if len(folders) == 0 && len(items) == 0 {
		kids = append(kids, emptyState("folder-plus", "Nothing here yet", "Tap Add to make a folder, or keep photos, videos, files and notes here."))
	}
	if len(folders) > 0 {
		tiles := make([]giode.Element, len(folders))
		for i, f := range folders {
			tiles[i] = folderTile(c.s, f, self.Seal)
		}
		kids = append(kids, sectionLabel("Folders"),
			giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(auto-fill, minmax(140, 1fr))", Gap: 8}, tiles...))
	}
	if len(items) > 0 {
		tiles := make([]giode.Element, len(items))
		for i, it := range items {
			tiles[i] = itemTile(c.s, it)
		}
		kids = append(kids, sectionLabel("Kept here"),
			giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(auto-fill, minmax(100, 1fr))", Gap: 4}, tiles...))
	}
	kids = append(kids, giode.Box(giode.Styles{Height: 110}))
	return giode.Stack(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: pagePad - 4, Right: pagePad - 4}}, kids...)
}

// Close does nothing: the screen holds no resources.
func (c *ContainerScreen) Close() {}
