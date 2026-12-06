package vault

import (
	"archive/zip"
	"fmt"
	"io"
	"path"
	"strings"
)

// Progress reports how many items of a long job are done.
type Progress func(done, total int)

// ExtractItem writes an item's plaintext to w.
func (v *Vault) ExtractItem(id string, w io.Writer) error {
	it, ok := v.Item(id)
	if !ok {
		return ErrNotFound
	}
	return v.ReadBlob(it.Blob, w)
}

// ExtractZip writes a container (or, with root "", the whole vault) to
// w as a plain zip archive laid out as groups, folders and files.
// Nothing in it is encrypted.
func (v *Vault) ExtractZip(root string, w io.Writer, progress Progress) error {
	type entry struct {
		path string
		item Item
	}
	var entries []entry
	var dirs []string
	used := map[string]bool{}
	unique := func(p string) string {
		if !used[strings.ToLower(p)] {
			used[strings.ToLower(p)] = true
			return p
		}
		ext := path.Ext(p)
		base := strings.TrimSuffix(p, ext)
		for i := 2; ; i++ {
			c := fmt.Sprintf("%s (%d)%s", base, i, ext)
			if !used[strings.ToLower(c)] {
				used[strings.ToLower(c)] = true
				return c
			}
		}
	}
	var walk func(id, prefix string, depth int)
	walk = func(id, prefix string, depth int) {
		if depth > 64 {
			return
		}
		for _, f := range v.Folders(id) {
			dir := unique(path.Join(prefix, SafeFileName(DisplayName(Container{Name: f.Name}))))
			dirs = append(dirs, dir+"/")
			walk(f.ID, dir, depth+1)
		}
		for _, it := range v.Items(id) {
			entries = append(entries, entry{path: unique(path.Join(prefix, SafeFileName(it.Name))), item: it})
		}
	}
	if root == "" {
		for _, g := range v.Groups() {
			dir := unique(SafeFileName(DisplayName(Container{Name: g.Name})))
			dirs = append(dirs, dir+"/")
			walk(g.ID, dir, 0)
		}
	} else {
		c, ok := v.Container(root)
		if !ok {
			return ErrNotFound
		}
		dir := unique(SafeFileName(DisplayName(c)))
		dirs = append(dirs, dir+"/")
		walk(root, dir, 0)
	}

	zw := zip.NewWriter(w)
	for _, d := range dirs {
		if _, err := zw.Create(d); err != nil {
			return err
		}
	}
	for i, e := range entries {
		method := zip.Deflate
		switch e.item.Kind() {
		case KindImage, KindVideo, KindAudio:
			method = zip.Store // already compressed
		}
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: e.path, Method: method, Modified: e.item.Modified})
		if err != nil {
			return err
		}
		if err := v.ReadBlob(e.item.Blob, fw); err != nil {
			return fmt.Errorf("%s: %w", e.item.Name, err)
		}
		if progress != nil {
			progress(i+1, len(entries))
		}
	}
	return zw.Close()
}
