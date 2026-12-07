package ui

import (
	"image"
	"sync"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// maxCachedImages bounds the decoded previews kept in memory.
const maxCachedImages = 160

// imageCache decrypts and decodes previews and covers off the UI
// goroutine and keeps the most recently used ones.
type imageCache struct {
	app   *giode.App
	vault *vault.Vault

	mu      sync.Mutex
	entries map[string]*cachedImage
	tick    uint64
	// gen changes on clear, so loads started before a lock are dropped.
	gen uint64
	// loaded counts finished loads, for the tiles to redraw (version).
	loaded uint64
}

type cachedImage struct {
	img     image.Image
	failed  bool
	loading bool
	used    uint64
}

func newImageCache(app *giode.App, v *vault.Vault) *imageCache {
	return &imageCache{app: app, vault: v, entries: map[string]*cachedImage{}}
}

// get returns the decoded image of a blob, or nil while it loads or when
// it can't be shown.
func (c *imageCache) get(blob string) image.Image {
	if blob == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tick++
	if e, ok := c.entries[blob]; ok {
		e.used = c.tick
		return e.img
	}
	c.entries[blob] = &cachedImage{loading: true, used: c.tick}
	gen := c.gen
	go c.load(blob, gen)
	return nil
}

func (c *imageCache) load(blob string, gen uint64) {
	var img image.Image
	data, err := c.vault.ReadBlobBytes(blob, 16<<20)
	if err == nil {
		img, err = vault.DecodeImage(data)
	}
	c.mu.Lock()
	if c.gen == gen {
		if e, ok := c.entries[blob]; ok {
			e.img, e.failed, e.loading = img, err != nil, false
			c.loaded++
		}
		c.evictLocked()
	}
	c.mu.Unlock()
	c.app.Invalidate()
}

func (c *imageCache) evictLocked() {
	for len(c.entries) > maxCachedImages {
		var oldest string
		var at uint64 = ^uint64(0)
		for k, e := range c.entries {
			if !e.loading && e.used < at {
				oldest, at = k, e.used
			}
		}
		if oldest == "" {
			return
		}
		delete(c.entries, oldest)
	}
}

// version changes whenever a picture finished loading, so cached
// drawings of tiles waiting for one are redrawn.
func (c *imageCache) version() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loaded
}

// clear drops every decoded picture, as the app locks.
func (c *imageCache) clear() {
	c.mu.Lock()
	c.entries = map[string]*cachedImage{}
	c.gen++
	c.mu.Unlock()
}
