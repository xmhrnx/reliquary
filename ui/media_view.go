package ui

import (
	"context"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/media"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// MediaView plays a video or audio item with the platform's own
// player. The player needs a file, so the item is decrypted into the
// app's private temporary area for as long as the viewer is open.
type MediaView struct {
	s        *Shell
	item     vault.Item
	path     string
	player   *media.Player
	err      error
	closed   bool
	fallback *FileView
}

func newMediaView(s *Shell, it vault.Item) *MediaView {
	m := &MediaView{s: s, item: it}
	go m.prepare()
	return m
}

func (m *MediaView) prepare() {
	path, err := m.s.vault.Export(m.item.ID, m.s.dirs.Open)
	m.s.app.Post(func() {
		if m.closed {
			if err == nil {
				os.RemoveAll(filepath.Dir(path))
			}
			return
		}
		if err != nil {
			m.fail(err)
			return
		}
		m.path = path
		p, err := media.Open(context.Background(), m.s.app, path, media.Options{
			Autoplay: true,
			OnError:  func(err error) { m.s.app.Post(func() { m.fail(err) }) },
		})
		if err != nil {
			m.fail(err)
			return
		}
		m.player = p
	})
}

// fail swaps the player for the file card, which can still open the
// item in another app.
func (m *MediaView) fail(err error) {
	if m.closed || m.fallback != nil {
		return
	}
	m.err = err
	m.fallback = newFileView(m.s, m.item, "This one can't be played inside Reliquary: "+err.Error())
}

// View is the player, or the file card when it can't play.
func (m *MediaView) View() giode.Element {
	switch {
	case m.fallback != nil:
		return m.fallback.View()
	case m.player == nil:
		return centered(giode.Spinner(giode.Styles{Width: 30, Height: 30, Color: "theme.primary"}))
	case m.item.Kind() == vault.KindAudio:
		return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Gap: 28, Padding: giode.UniformInset(24)},
			giode.Box(giode.Styles{Width: 180, Height: 180, BorderRadius: 44, BackgroundGradient: giode.Linear(150, "#2A6B62", "#163B36"),
				Align: giode.AlignCenter, Justify: giode.JustifyCenter, BoxShadow: softShadow},
				glyph("audio", 72, onSeal)),
			giode.Text(m.item.Name, styleTitle.With(giode.Styles{TextAlign: giode.TextAlignCenter, MaxLines: 2})),
			giode.Box(giode.Styles{Width: -1, MaxWidth: 520}, m.player.Controls()),
		)
	}
	return m.player.View(media.ViewOptions{Label: m.item.Name})
}

// Close stops playback and erases the decrypted copy.
func (m *MediaView) Close() {
	m.closed = true
	if m.player != nil {
		m.player.Close()
	}
	if m.path != "" {
		os.RemoveAll(filepath.Dir(m.path))
	}
}
