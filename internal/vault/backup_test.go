package vault

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"sort"
	"testing"
)

func seeded(t *testing.T) *Vault {
	t.Helper()
	v, _, _ := testVault(t)
	g, _ := v.CreateGroup("Travel", pngBytes(t, 50, 50), 1)
	f, _ := v.CreateFolder(g.ID, "Tickets", nil)
	img := pngBytes(t, 300, 200)
	prev, _ := MakePreview(img, PreviewSide)
	v.AddItem(g.ID, "photo.png", "image/png", bytes.NewReader(img), prev)
	v.AddItem(f.ID, "a.txt", "text/plain", bytes.NewReader([]byte("first")), nil)
	v.AddItem(f.ID, "a.txt", "text/plain", bytes.NewReader([]byte("second")), nil)
	big := make([]byte, 3*chunkSize+5)
	for i := range big {
		big[i] = byte(i * 7)
	}
	v.AddItem(f.ID, "big.bin", "", bytes.NewReader(big), nil)
	return v
}

func TestBackupRoundTrip(t *testing.T) {
	src := seeded(t)
	var buf bytes.Buffer
	if err := src.WriteBackup(&buf, "short", nil); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak password: %v", err)
	}
	if err := src.WriteBackup(&buf, "correct horse battery", nil); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(buf.Bytes(), []byte("Travel")) || bytes.Contains(buf.Bytes(), []byte("second")) {
		t.Fatal("backup holds plaintext")
	}

	// Another device: a different vault key.
	dst, _, _ := testVault(t)
	if _, err := dst.RestoreBackup(bytes.NewReader(buf.Bytes()), "wrong password!!", nil); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	res, err := dst.RestoreBackup(bytes.NewReader(buf.Bytes()), "correct horse battery", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res != (RestoreResult{Groups: 1, Folders: 1, Items: 4}) {
		t.Fatalf("result %+v", res)
	}
	got := contents(t, dst)
	want := contents(t, src)
	if len(got) != len(want) {
		t.Fatalf("restored %d items, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("item %d differs", i)
		}
	}
	g := dst.Groups()[0]
	if g.Cover == "" || dst.Items(g.ID)[0].Preview == "" {
		t.Fatal("cover or preview lost")
	}

	// Restoring again adds a second copy rather than clashing.
	if _, err := dst.RestoreBackup(bytes.NewReader(buf.Bytes()), "correct horse battery", nil); err != nil {
		t.Fatal(err)
	}
	if len(dst.Groups()) != 2 {
		t.Fatal("second restore should add alongside")
	}
}

func TestBackupDamage(t *testing.T) {
	src := seeded(t)
	var buf bytes.Buffer
	if err := src.WriteBackup(&buf, "correct horse battery", nil); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	for name, bad := range map[string][]byte{
		"flipped":   flip(b, len(b)/2),
		"truncated": b[:len(b)-100],
	} {
		dst, _, _ := testVault(t)
		if _, err := dst.RestoreBackup(bytes.NewReader(bad), "correct horse battery", nil); err == nil {
			t.Fatalf("%s: restored a damaged backup", name)
		}
		if len(dst.Groups()) != 0 || len(dst.AllItems()) != 0 {
			t.Fatalf("%s: partial restore left things behind", name)
		}
	}
	dst, _, _ := testVault(t)
	if _, err := dst.RestoreBackup(bytes.NewReader([]byte("PK\x03\x04 not a backup")), "x", nil); !errors.Is(err, ErrNotBackup) {
		t.Fatalf("not a backup: %v", err)
	}
}

func TestExtractZip(t *testing.T) {
	v := seeded(t)
	var buf bytes.Buffer
	if err := v.ExtractZip("", &buf, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(b)
	}
	if files["Travel/Tickets/a.txt"] == "" || files["Travel/Tickets/a (2).txt"] == "" || files["Travel/photo.png"] == "" {
		t.Fatalf("zip layout: %v", keys(files))
	}
	if len(files["Travel/Tickets/big.bin"]) != 3*chunkSize+5 {
		t.Fatal("big file truncated")
	}

	g := v.Groups()[0]
	var one bytes.Buffer
	if err := v.ExtractItem(v.Items(g.ID)[0].ID, &one); err != nil || one.Len() == 0 {
		t.Fatalf("extract item: %v", err)
	}
}

func contents(t *testing.T, v *Vault) []string {
	var out []string
	for _, it := range v.AllItems() {
		data, err := v.ReadBlobBytes(it.Blob, 1<<30)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, it.Path+"/"+it.Name+"="+string(data))
	}
	sort.Strings(out)
	return out
}

func flip(b []byte, i int) []byte {
	c := append([]byte{}, b...)
	c[i] ^= 1
	return c
}

func keys(m map[string]string) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	return k
}
