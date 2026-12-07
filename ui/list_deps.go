package ui

import "github.com/xmhrnx/reliquary/internal/vault"

// listDeps is what a screen's rows are built from, beyond its own
// fixed fields.
type listDeps struct {
	rev   uint64
	order vault.Order
	query string
}

func currentDeps(s *Shell, search *SearchBar) listDeps {
	return listDeps{rev: s.vault.Rev(), order: s.sorter.Order(), query: search.Query()}
}
