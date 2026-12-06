package vault

import (
	"sort"
	"strings"
)

// Order is how groups, folders and items are listed.
type Order string

// The orders. Size applies to items; groups and folders fall back to
// their names.
const (
	OrderNameAsc  Order = "name"
	OrderNameDesc Order = "name-desc"
	OrderNewest   Order = "newest"
	OrderOldest   Order = "oldest"
	OrderLargest  Order = "largest"
	OrderKind     Order = "kind"
)

// Orders lists every order, in the order a menu shows them.
var Orders = []Order{OrderNameAsc, OrderNameDesc, OrderNewest, OrderOldest, OrderLargest, OrderKind}

// ParseOrder reads a saved order, falling back to OrderNewest.
func ParseOrder(s string) Order {
	for _, o := range Orders {
		if string(o) == s {
			return o
		}
	}
	return OrderNewest
}

func nameLess(a, b string) bool {
	la, lb := strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	if la != lb {
		return la < lb
	}
	return a < b
}

// SortGroups orders groups in place.
func SortGroups(gs []Group, o Order) {
	sort.SliceStable(gs, func(i, j int) bool {
		a, b := gs[i], gs[j]
		switch o {
		case OrderNameDesc:
			return nameLess(b.Name, a.Name)
		case OrderNewest:
			return a.Created.After(b.Created)
		case OrderOldest:
			return a.Created.Before(b.Created)
		}
		return nameLess(a.Name, b.Name)
	})
}

// SortFolders orders folders in place.
func SortFolders(fs []Folder, o Order) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		switch o {
		case OrderNameDesc:
			return nameLess(b.Name, a.Name)
		case OrderNewest:
			return a.Created.After(b.Created)
		case OrderOldest:
			return a.Created.Before(b.Created)
		}
		return nameLess(a.Name, b.Name)
	})
}

// SortItems orders items in place.
func SortItems(items []Item, o Order) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		switch o {
		case OrderNameDesc:
			return nameLess(b.Name, a.Name)
		case OrderNewest:
			return a.Created.After(b.Created)
		case OrderOldest:
			return a.Created.Before(b.Created)
		case OrderLargest:
			if a.Size != b.Size {
				return a.Size > b.Size
			}
		case OrderKind:
			if ka, kb := kindRank(a.Kind()), kindRank(b.Kind()); ka != kb {
				return ka < kb
			}
		}
		return nameLess(a.Name, b.Name)
	})
}

// kindRank puts other files after photos, videos, audio, text and PDFs.
func kindRank(k Kind) int {
	if k == KindFile {
		return int(KindPDF) + 1
	}
	return int(k)
}

// Matches reports whether a name holds every word of a query, ignoring
// case. An empty query matches everything.
func Matches(name, query string) bool {
	name = strings.ToLower(name)
	for _, w := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(name, w) {
			return false
		}
	}
	return true
}

// SearchResult is what a search found.
type SearchResult struct {
	Folders []Folder
	Items   []Item
}

// Search finds the folders and items under root (everything when root
// is empty) whose names match query, root itself excluded.
func (v *Vault) Search(root, query string) SearchResult {
	v.mu.RLock()
	defer v.mu.RUnlock()
	var res SearchResult
	if strings.TrimSpace(query) == "" {
		return res
	}
	parents := map[string]string{}
	for _, f := range v.idx.Folders {
		parents[f.ID] = f.Parent
	}
	under := func(parent string) bool {
		if root == "" {
			return true
		}
		for id, n := parent, 0; id != "" && n < 1000; id, n = parents[id], n+1 {
			if id == root {
				return true
			}
		}
		return false
	}
	for _, f := range v.idx.Folders {
		if Matches(f.Name, query) && under(f.Parent) {
			res.Folders = append(res.Folders, *f)
		}
	}
	for _, it := range v.idx.Items {
		if Matches(it.Name, query) && under(it.Parent) {
			res.Items = append(res.Items, *it)
		}
	}
	return res
}
