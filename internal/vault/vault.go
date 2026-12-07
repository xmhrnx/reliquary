package vault

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	indexFile     = "index.rlq"
	securityFile  = "security.rlq"
	blobDir       = "blobs"
	indexPurpose  = "reliquary/index/v1"
	secPurpose    = "reliquary/security/v1"
	indexVersion  = 1
	maxCoverBytes = 8 << 20
)

// ErrNotFound is returned for an ID the vault doesn't hold.
var ErrNotFound = errors.New("vault: not found")

// Vault is the encrypted store. Its methods are safe from any
// goroutine.
type Vault struct {
	dir string
	key []byte

	mu  sync.RWMutex
	idx index
	sec Security
	// secSaved is whether security settings were ever saved.
	secSaved bool
	// rev counts changes to idx; lk is built from it on demand, under
	// lkMu since readers build it holding only the read lock.
	rev  uint64
	lkMu sync.Mutex
	lk   *lookup
}

// Exists reports whether dir holds a vault.
func Exists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, indexFile))
	return err == nil
}

// Open opens the vault in dir with the master key, creating an empty
// one when dir holds none.
func Open(dir string, key []byte) (*Vault, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("vault: key must be %d bytes", KeySize)
	}
	if err := os.MkdirAll(filepath.Join(dir, blobDir), 0o700); err != nil {
		return nil, err
	}
	v := &Vault{dir: dir, key: key, idx: index{Version: indexVersion}, sec: DefaultSecurity()}
	if err := v.load(); err != nil {
		return nil, err
	}
	return v, nil
}

func (v *Vault) load() error {
	data, err := os.ReadFile(filepath.Join(v.dir, indexFile))
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := v.saveLocked(); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		plain, err := openSmall(v.key, data, indexPurpose)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(plain, &v.idx); err != nil {
			return fmt.Errorf("vault: reading index: %w", err)
		}
		v.rev++
	}
	data, err = os.ReadFile(filepath.Join(v.dir, securityFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	plain, err := openSmall(v.key, data, secPurpose)
	if err != nil {
		// A damaged or replaced settings file falls back to the
		// locked-down defaults rather than to whatever it claims.
		return nil
	}
	if err := json.Unmarshal(plain, &v.sec); err != nil {
		v.sec = DefaultSecurity()
		return nil
	}
	v.secSaved = true
	return nil
}

// saveLocked writes the index; v.mu must be held for writing (or the
// vault not yet shared).
//
// Every change to idx is followed by saveLocked, and a failed save's
// rollback happens under the same lock, so bumping rev here covers
// both.
func (v *Vault) saveLocked() error {
	v.rev++
	plain, err := json.Marshal(v.idx)
	if err != nil {
		return err
	}
	sealed, err := sealSmall(v.key, plain, indexPurpose)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(v.dir, indexFile), sealed)
}

// Security returns the security settings.
func (v *Vault) Security() Security {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.sec
}

// SetSecurity saves the security settings, sealed so they can't be
// edited outside the app.
func (v *Vault) SetSecurity(s Security) error {
	plain, err := json.Marshal(s)
	if err != nil {
		return err
	}
	sealed, err := sealSmall(v.key, plain, secPurpose)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := writeFileAtomic(filepath.Join(v.dir, securityFile), sealed); err != nil {
		return err
	}
	v.sec = s
	v.secSaved = true
	return nil
}

// SecuritySaved reports whether security settings were ever saved, so
// the app can pick first-run defaults for the device.
func (v *Vault) SecuritySaved() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.secSaved
}

// Groups returns the groups, oldest first.
func (v *Vault) Groups() []Group {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make([]Group, len(v.idx.Groups))
	for i, g := range v.idx.Groups {
		out[i] = *g
	}
	return out
}

// Container returns the group or folder with the ID.
func (v *Vault) Container(id string) (Container, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.containerLocked(id)
}

func (v *Vault) containerLocked(id string) (Container, bool) {
	lk := v.lookupLocked()
	if g, ok := lk.groups[id]; ok {
		return Container{ID: g.ID, Name: g.Name, Cover: g.Cover, Seal: g.Seal, IsGroup: true}, true
	}
	if f, ok := lk.folders[id]; ok {
		return Container{ID: f.ID, Name: f.Name, Cover: f.Cover, Parent: f.Parent, Seal: v.sealOfLocked(f.Parent)}, true
	}
	return Container{}, false
}

