// Package art holds the app's artwork: the crest from its icon.
package art

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"
)

//go:embed crest.png
var crestPNG []byte

var (
	crestOnce sync.Once
	crest     image.Image
)

// Crest is the reliquary mark, transparent around it.
func Crest() image.Image {
	crestOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(crestPNG))
		if err != nil {
			img = image.NewNRGBA(image.Rect(0, 0, 1, 1))
		}
		crest = img
	})
	return crest
}
