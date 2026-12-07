package ui

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// tileRow is one row of a TileList: a heading, a row of tiles, a
// message.
type tileRow struct {
	key  any
	view func() giode.Element
}

// rowVersion is what a row's drawing depends on beyond its content:
// rows are rebuilt with the list, or when a preview finished loading.
type rowVersion struct {
	built  uint64
	images uint64
}

// TileList is a screen's scrolling content. Only the rows near the
// viewport are built and laid out, and they replay their drawing until
// the vault, the search, the order, the width or a preview changes, so
// a vault of thousands of items scrolls as lightly as one of ten.
type TileList struct {
	s *Shell
	// build makes the rows for a content width, in dp.
	build func(width int) []tileRow
	// deps is what build reads; the rows are rebuilt when it changes.
	deps  func() listDeps
	pad   int
	rows  []tileRow
	from  listDeps
	width int
	built uint64
	list  *giode.LazyListElement
}

func newTileList(s *Shell, pad int, deps func() listDeps, build func(width int) []tileRow) *TileList {
	t := &TileList{s: s, pad: pad, deps: deps, build: build, width: -1}
	t.list = giode.LazyList(
		func() int { return len(t.rows) },
		func(i int) any { return t.rows[i].key },
		func(i int) giode.Element { return t.frame(t.rows[i].view()) },
		giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, ThumbColor: "theme.border"}},
	).Version(func(i int) any { return rowVersion{t.built, t.s.images.version()} })
	return t
}

// frame centers a row's content and keeps it to the page's width.
func (t *TileList) frame(el giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Align: giode.AlignCenter},
		giode.Box(giode.Styles{Width: -1, MaxWidth: maxContent, Padding: giode.Inset{Left: t.pad, Right: t.pad}}, el))
}

// View lays the list out, rebuilding its rows first when they're out of
// date.
func (t *TileList) View() giode.Element {
	return giode.Raw(func(gtx giode.Context) giode.Dimensions {
		width := min(int(gtx.Metric.PxToDp(gtx.Constraints.Max.X)), maxContent) - 2*t.pad
		if d := t.deps(); t.rows == nil || d != t.from || width != t.width {
			// A new search or order starts from the top; new or deleted
			// things keep the place.
			top := t.rows != nil && (d.query != t.from.query || d.order != t.from.order)
			t.rows, t.from, t.width = t.build(width), d, width
			t.built++
			if top && len(t.rows) > 0 {
				t.list.ScrollToKey(t.rows[0].key, giode.LazyAlignStart)
			}
		}
		return t.list.Layout(gtx)
	})
}

// gridRows splits n tiles into rows of as many columns of at least
// minTile dp as fit in width.
func gridRows(prefix string, n, width, minTile, gap int, keyOf func(i int) any, tile func(i int) giode.Element) []tileRow {
	cols := max(1, (width+gap)/(minTile+gap))
	columns := properties.GridTracks(fmt.Sprintf("repeat(%d, 1fr)", cols))
	var rows []tileRow
	for start := 0; start < n; start += cols {
		end := min(start+cols, n)
		first, last := start, end
		rows = append(rows, tileRow{key: [2]any{prefix, keyOf(first)}, view: func() giode.Element {
			tiles := make([]giode.Element, 0, last-first)
			for i := first; i < last; i++ {
				tiles = append(tiles, tile(i))
			}
			return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Bottom: gap}},
				giode.Grid(giode.Styles{Width: -1, GridColumns: columns, Gap: properties.Gap(gap)}, tiles...))
		}})
	}
	return rows
}

// elementRow is a row holding one element: a heading, a message, space.
func elementRow(key string, view func() giode.Element) tileRow {
	return tileRow{key: key, view: view}
}

// bottomSpace keeps the last row clear of the floating button.
func bottomSpace() tileRow {
	return elementRow("bottom-space", func() giode.Element { return giode.Box(giode.Styles{Height: 110}) })
}
