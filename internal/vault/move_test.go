package vault

import (
	"bytes"
	"errors"
	"testing"
)

func TestMove(t *testing.T) {
	v, dir, key := testVault(t)
	g1, _ := v.CreateGroup("One", nil, 0)
	g2, _ := v.CreateGroup("Two", nil, 1)
	a, _ := v.CreateFolder(g1.ID, "A", nil)
	b, _ := v.CreateFolder(a.ID, "B", nil)
	it, _ := v.AddItem(g1.ID, "x.txt", "text/plain", bytes.NewReader([]byte("x")), nil)

	if err := v.MoveItem(it.ID, g1.ID); !errors.Is(err, ErrBadMove) {
		t.Fatalf("move to same place: %v", err)
	}
	if err := v.MoveItem(it.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := v.MoveFolder(a.ID, b.ID); !errors.Is(err, ErrBadMove) {
		t.Fatalf("folder into its own child: %v", err)
	}
	if err := v.MoveFolder(a.ID, a.ID); !errors.Is(err, ErrBadMove) {
		t.Fatalf("folder into itself: %v", err)
	}
	if v.CanMoveFolderTo(a.ID, b.ID) || !v.CanMoveFolderTo(a.ID, g2.ID) {
		t.Fatal("CanMoveFolderTo disagrees with MoveFolder")
	}
	if err := v.MoveFolder(a.ID, g2.ID); err != nil {
		t.Fatal(err)
	}

	v2, _ := Open(dir, key)
	got, _ := v2.Item(it.ID)
	if path := v2.Path(got.Parent); len(path) != 3 || path[0].ID != g2.ID {
		t.Fatalf("item path after moves: %+v", path)
	}
	if c, _ := v2.Container(b.ID); c.Seal != 1 {
		t.Fatalf("moved folder keeps its old group's color: %d", c.Seal)
	}
	d := v2.Destinations()
	if len(d) != 4 || d[0].ID != g1.ID || d[1].ID != g2.ID || d[2].ID != a.ID || d[2].Depth != 1 || d[3].Depth != 2 {
		t.Fatalf("destinations: %+v", d)
	}
}
