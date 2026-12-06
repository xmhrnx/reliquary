package ui

import (
	"unicode/utf8"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// maxTextBytes is the largest text shown inline.
const maxTextBytes = 4 << 20

// TextView reads a text item; Markdown files are rendered.
type TextView struct {
	s        *Shell
	item     vault.Item
	text     string
	loaded   bool
	closed   bool
	scroll   *giode.ScrollElement
	fallback *FileView
}

func newTextView(s *Shell, it vault.Item) *TextView {
	t := &TextView{s: s, item: it}
	t.scroll = giode.Scroll(t.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}})
	go t.load(it)
	return t
}

func (t *TextView) load(it vault.Item) {
	data, err := t.s.vault.ReadBlobBytes(it.Blob, maxTextBytes)
	t.s.app.Post(func() {
		if t.closed {
			return
		}
		switch {
		case err == vault.ErrTooLarge:
			t.fallback = newFileView(t.s, it, "This text is too long to show here.")
		case err != nil:
			t.fallback = newFileView(t.s, it, "Couldn't read it: "+err.Error())
		case !utf8.Valid(data):
			t.fallback = newFileView(t.s, it, "This file isn't plain text.")
		default:
			t.text, t.loaded = string(data), true
		}
	})
}

// reload picks up an edited note.
func (t *TextView) reload() {
	if it, ok := t.s.vault.Item(t.item.ID); ok && it.Blob != t.item.Blob {
		t.item = it
		go t.load(it)
	}
}

// View is the text, scrolling.
func (t *TextView) View() giode.Element {
	t.reload()
	switch {
	case t.fallback != nil:
		return t.fallback.View()
	case !t.loaded:
		return centered(giode.Spinner(giode.Styles{Width: 30, Height: 30, Color: "theme.primary"}))
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.background"}, t.scroll)
}

func (t *TextView) content() giode.Element {
	var body giode.Element
	if vault.IsMarkdown(t.item.Name) {
		body = giode.Markdown(t.text, giode.MarkdownOptions{Styles: styleBody, Selectable: t.item.ID})
	} else {
		body = giode.Text(t.text, styleBody.With(giode.Styles{FontSize: 16, LineHeight: 25})).Selectable(t.item.ID)
	}
	return giode.Box(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Top: 18, Left: 22, Right: 22, Bottom: 60}}, body)
}

// Close drops the text.
func (t *TextView) Close() {
	t.closed = true
	t.text = ""
}
