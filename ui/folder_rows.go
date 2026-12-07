package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// folderRows lays folders out in rows of tiles, in the chosen order,
// each in its group's color.
func folderRows(s *Shell, folders []vault.Folder, width int) []tileRow {
	vault.SortFolders(folders, s.sorter.Order())
	return gridRows("folders", len(folders), width, 160, 10,
		func(i int) any { return folders[i].ID },
		func(i int) giode.Element {
			c, _ := s.vault.Container(folders[i].ID)
			return folderTile(s, folders[i], c.Seal)
		})
}
