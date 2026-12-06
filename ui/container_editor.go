package ui

import (
	"context"
	"errors"
	"image"
	"io"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// editorMode is what the ContainerEditor is doing.
type editorMode int

const (
	newGroup editorMode = iota
	newFolder
	editContainer
)

// ContainerEditor creates and edits groups and folders: a name, a cover
// image, or both.
type ContainerEditor struct {
	s    *Shell
	open bool
	mode editorMode
	// target is the parent for a new folder, or the container edited.
	target string
	seal   int

	oldCover string
	newCover []byte
	coverImg image.Image
	coverSet bool // newCover replaces the old cover (nil removes it)
	picking  bool

	name   *giode.InputElement
	choose *giode.ButtonElement
	remove *giode.ButtonElement
	save   *giode.ButtonElement
	sheet  *giode.SheetElement
}

func newContainerEditor(s *Shell) *ContainerEditor {
	e := &ContainerEditor{s: s}
	e.name = giode.Input.Text("Name (optional with a cover)", giode.Styles{BorderRadius: 14, Background: "theme.background",
		Padding: giode.SymmetricInset(16, 14), FontSize: 16})
	e.choose = giode.Button("Choose cover", quietButton()).Icon(glyph("image", 18, "theme.text")).OnClick(e.pickCover)
	e.remove = giode.Button("Remove", quietButton().With(giode.Styles{Color: "theme.danger"})).OnClick(func() {
		e.newCover, e.coverImg, e.coverSet = nil, nil, true
	})
	e.save = giode.Button("Save", primaryButton().With(giode.Styles{Width: -1})).OnClick(e.commit)
	e.sheet = giode.Sheet(&e.open, e.content, giode.Styles{Background: "theme.surface"}).
		Footer(func() giode.Element {
			return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: 8, Bottom: 12, Left: ringRoom, Right: ringRoom}}, e.save)
		}).
		Adaptive(true)
	return e
}

// NewGroup starts a new group.
func (e *ContainerEditor) NewGroup() {
	e.reset(newGroup, "", "", "", len(e.s.vault.Groups()))
	e.sheet.Title("New group")
}

// NewFolder starts a new folder in parent.
func (e *ContainerEditor) NewFolder(parent string) {
	c, _ := e.s.vault.Container(parent)
	e.reset(newFolder, parent, "", "", c.Seal)
	e.sheet.Title("New folder")
}

// Edit changes a group's or folder's name and cover.
func (e *ContainerEditor) Edit(id string) {
	c, ok := e.s.vault.Container(id)
	if !ok {
		return
	}
	e.reset(editContainer, id, c.Name, c.Cover, c.Seal)
	if c.IsGroup {
		e.sheet.Title("Edit group")
	} else {
		e.sheet.Title("Edit folder")
	}
}

func (e *ContainerEditor) reset(mode editorMode, target, name, cover string, seal int) {
	e.mode, e.target, e.oldCover, e.seal = mode, target, cover, seal
	e.newCover, e.coverImg, e.coverSet = nil, nil, false
	e.name.SetText(name)
	e.open = true
}

func (e *ContainerEditor) hasCover() bool {
	if e.coverSet {
		return len(e.newCover) > 0
	}
	return e.oldCover != ""
}

func (e *ContainerEditor) pickCover() {
	if e.picking {
		return
	}
	e.picking = true
	var data []byte
	var img image.Image
	e.s.background(func() error {
		f, err := files.PickPhoto(context.Background(), e.s.app, files.PhotoOptions{Source: files.PhotoLibrary, MaxSide: 1600})
		if err != nil {
			return err
		}
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, 64<<20))
		if err != nil {
			return err
		}
		if data, err = vault.MakePreview(raw, vault.PreviewSide); err != nil {
			return errors.New("that image can't be read")
		}
		img, err = vault.DecodeImage(data)
		return err
	}, func(err error) {
		e.picking = false
		if err != nil {
			e.s.fail("Couldn't use that image: ", err)
			return
		}
		e.newCover, e.coverImg, e.coverSet = data, img, true
	})
}

func (e *ContainerEditor) commit() {
	name := e.name.Text()
	var err error
	switch e.mode {
	case newGroup:
		_, err = e.s.vault.CreateGroup(name, e.newCover, e.seal)
	case newFolder:
		_, err = e.s.vault.CreateFolder(e.target, name, e.newCover)
	case editContainer:
		err = e.s.vault.UpdateContainer(e.target, name, vault.CoverChange{Keep: !e.coverSet, Data: e.newCover})
	}
	if err != nil {
		e.s.fail("", err)
		return
	}
	e.open = false
}

func (e *ContainerEditor) content() giode.Element {
	valid := e.hasCover() || len([]rune(trimmed(e.name.Text()))) > 0
	e.save.Disabled(!valid)
	e.choose.Loading(e.picking)

	var art giode.Element
	switch {
	case e.coverSet && e.coverImg != nil:
		art = giode.Image(e.coverImg, giode.Styles{Width: -1, Height: -1, Fit: giode.FitCover})
	case e.coverSet:
		art = coverArt(e.s, "", e.seal, e.icon(), 44)
	default:
		art = coverArt(e.s, e.oldCover, e.seal, e.icon(), 44)
	}
	buttons := []giode.Element{e.choose}
	if e.hasCover() {
		e.choose.Label("Change cover")
		buttons = append(buttons, e.remove)
	} else {
		e.choose.Label("Choose cover")
	}
	hint := "A name, a cover image, or both."
	if !valid {
		hint = "Give it a name, a cover image, or both."
	}
	return giode.Stack(giode.Styles{Gap: 14, Width: -1, Padding: giode.Inset{Top: 4, Bottom: 8, Left: ringRoom, Right: ringRoom}},
		giode.Box(giode.Styles{Width: -1, Height: 170, BorderRadius: cardRadius, Overflow: giode.OverflowHidden}, art),
		giode.Row(giode.Styles{Gap: 10}, buttons...),
		e.name,
		giode.Text(hint, styleCaption),
	)
}

// icon is the mark shown for a container without a cover.
func (e *ContainerEditor) icon() string {
	if c, ok := e.s.vault.Container(e.target); e.mode == newGroup || (e.mode == editContainer && ok && c.IsGroup) {
		return "layers"
	}
	return "folder"
}

// View lays out the sheet; it takes no space.
func (e *ContainerEditor) View() giode.Element { return e.sheet }
