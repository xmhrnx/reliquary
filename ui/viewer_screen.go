package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// itemView is what a viewer shows for one kind of item.
type itemView interface {
	View() giode.Element
	Close()
}

// ViewerScreen shows an item inside the app: photos zoom, videos and
// audio play, text reads. Other files get a card that opens them in
// another app without taking them out of the vault.
type ViewerScreen struct {
	s     *Shell
	item  vault.Item
	body  itemView
	back  *giode.IconButtonElement
	share *giode.IconButtonElement
	edit  *giode.IconButtonElement
	more  *giode.IconButtonElement
}

func newViewerScreen(s *Shell, id string) *ViewerScreen {
	it, _ := s.vault.Item(id)
	v := &ViewerScreen{s: s, item: it}
	v.back = newRoundButton("back", "Back", s.pop)
	v.share = newRoundButton("share", "Share", func() { s.shareItem(id) })
	v.edit = newRoundButton("edit", "Edit note", func() { s.notes.Edit(id) })
	v.more = newRoundButton("more", "More", func() { s.itemActions.Open(id) })
	switch it.Kind() {
	case vault.KindImage:
		v.body = newImageView(s, it)
	case vault.KindVideo, vault.KindAudio:
		v.body = newMediaView(s, it)
	case vault.KindText:
		v.body = newTextView(s, it)
	default:
		v.body = newFileView(s, it, "")
	}
	return v
}

// Stale reports whether the item was deleted.
func (v *ViewerScreen) Stale() bool {
	_, ok := v.s.vault.Item(v.item.ID)
	return !ok
}

// View is the viewer.
func (v *ViewerScreen) View() giode.Element {
	if it, ok := v.s.vault.Item(v.item.ID); ok {
		v.item = it
	}
	actions := []giode.Element{}
	if v.item.Kind() == vault.KindText && v.item.Size <= maxNoteBytes {
		actions = append(actions, v.edit)
	}
	if v.s.vault.Security().ShareInViewer {
		actions = append(actions, v.share)
	}
	actions = append(actions, v.more)
	eyebrow := kindLabel(v.item.Kind()) + " · " + humanSize(v.item.Size)
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: "theme.sunken"},
		giode.Box(giode.Styles{Width: -1, Background: "theme.background"}, topBar(v.back, eyebrow, v.item.Name, actions...)),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, v.body.View()),
	)
}

// Close stops playback and erases the decrypted copy.
func (v *ViewerScreen) Close() { v.body.Close() }
