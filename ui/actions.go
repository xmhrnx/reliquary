package ui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/system/share"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// maxPreviewSource is the largest image a grid preview is made from;
// bigger ones are kept without one.
const maxPreviewSource = 64 << 20

// importFiles lets the user pick any files and seals them into parent.
func (s *Shell) importFiles(parent string) {
	s.importFrom(parent, func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.Pick(ctx, s.app, files.PickOptions{Multiple: true})
	})
}

// importMedia lets the user pick photos and videos, as the originals.
func (s *Shell) importMedia(parent string) {
	s.importFrom(parent, func(ctx context.Context) ([]giode.PickedFile, error) {
		return files.PickMedia(ctx, s.app, files.MediaOptions{})
	})
}

func (s *Shell) importFrom(parent string, pick func(context.Context) ([]giode.PickedFile, error)) {
	if s.progress.active {
		s.toasts.Show(giode.ToastInfo, "Still sealing the last batch")
		return
	}
	s.systemSheets.Add(1)
	go func() {
		picked, err := pick(context.Background())
		s.app.Post(func() { s.systemSheets.Add(-1) })
		if err != nil {
			s.app.Post(func() { s.fail("Couldn't pick: ", err) })
			return
		}
		if len(picked) == 0 {
			return
		}
		s.app.Post(func() { s.progress = importProgress{active: true, total: len(picked)} })
		var failed []string
		for i, f := range picked {
			if err := s.sealPicked(parent, f); err != nil {
				failed = append(failed, fmt.Sprintf("%s (%v)", f.Name, err))
			}
			done := i + 1
			s.app.Post(func() { s.progress.done = done })
		}
		s.app.Post(func() {
			s.progress = importProgress{}
			switch {
			case len(failed) > 0:
				s.toasts.Show(giode.ToastError, "Couldn't keep "+strings.Join(failed, ", "))
			case len(picked) == 1:
				s.toasts.Show(giode.ToastSuccess, "Sealed in the vault")
			default:
				s.toasts.Show(giode.ToastSuccess, fmt.Sprintf("%d things sealed in the vault", len(picked)))
			}
		})
	}()
}

// sealPicked encrypts one picked file into the vault. Images are read
// once into memory to make the grid preview; everything else streams.
func (s *Shell) sealPicked(parent string, f giode.PickedFile) error {
	defer f.Close()
	name := f.Name
	if name == "" {
		name = "Untitled"
	}
	if vault.KindOf(f.MIME, name) == vault.KindImage && f.Size >= 0 && f.Size <= maxPreviewSource {
		data, err := io.ReadAll(io.LimitReader(f, maxPreviewSource+1))
		if err != nil {
			return err
		}
		// A format Go can't decode (HEIC) is kept without a preview.
		preview, _ := vault.MakePreview(data, vault.PreviewSide)
		_, err = s.vault.AddItem(parent, name, f.MIME, bytes.NewReader(data), preview)
		return err
	}
	_, err := s.vault.AddItem(parent, name, f.MIME, f, nil)
	return err
}

// shareItem sends an item out through the system share sheet, behind
// the device lock when the settings ask for it.
func (s *Shell) shareItem(id string) {
	send := func() {
		s.exportThen(id, func(path string) error {
			it, _ := s.vault.Item(id)
			return share.Share(context.Background(), s.app, share.File{Path: path, MIME: it.MIME, Title: it.Name})
		}, "Couldn't share: ")
	}
	if s.vault.Security().ShareNeedsAuth {
		s.guarded("Confirm it's you to send this out of Reliquary", send)
		return
	}
	send()
}

// openElsewhere hands a temporary decrypted copy to the app the system
// picks for the item's type. The item stays in the vault; the copy is
// erased when Reliquary locks or starts.
func (s *Shell) openElsewhere(id string) {
	s.exportThen(id, func(path string) error {
		return open.With(context.Background(), s.app, path)
	}, "Couldn't open it: ")
}

// exportThen decrypts an item into the temporary area and runs use on
// it off the UI goroutine.
func (s *Shell) exportThen(id string, use func(path string) error, errPrefix string) {
	s.background(func() error {
		path, err := s.vault.Export(id, s.dirs.Open)
		if err != nil {
			return err
		}
		if err := use(path); err != nil {
			os.RemoveAll(filepath.Dir(path))
			return err
		}
		return nil
	}, func(err error) { s.fail(errPrefix, err) })
}

// deleteItem asks, then removes an item.
func (s *Shell) deleteItem(id string) {
	it, ok := s.vault.Item(id)
	if !ok {
		return
	}
	s.confirm.Ask("Delete “"+it.Name+"”?", "It will be erased from the vault. This can't be undone.", "Delete", func() {
		if err := s.vault.DeleteItem(id); err != nil {
			s.fail("Couldn't delete: ", err)
			return
		}
		s.afterDelete()
	})
}

// deleteContainer asks, then removes a group or folder with everything
// in it.
func (s *Shell) deleteContainer(id string) {
	c, ok := s.vault.Container(id)
	if !ok {
		return
	}
	what := "folder"
	if c.IsGroup {
		what = "group"
	}
	s.confirm.Ask("Delete “"+vault.DisplayName(c)+"”?", "The "+what+" and everything in it will be erased. This can't be undone.", "Delete", func() {
		if err := s.vault.DeleteContainer(id); err != nil {
			s.fail("Couldn't delete: ", err)
			return
		}
		s.afterDelete()
	})
}
