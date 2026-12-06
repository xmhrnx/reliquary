package vault

import (
	"bytes"
	"testing"
	"time"
)

func TestSortItems(t *testing.T) {
	now := time.Now()
	items := []Item{
		{Name: "b.txt", Size: 5, Created: now.Add(-2 * time.Hour)},
		{Name: "A.jpg", Size: 50, Created: now},
		{Name: "c.pdf", Size: 1, Created: now.Add(-time.Hour)},
		{Name: "d.bin", Size: 2, Created: now.Add(-3 * time.Hour)},
	}
	names := func() string {
		s := ""
		for _, it := range items {
			s += it.Name + " "
		}
		return s
	}
	for _, tc := range []struct {
		o    Order
		want string
	}{
		{OrderNameAsc, "A.jpg b.txt c.pdf d.bin "},
		{OrderNameDesc, "d.bin c.pdf b.txt A.jpg "},
		{OrderNewest, "A.jpg c.pdf b.txt d.bin "},
		{OrderOldest, "d.bin b.txt c.pdf A.jpg "},
		{OrderLargest, "A.jpg b.txt d.bin c.pdf "},
		{OrderKind, "A.jpg b.txt c.pdf d.bin "},
	} {
		SortItems(items, tc.o)
		if got := names(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.o, got, tc.want)
		}
	}
	if ParseOrder("bogus") != OrderNewest || ParseOrder("kind") != OrderKind {
		t.Fatal("ParseOrder")
	}
}

func TestSearch(t *testing.T) {
	v, _, _ := testVault(t)
	g1, _ := v.CreateGroup("One", nil, 0)
	g2, _ := v.CreateGroup("Two", nil, 1)
	a, _ := v.CreateFolder(g1.ID, "Trip photos", nil)
	b, _ := v.CreateFolder(a.ID, "Beach", nil)
	v.AddItem(b.ID, "beach trip.jpg", "image/jpeg", bytes.NewReader([]byte("x")), nil)
	v.AddItem(g2.ID, "Trip plan.txt", "text/plain", bytes.NewReader([]byte("x")), nil)

	all := v.Search("", "trip")
	if len(all.Folders) != 1 || len(all.Items) != 2 {
		t.Fatalf("everywhere: %+v", all)
	}
	in := v.Search(g1.ID, "TRIP")
	if len(in.Folders) != 1 || len(in.Items) != 1 || in.Items[0].Name != "beach trip.jpg" {
		t.Fatalf("under group: %+v", in)
	}
	if r := v.Search(a.ID, "beach trip"); len(r.Folders) != 0 || len(r.Items) != 1 {
		t.Fatalf("two words under folder: %+v", r)
	}
	if r := v.Search("", "  "); len(r.Folders)+len(r.Items) != 0 {
		t.Fatalf("empty query: %+v", r)
	}
}
