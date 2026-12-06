package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// folderGrid lays folders out in tiles, in the chosen order, each in
// its group's color.
func folderGrid(s *Shell, folders []vault.Folder) giode.Element {
	vault.SortFolders(folders, s.sorter.Order())
	tiles := make([]giode.Element, len(folders))
	for i, f := range folders {
		c, _ := s.vault.Container(f.ID)
		tiles[i] = folderTile(s, f, c.Seal)
	}
	return giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(auto-fill, minmax(160, 1fr))", Gap: 10}, tiles...)
}
