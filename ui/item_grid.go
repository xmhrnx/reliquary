package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// itemGrid lays items out in tiles, in the chosen order.
func itemGrid(s *Shell, items []vault.Item) giode.Element {
	vault.SortItems(items, s.sorter.Order())
	tiles := make([]giode.Element, len(items))
	for i, it := range items {
		tiles[i] = itemTile(s, it)
	}
	return giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(auto-fill, minmax(100, 1fr))", Gap: 4}, tiles...)
}
