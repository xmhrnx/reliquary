package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/reliquary/internal/vault"
)

const orderKey = "order"

// SortSheet picks the order groups, folders and items are listed in,
// everywhere in the app.
type SortSheet struct {
	s     *Shell
	open  bool
	order vault.Order
	sheet *giode.SheetElement
}

func newSortSheet(s *Shell) *SortSheet {
	o := &SortSheet{s: s, order: vault.ParseOrder(settings.Value(orderKey, string(vault.OrderNewest)))}
	o.sheet = giode.Sheet(&o.open, o.content, giode.Styles{Background: "theme.surface"}).Title("Sort by").Adaptive(true)
	return o
}

// Open shows the sheet.
func (o *SortSheet) Open() { o.open = true }

// Order is the chosen order.
func (o *SortSheet) Order() vault.Order { return o.order }

// newButton is a top bar button that opens the sheet.
func (o *SortSheet) newButton() *giode.IconButtonElement {
	return newRoundButton("sort", "Sort", o.Open)
}

func (o *SortSheet) pick(order vault.Order) {
	o.order = order
	o.open = false
	if err := settings.Save(orderKey, string(order)); err != nil {
		o.s.toasts.Show(giode.ToastError, "Couldn't save the order: "+err.Error())
	}
}

func (o *SortSheet) content() giode.Element {
	rows := make([]giode.Element, len(vault.Orders))
	for i, order := range vault.Orders {
		label, detail, icon := orderText(order)
		rows[i] = listRow("sort", order, rowSpec{icon: icon, label: label, detail: detail, selected: order == o.order,
			onClick: func() { o.pick(order) }})
	}
	return giode.Stack(giode.Styles{Gap: 2, Width: -1, Padding: giode.Inset{Top: ringRoom, Bottom: 12, Left: ringRoom, Right: ringRoom}}, rows...)
}

// orderText is how an order is shown in the sheet.
func orderText(o vault.Order) (label, detail, icon string) {
	switch o {
	case vault.OrderNameAsc:
		return "Name, A to Z", "", "sort"
	case vault.OrderNameDesc:
		return "Name, Z to A", "", "sort"
	case vault.OrderOldest:
		return "Oldest first", "", "clock"
	case vault.OrderLargest:
		return "Largest first", "Files by size; groups and folders by name", "file"
	case vault.OrderKind:
		return "Type", "Photos, videos, audio, notes, PDFs, then other files", "image"
	}
	return "Newest first", "", "clock"
}

// View lays out the sheet; it takes no space.
func (o *SortSheet) View() giode.Element { return o.sheet }
