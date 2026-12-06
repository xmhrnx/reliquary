// Package art holds the app's artwork: the shield mark from its icon.
package art

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"
)

//go:embed mark.png
var markPNG []byte

var (
	markOnce sync.Once
	mark     image.Image
)

// Mark is the shield with its keyhole, transparent around it.
func Mark() image.Image {
	markOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(markPNG))
		if err != nil {
			img = image.NewNRGBA(image.Rect(0, 0, 1, 1))
		}
		mark = img
	})
	return mark
}
