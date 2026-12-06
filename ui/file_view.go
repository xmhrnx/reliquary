package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
)

// FileView is the card for an item Reliquary can't show itself (a PDF,
// an archive, a HEIC photo): it opens a temporary copy in the app the
// system picks, so nothing is taken out of the vault.
type FileView struct {
	s    *Shell
	item vault.Item
	note string
	open *giode.ButtonElement
}

func newFileView(s *Shell, it vault.Item, note string) *FileView {
	f := &FileView{s: s, item: it, note: note}
	id := it.ID
	f.open = giode.Button("Open in another app", primaryButton()).Icon(glyph("external", 18, "theme.onprimary")).
		OnClick(func() { s.openElsewhere(id) })
	return f
}

// View is the card.
func (f *FileView) View() giode.Element {
	kind := f.item.Kind()
	kids := []giode.Element{
		giode.Box(giode.Styles{Width: 112, Height: 112, BorderRadius: 20, Background: "theme.primarySoft",
			Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			glyph(kindGlyph(kind), 52, "theme.primary")),
		giode.Text(f.item.Name, styleTitle.With(giode.Styles{TextAlign: giode.TextAlignCenter, MaxLines: 3})),
		giode.Text(kindLabel(kind)+" · "+humanSize(f.item.Size)+" · added "+f.item.Created.Format("2 Jan 2006"), styleCaption),
	}
	if f.note != "" {
		kids = append(kids, giode.Text(f.note, styleBody.With(giode.Styles{Color: "theme.muted", TextAlign: giode.TextAlignCenter, MaxWidth: 320})))
	}
	kids = append(kids,
		giode.Box(giode.Styles{Height: 8}),
		f.open,
		giode.Text("The other app gets a temporary copy. It's erased when Reliquary locks; the original stays sealed here.",
			styleCaption.With(giode.Styles{TextAlign: giode.TextAlignCenter, MaxWidth: 300})),
	)
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Gap: 12, Padding: giode.UniformInset(28)}, kids...)
}

// Close does nothing: the copy is erased with the temporary area.
func (f *FileView) Close() {}
