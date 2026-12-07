package ui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/system/share"
	"github.com/xmhrnx/reliquary/internal/vault"
	"github.com/xmhrnx/reliquary/ui/platform"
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
		s.toasts.Show(giode.ToastInfo, "Still adding the last batch")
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
		s.app.Post(func() { s.progress = jobProgress{active: true, label: "Encrypting", total: len(picked)} })
		var failed []string
		for i, f := range picked {
			if err := s.sealPicked(parent, f); err != nil {
				failed = append(failed, fmt.Sprintf("%s (%v)", f.Name, err))
			}
			done := i + 1
			s.app.Post(func() { s.progress.done = done })
		}
		s.app.Post(func() {
			s.progress = jobProgress{}
			switch {
			case len(failed) > 0:
				s.toasts.Show(giode.ToastError, "Couldn't keep "+strings.Join(failed, ", "))
			case len(picked) == 1:
				s.toasts.Show(giode.ToastSuccess, "Added to the vault")
			default:
				s.toasts.Show(giode.ToastSuccess, fmt.Sprintf("%d items added to the vault", len(picked)))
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

// leaving runs fn after the device lock passes when the settings ask
// for it before anything leaves Reliquary: sharing, saving to the
// device, exports and backups.
func (s *Shell) leaving(reason string, fn func()) {
	if s.vault.Security().ShareNeedsAuth {
		s.guarded(reason, fn)
		return
	}
	fn()
}

// saveOut asks where to save a file with the system's save dialog and
// writes it there, showing progress. A failed write removes nothing
// from the vault.
func (s *Shell) saveOut(name, label, done string, write func(io.Writer, vault.Progress) error) {
	if s.progress.active {
		s.toasts.Show(giode.ToastInfo, "Wait for the current job to finish")
		return
	}
	s.systemSheets.Add(1)
	go func() {
		w, err := files.Save(context.Background(), s.app, platform.SaveName(name))
		s.app.Post(func() { s.systemSheets.Add(-1) })
		if err != nil {
			s.app.Post(func() { s.fail("Couldn't save: ", err) })
			return
		}
		s.app.Post(func() { s.progress = jobProgress{active: true, label: label} })
		err = write(w, func(d, t int) { s.app.Post(func() { s.progress.done, s.progress.total = d, t }) })
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		s.app.Post(func() {
			s.progress = jobProgress{}
			if err != nil {
				s.fail("Couldn't save: ", err)
				return
			}
			s.toasts.Show(giode.ToastSuccess, done)
		})
	}()
}

// extractItem saves an item's original file to the device.
func (s *Shell) extractItem(id string) {
	it, ok := s.vault.Item(id)
	if !ok {
		return
	}
	s.leaving("Confirm it's you to save this outside Reliquary", func() {
		s.saveOut(vault.SafeFileName(it.Name), "Saving", "Saved to your device", func(w io.Writer, _ vault.Progress) error {
			return s.vault.ExtractItem(id, w)
		})
	})
}

// extractContainer saves a group or folder, with everything in it, as a
// zip archive. The archive isn't encrypted.
func (s *Shell) extractContainer(id string) {
	c, ok := s.vault.Container(id)
	if !ok {
		return
	}
	s.leaving("Confirm it's you to save this outside Reliquary", func() {
		s.saveOut(vault.SafeFileName(vault.DisplayName(c))+".zip", "Exporting", "Saved to your device", func(w io.Writer, p vault.Progress) error {
			return s.vault.ExtractZip(id, w, p)
		})
	})
}

// exportEverything saves the whole vault as a plain zip archive, after
// warning that it won't be encrypted.
func (s *Shell) exportEverything() {
	s.confirm.Ask("Export everything unencrypted?",
		"Every file in the vault goes into one zip anyone can open. For moving to another device or a backup, use a protected backup instead.",
		"Export", func() {
			s.leaving("Confirm it's you to export the whole vault", func() {
				name := "Reliquary export " + time.Now().Format("2006-01-02") + ".zip"
				s.saveOut(name, "Exporting", "Everything saved to your device", func(w io.Writer, p vault.Progress) error {
					return s.vault.ExtractZip("", w, p)
				})
			})
		})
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
	s.leaving("Confirm it's you to send this out of Reliquary", send)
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
