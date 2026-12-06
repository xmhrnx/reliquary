package vault

import (
	"errors"
	"sort"
	"strings"
)

// ErrBadMove is returned for a move into the item's own place, or a
// folder into itself or a folder inside it.
var ErrBadMove = errors.New("it can't be moved there")

// Destination is a group or folder something can be moved into, with
// how deep it sits under its group.
type Destination struct {
	Container
	Depth int
}

// Destinations lists every group with its folders under it, depth
// first, by name.
func (v *Vault) Destinations() []Destination {
	v.mu.RLock()
	defer v.mu.RUnlock()
	children := map[string][]*Folder{}
	for _, f := range v.idx.Folders {
		children[f.Parent] = append(children[f.Parent], f)
	}
	for _, kids := range children {
		sort.SliceStable(kids, func(i, j int) bool { return strings.ToLower(kids[i].Name) < strings.ToLower(kids[j].Name) })
	}
	var out []Destination
	var walk func(parent string, seal, depth int)
	walk = func(parent string, seal, depth int) {
		if depth > 64 {
			return
		}
		for _, f := range children[parent] {
			out = append(out, Destination{Container: Container{ID: f.ID, Name: f.Name, Cover: f.Cover, Parent: f.Parent, Seal: seal}, Depth: depth})
			walk(f.ID, seal, depth+1)
		}
	}
	for _, g := range v.idx.Groups {
		out = append(out, Destination{Container: Container{ID: g.ID, Name: g.Name, Cover: g.Cover, Seal: g.Seal, IsGroup: true}})
		walk(g.ID, g.Seal, 1)
	}
	return out
}

// MoveItem puts an item in another group or folder.
func (v *Vault) MoveItem(id, parent string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	it := v.itemLocked(id)
	if it == nil {
		return ErrNotFound
	}
	if _, ok := v.containerLocked(parent); !ok {
		return ErrNotFound
	}
	if it.Parent == parent {
		return ErrBadMove
	}
	old := it.Parent
	it.Parent = parent
	if err := v.saveLocked(); err != nil {
		it.Parent = old
		return err
	}
	return nil
}

// MoveFolder puts a folder, with everything in it, in another group or
// folder.
func (v *Vault) MoveFolder(id, parent string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	var f *Folder
	for _, x := range v.idx.Folders {
		if x.ID == id {
			f = x
		}
	}
	if f == nil {
		return ErrNotFound
	}
	if _, ok := v.containerLocked(parent); !ok {
		return ErrNotFound
	}
	if f.Parent == parent || v.withinLocked(parent, id) {
		return ErrBadMove
	}
	old := f.Parent
	f.Parent = parent
	if err := v.saveLocked(); err != nil {
		f.Parent = old
		return err
	}
	return nil
}

// CanMoveFolderTo reports whether a folder may move into parent: not
// where it already is, not into itself or a folder inside it.
func (v *Vault) CanMoveFolderTo(id, parent string) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	for _, f := range v.idx.Folders {
		if f.ID == id {
			return f.Parent != parent && !v.withinLocked(parent, id)
		}
	}
	return false
}

// withinLocked reports whether container c is ancestor or c itself.
func (v *Vault) withinLocked(c, ancestor string) bool {
	for i := 0; i < 64 && c != ""; i++ {
		if c == ancestor {
			return true
		}
		cont, ok := v.containerLocked(c)
		if !ok {
			return false
		}
		c = cont.Parent
	}
	return false
}
