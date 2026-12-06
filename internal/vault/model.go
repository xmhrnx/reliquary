package vault

import "time"

// Group is a top-level collection. It holds folders and items.
type Group struct {
	ID string `json:"id"`
	// Name may be empty when the group has a cover.
	Name string `json:"name,omitempty"`
	// Cover is the blob of the cover image, empty for none.
	Cover string `json:"cover,omitempty"`
	// Seal picks the group's color when it has no cover.
	Seal    int       `json:"seal"`
	Created time.Time `json:"created"`
}

// Folder lives in a group or in another folder and holds folders and
// items.
type Folder struct {
	ID string `json:"id"`
	// Parent is the ID of the group or folder it's in.
	Parent  string    `json:"parent"`
	Name    string    `json:"name,omitempty"`
	Cover   string    `json:"cover,omitempty"`
	Created time.Time `json:"created"`
}

// Item is one kept thing: a file, a photo, a video or a note.
type Item struct {
	ID     string `json:"id"`
	Parent string `json:"parent"`
	Name   string `json:"name"`
	MIME   string `json:"mime"`
	Size   int64  `json:"size"`
	Blob   string `json:"blob"`
	// Preview is the blob of a small JPEG for the grid, empty when the
	// item has none.
	Preview  string    `json:"preview,omitempty"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

// Kind is the item's Kind, from its MIME type and name.
func (it *Item) Kind() Kind { return KindOf(it.MIME, it.Name) }

// Container is a group or a folder, as the screens show them.
type Container struct {
	ID      string
	Name    string
	Cover   string
	Seal    int
	IsGroup bool
	// Parent is empty for a group.
	Parent string
}

// Counts is how much a container holds directly.
type Counts struct {
	Folders, Items int
}

// index is what the sealed index file holds.
type index struct {
	Version int       `json:"version"`
	Groups  []*Group  `json:"groups"`
	Folders []*Folder `json:"folders"`
	Items   []*Item   `json:"items"`
}