// sealOfLocked is the seal of the group a container is in, so folders
// share their group's color.
func (v *Vault) sealOfLocked(id string) int {
	lk := v.lookupLocked()
	for i := 0; i < 64 && id != ""; i++ {
		if g, ok := lk.groups[id]; ok {
			return g.Seal
		}
		f, ok := lk.folders[id]
		if !ok {
			break
		}
		id = f.Parent
	}
	return 0
}

// Path returns the containers from the group down to id, inclusive.
func (v *Vault) Path(id string) []Container {
	v.mu.RLock()
	defer v.mu.RUnlock()
	var path []Container
	for i := 0; i < 64 && id != ""; i++ {
		c, ok := v.containerLocked(id)
		if !ok {
			break
		}
		path = append([]Container{c}, path...)
		id = c.Parent
	}
	return path
}

// Folders returns the folders directly in a container, by name.
func (v *Vault) Folders(parent string) []Folder {
	v.mu.RLock()
	defer v.mu.RUnlock()
	children := v.lookupLocked().childFolders[parent]
	out := make([]Folder, len(children))
	for i, f := range children {
		out[i] = *f
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Items returns the items directly in a container, newest first.
func (v *Vault) Items(parent string) []Item {
	v.mu.RLock()
	defer v.mu.RUnlock()
	children := v.lookupLocked().childItems[parent]
	out := make([]Item, len(children))
	for i, it := range children {
		out[i] = *it
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

// Item returns the item with the ID.
func (v *Vault) Item(id string) (Item, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if it := v.itemLocked(id); it != nil {
		return *it, true
	}
	return Item{}, false
}

func (v *Vault) itemLocked(id string) *Item {
	return v.lookupLocked().items[id]
}

// CountsOf returns what a container holds directly.
func (v *Vault) CountsOf(id string) Counts {
	v.mu.RLock()
	defer v.mu.RUnlock()
	lk := v.lookupLocked()
	return Counts{Folders: len(lk.childFolders[id]), Items: len(lk.childItems[id])}
}

// Located is an item with the names of the containers it's in.
type Located struct {
	Item
	Path string
}

// AllItems returns every item with its location, newest first.
func (v *Vault) AllItems() []Located {
	v.mu.RLock()
	items := make([]Item, len(v.idx.Items))
	for i, it := range v.idx.Items {
		items[i] = *it
	}
	v.mu.RUnlock()
	out := make([]Located, len(items))
	for i, it := range items {
		var names []string
		for _, c := range v.Path(it.Parent) {
			names = append(names, DisplayName(c))
		}
		out[i] = Located{Item: it, Path: strings.Join(names, " / ")}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

// DisplayName is the name a container is shown with; a container with
// only a cover is shown as "Untitled".
func DisplayName(c Container) string {
	if strings.TrimSpace(c.Name) == "" {
		return "Untitled"
	}
	return c.Name
}

// CoverChange says what to do with a container's cover.
type CoverChange struct {
	// Keep leaves the cover as it is; otherwise Data replaces it, and
	// empty Data removes it.
	Keep bool
	Data []byte
}

// ErrNameOrCover is returned for a group or folder with neither a name
// nor a cover.
var ErrNameOrCover = errors.New("give it a name, a cover image, or both")

// CreateGroup adds a group. A group needs a name, a cover, or both.
func (v *Vault) CreateGroup(name string, cover []byte, seal int) (Group, error) {
	name = strings.TrimSpace(name)
	if name == "" && len(cover) == 0 {
		return Group{}, ErrNameOrCover
	}
	blob, err := v.coverBlob(cover)
	if err != nil {
		return Group{}, err
	}
	g := &Group{ID: newID(), Name: name, Cover: blob, Seal: seal, Created: time.Now()}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.idx.Groups = append(v.idx.Groups, g)
	if err := v.saveLocked(); err != nil {
		v.idx.Groups = v.idx.Groups[:len(v.idx.Groups)-1]
		return Group{}, err
	}
	return *g, nil
}

// CreateFolder adds a folder to a group or folder.
func (v *Vault) CreateFolder(parent, name string, cover []byte) (Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" && len(cover) == 0 {
		return Folder{}, ErrNameOrCover
	}
	if _, ok := v.Container(parent); !ok {
		return Folder{}, ErrNotFound
	}
	blob, err := v.coverBlob(cover)
	if err != nil {
		return Folder{}, err
	}
	f := &Folder{ID: newID(), Parent: parent, Name: name, Cover: blob, Created: time.Now()}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.idx.Folders = append(v.idx.Folders, f)
	if err := v.saveLocked(); err != nil {
		v.idx.Folders = v.idx.Folders[:len(v.idx.Folders)-1]
		return Folder{}, err
	}
	return *f, nil
}

// UpdateContainer renames a group or folder and changes its cover.
func (v *Vault) UpdateContainer(id, name string, cover CoverChange) error {
	name = strings.TrimSpace(name)
	c, ok := v.Container(id)
	if !ok {
		return ErrNotFound
	}
	hasCover := (cover.Keep && c.Cover != "") || (!cover.Keep && len(cover.Data) > 0)
	if name == "" && !hasCover {
		return ErrNameOrCover
	}
	newBlob := c.Cover
	if !cover.Keep {
		b, err := v.coverBlob(cover.Data)
		if err != nil {
			return err
		}
		newBlob = b
	}
	v.mu.Lock()
	for _, g := range v.idx.Groups {
		if g.ID == id {
			g.Name, g.Cover = name, newBlob
		}
	}
	for _, f := range v.idx.Folders {
		if f.ID == id {
			f.Name, f.Cover = name, newBlob
		}
	}
	err := v.saveLocked()
	v.mu.Unlock()
	if err != nil {
		return err
	}
	if !cover.Keep && c.Cover != "" {
		v.removeBlobs(c.Cover)
	}
	return nil
}

// UseAsCover makes an image item's preview the cover of a container.
func (v *Vault) UseAsCover(containerID, itemID string) error {
	it, ok := v.Item(itemID)
	if !ok || it.Preview == "" {
		return errors.New("only photos can be used as a cover")
	}
	data, err := v.ReadBlobBytes(it.Preview, maxCoverBytes)
	if err != nil {
		return err
	}
	c, ok := v.Container(containerID)
	if !ok {
		return ErrNotFound
	}
	return v.UpdateContainer(containerID, c.Name, CoverChange{Data: data})
}

// DeleteContainer removes a group or folder and everything in it.
func (v *Vault) DeleteContainer(id string) error {
	v.mu.Lock()
	doomed := map[string]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, f := range v.idx.Folders {
			if doomed[f.Parent] && !doomed[f.ID] {
				doomed[f.ID] = true
				changed = true
			}
		}
	}
	var blobs []string
	var groups []*Group
	for _, g := range v.idx.Groups {
		if doomed[g.ID] {
			blobs = append(blobs, g.Cover)
			continue
		}
		groups = append(groups, g)
	}
	var folders []*Folder
	for _, f := range v.idx.Folders {
		if doomed[f.ID] {
			blobs = append(blobs, f.Cover)
			continue
		}
		folders = append(folders, f)
	}
	var items []*Item
	for _, it := range v.idx.Items {
		if doomed[it.Parent] {
			blobs = append(blobs, it.Blob, it.Preview)
			continue
		}
		items = append(items, it)
	}
	old := v.idx
	v.idx.Groups, v.idx.Folders, v.idx.Items = groups, folders, items
	if err := v.saveLocked(); err != nil {
		v.idx = old
		v.mu.Unlock()
		return err
	}
	v.mu.Unlock()
	v.removeBlobs(blobs...)
	return nil
}

// AddItem seals the content of r into the vault as a new item in
// parent. preview, when given, is a small JPEG shown in the grid.
func (v *Vault) AddItem(parent, name, mimeType string, r io.Reader, preview []byte) (Item, error) {
	if _, ok := v.Container(parent); !ok {
		return Item{}, ErrNotFound
	}
	blob, size, err := v.writeBlob(r)
	if err != nil {
		return Item{}, err
	}
	prev := ""
	if len(preview) > 0 {
		if prev, _, err = v.writeBlob(bytes.NewReader(preview)); err != nil {
			v.removeBlobs(blob)
			return Item{}, err
		}
	}
	now := time.Now()
	it := &Item{ID: newID(), Parent: parent, Name: strings.TrimSpace(name), MIME: mimeType, Size: size,
		Blob: blob, Preview: prev, Created: now, Modified: now}
	if it.Name == "" {
		it.Name = "Untitled"
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.idx.Items = append(v.idx.Items, it)
	if err := v.saveLocked(); err != nil {
		v.idx.Items = v.idx.Items[:len(v.idx.Items)-1]
		v.removeBlobs(blob, prev)
		return Item{}, err
	}
	return *it, nil
}

// ReplaceContent seals new content for an item (an edited note).
func (v *Vault) ReplaceContent(id, name string, r io.Reader) error {
	blob, size, err := v.writeBlob(r)
	if err != nil {
		return err
	}
	v.mu.Lock()
	it := v.itemLocked(id)
	if it == nil {
		v.mu.Unlock()
		v.removeBlobs(blob)
		return ErrNotFound
	}
	old := *it
	it.Blob, it.Size, it.Modified = blob, size, time.Now()
	if n := strings.TrimSpace(name); n != "" {
		it.Name = n
	}
	if err := v.saveLocked(); err != nil {
		*it = old
		v.mu.Unlock()
		v.removeBlobs(blob)
		return err
	}
	v.mu.Unlock()
	v.removeBlobs(old.Blob)
	return nil
}

// RenameItem renames an item.
func (v *Vault) RenameItem(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("a name is needed")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	it := v.itemLocked(id)
	if it == nil {
		return ErrNotFound
	}
	old := it.Name
	it.Name, it.Modified = name, time.Now()
	if err := v.saveLocked(); err != nil {
		it.Name = old
		return err
	}
	return nil
}

// DeleteItem removes an item and its sealed content.
func (v *Vault) DeleteItem(id string) error {
	v.mu.Lock()
	var kept []*Item
	var gone *Item
	for _, it := range v.idx.Items {
		if it.ID == id {
			gone = it
			continue
		}
		kept = append(kept, it)
	}
	if gone == nil {
		v.mu.Unlock()
		return ErrNotFound
	}
	old := v.idx.Items
	v.idx.Items = kept
	if err := v.saveLocked(); err != nil {
		v.idx.Items = old
		v.mu.Unlock()
		return err
	}
	v.mu.Unlock()
	v.removeBlobs(gone.Blob, gone.Preview)
	return nil
}

// ReadBlob writes a blob's plaintext to w.
func (v *Vault) ReadBlob(blob string, w io.Writer) error {
	f, err := os.Open(v.blobPath(blob))
	if err != nil {
		return err
	}
	defer f.Close()
	return decryptStream(v.key, w, f)
}

// ErrTooLarge is returned by ReadBlobBytes for content over its limit.
var ErrTooLarge = errors.New("vault: too large to open here")

// ReadBlobBytes returns a blob's plaintext, up to max bytes.
func (v *Vault) ReadBlobBytes(blob string, max int64) ([]byte, error) {
	var buf limitedBuffer
	buf.max = max
	if err := v.ReadBlob(blob, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Export writes an item's plaintext to a new file under dir, named
// after the item, and returns its path. The caller removes it.
func (v *Vault) Export(id, dir string) (string, error) {
	it, ok := v.Item(id)
	if !ok {
		return "", ErrNotFound
	}
	sub := filepath.Join(dir, newID())
	if err := os.MkdirAll(sub, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(sub, SafeFileName(it.Name))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if err := v.ReadBlob(it.Blob, f); err != nil {
		f.Close()
		os.RemoveAll(sub)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.RemoveAll(sub)
		return "", err
	}
	return path, nil
}

// SafeFileName strips path separators and other characters file systems
// refuse from a name.
func SafeFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 32 {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	name = strings.Trim(name, ". ")
	if name == "" {
		return "item"
	}
	return name
}

func (v *Vault) coverBlob(cover []byte) (string, error) {
	if len(cover) == 0 {
		return "", nil
	}
	if len(cover) > maxCoverBytes {
		return "", errors.New("the cover image is too large")
	}
	blob, _, err := v.writeBlob(bytes.NewReader(cover))
	return blob, err
}

// writeBlob seals r into a new blob file, written under a temporary
// name and renamed into place so a crash never leaves half a blob.
func (v *Vault) writeBlob(r io.Reader) (string, int64, error) {
	id := newID()
	tmp, err := os.CreateTemp(filepath.Join(v.dir, blobDir), "incoming-*")
	if err != nil {
		return "", 0, err
	}
	size, err := encryptStream(v.key, tmp, r)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), v.blobPath(id))
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", 0, err
	}
	return id, size, nil
}

func (v *Vault) blobPath(id string) string {
	return filepath.Join(v.dir, blobDir, SafeFileName(id))
}

func (v *Vault) removeBlobs(ids ...string) {
	for _, id := range ids {
		if id != "" {
			os.Remove(v.blobPath(id))
		}
	}
}

func newID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("vault: no randomness: " + err.Error())
	}
	return hex.EncodeToString(b)
}

func randRead(b []byte) (int, error) { return rand.Read(b) }

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// limitedBuffer is a bytes.Buffer that refuses to grow past max.
type limitedBuffer struct {
	bytes.Buffer
	max int64
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if int64(b.Len()+len(p)) > b.max {
		return 0, ErrTooLarge
	}
	return b.Buffer.Write(p)
}
