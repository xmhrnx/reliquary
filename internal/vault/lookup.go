package vault

// lookup indexes the index by ID and by parent, so the screens' reads
// don't scan every group, folder and item. It's rebuilt lazily after
// the index changes.
type lookup struct {
	rev     uint64
	groups  map[string]*Group
	folders map[string]*Folder
	items   map[string]*Item
	// childFolders and childItems are in index order.
	childFolders map[string][]*Folder
	childItems   map[string][]*Item
}

// Rev changes whenever groups, folders or items change, so the screens
// can tell when what they built from the vault is out of date.
func (v *Vault) Rev() uint64 {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.rev
}

// ItemCount is the number of items in the vault.
func (v *Vault) ItemCount() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return len(v.idx.Items)
}

// lookupLocked returns an up-to-date lookup; v.mu must be held, for
// reading at least.
func (v *Vault) lookupLocked() *lookup {
	v.lkMu.Lock()
	defer v.lkMu.Unlock()
	if v.lk != nil && v.lk.rev == v.rev {
		return v.lk
	}
	lk := &lookup{
		rev:          v.rev,
		groups:       make(map[string]*Group, len(v.idx.Groups)),
		folders:      make(map[string]*Folder, len(v.idx.Folders)),
		items:        make(map[string]*Item, len(v.idx.Items)),
		childFolders: map[string][]*Folder{},
		childItems:   map[string][]*Item{},
	}
	for _, g := range v.idx.Groups {
		lk.groups[g.ID] = g
	}
	for _, f := range v.idx.Folders {
		lk.folders[f.ID] = f
		lk.childFolders[f.Parent] = append(lk.childFolders[f.Parent], f)
	}
	for _, it := range v.idx.Items {
		lk.items[it.ID] = it
		lk.childItems[it.Parent] = append(lk.childItems[it.Parent], it)
	}
	v.lk = lk
	return lk
}
