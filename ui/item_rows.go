package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// itemRows lays items out in rows of tiles, in the chosen order.
func itemRows(s *Shell, items []vault.Item, width int) []tileRow {
	vault.SortItems(items, s.sorter.Order())
	return gridRows("items", len(items), width, 100, 4,
		func(i int) any { return items[i].ID },
		func(i int) giode.Element { return itemTile(s, items[i]) })
}
