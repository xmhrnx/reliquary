package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// searchResults lists the folders and items a search found.
func searchResults(s *Shell, res vault.SearchResult) []giode.Element {
	if len(res.Folders) == 0 && len(res.Items) == 0 {
		return []giode.Element{emptyState("search", "No matches", "Nothing here has a name with those words.")}
	}
	var kids []giode.Element
	if len(res.Folders) > 0 {
		kids = append(kids, sectionLabel(plural(len(res.Folders), "folder", "folders")), folderGrid(s, res.Folders))
	}
	if len(res.Items) > 0 {
		kids = append(kids, sectionLabel(plural(len(res.Items), "item", "items")), itemGrid(s, res.Items))
	}
	return kids
}
