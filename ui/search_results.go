package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// searchResults lists the folders and items a search found.
func searchResults(s *Shell, res vault.SearchResult, width int) []tileRow {
	if len(res.Folders) == 0 && len(res.Items) == 0 {
		return []tileRow{elementRow("no-matches", func() giode.Element {
			return emptyState("search", "No matches", "Nothing here has a name with those words.")
		})}
	}
	var rows []tileRow
	if len(res.Folders) > 0 {
		label := plural(len(res.Folders), "folder", "folders")
		rows = append(rows, elementRow("folders-label", func() giode.Element { return sectionLabel(label) }))
		rows = append(rows, folderRows(s, res.Folders, width)...)
	}
	if len(res.Items) > 0 {
		label := plural(len(res.Items), "item", "items")
		rows = append(rows, elementRow("items-label", func() giode.Element { return sectionLabel(label) }))
		rows = append(rows, itemRows(s, res.Items, width)...)
	}
	return rows
}
