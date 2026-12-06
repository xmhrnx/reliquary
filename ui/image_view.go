package ui

import (
	"image"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// maxViewSide is the longest side a photo is shown at; larger photos
// are scaled down to it so a 50-megapixel image fits in memory.
const maxViewSide = 4096

// ImageView shows a photo full screen, with pinch-to-zoom.
type ImageView struct {
	s        *Shell
	item     vault.Item
	img      image.Image
	failed   error
	zoom     *giode.ZoomElement
	closed   bool
	fallback *FileView
}

func newImageView(s *Shell, it vault.Item) *ImageView {
	v := &ImageView{s: s, item: it}
	v.zoom = giode.Zoomable(func() giode.Element {
		if v.img == nil {
			return giode.Box(giode.Styles{})
		}
		return giode.Image(v.img, giode.Styles{Width: -1, Height: -1, Fit: giode.FitContain})
	}).Limits(1, 8)
	go v.load()
	return v
}

func (v *ImageView) load() {
	var img image.Image
	data, err := v.s.vault.ReadBlobBytes(v.item.Blob, 256<<20)
	if err == nil {
		img, err = vault.DecodeImage(data)
	}
	if err == nil {
		img = vault.ScaleDown(img, maxViewSide)
	}
	v.s.app.Post(func() {
		if v.closed {
			return
		}
		v.img, v.failed = img, err
		if err != nil {
			v.fallback = newFileView(v.s, v.item, "This photo's format can't be shown inside Reliquary.")
		}
	})
}

// View is the photo, a spinner while it decrypts, or the file card when
// it can't be decoded (HEIC, RAW).
func (v *ImageView) View() giode.Element {
	switch {
	case v.fallback != nil:
		return v.fallback.View()
	case v.img == nil:
		return centered(giode.Spinner(giode.Styles{Width: 30, Height: 30, Color: "theme.primary"}))
	}
	return v.zoom
}

// Close drops the decoded photo.
func (v *ImageView) Close() {
	v.closed = true
	v.img = nil
}
