package vault

import (
	"bytes"
	"crypto/rand"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func testVault(t *testing.T) (*Vault, string, []byte) {
	t.Helper()
	dir := t.TempDir()
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	v, err := Open(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	return v, dir, key
}

func TestStreamRoundTrip(t *testing.T) {
	key, _ := NewKey()
	for _, n := range []int{0, 1, chunkSize - 1, chunkSize, chunkSize + 1, 3*chunkSize + 17} {
		plain := make([]byte, n)
		rand.Read(plain)
		var sealed bytes.Buffer
		got, err := encryptStream(key, &sealed, bytes.NewReader(plain))
		if err != nil || got != int64(n) {
			t.Fatalf("n=%d: encrypt: %v, %d", n, err, got)
		}
		if n > 64 && bytes.Contains(sealed.Bytes(), plain[:64]) {
			t.Fatalf("n=%d: plaintext visible in sealed output", n)
		}
		var out bytes.Buffer
		if err := decryptStream(key, &out, bytes.NewReader(sealed.Bytes())); err != nil {
			t.Fatalf("n=%d: decrypt: %v", n, err)
		}
		if !bytes.Equal(out.Bytes(), plain) {
			t.Fatalf("n=%d: round trip differs", n)
		}
	}
}

func TestStreamRejectsTampering(t *testing.T) {
	key, _ := NewKey()
	plain := make([]byte, 2*chunkSize+100)
	rand.Read(plain)
	var sealed bytes.Buffer
	if _, err := encryptStream(key, &sealed, bytes.NewReader(plain)); err != nil {
		t.Fatal(err)
	}
	s := sealed.Bytes()
	chunk := chunkSize + 16
	head := len(blobMagic) + saltSize
	cases := map[string][]byte{
		"flipped bit":    append([]byte{}, s...),
		"last chunk cut": s[:head+2*chunk],
		"truncated tail": s[:len(s)-1],
		"chunks swapped": append(append(append([]byte{}, s[:head]...), s[head+chunk:head+2*chunk]...), append(s[head:head+chunk], s[head+2*chunk:]...)...),
	}
	cases["flipped bit"][head+10] ^= 1
	for name, c := range cases {
		if err := decryptStream(key, &bytes.Buffer{}, bytes.NewReader(c)); !errors.Is(err, ErrCorrupt) {
			t.Errorf("%s: got %v, want ErrCorrupt", name, err)
		}
	}
	other, _ := NewKey()
	if err := decryptStream(other, &bytes.Buffer{}, bytes.NewReader(s)); !errors.Is(err, ErrCorrupt) {
		t.Errorf("wrong key: got %v", err)
	}
}

func TestGroupsFoldersItems(t *testing.T) {
	v, dir, key := testVault(t)
	if _, err := v.CreateGroup("  ", nil, 0); !errors.Is(err, ErrNameOrCover) {
		t.Fatalf("group without name or cover: %v", err)
	}
	g, err := v.CreateGroup("Travel", nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	cover := pngBytes(t, 40, 20)
	f, err := v.CreateFolder(g.ID, "", cover)
	if err != nil {
		t.Fatalf("cover-only folder: %v", err)
	}
	sub, err := v.CreateFolder(f.ID, "Tickets", nil)
	if err != nil {
		t.Fatal(err)
	}
	it, err := v.AddItem(sub.ID, "boarding.txt", "text/plain", bytes.NewReader([]byte("gate 12")), nil)
	if err != nil {
		t.Fatal(err)
	}
	if path := v.Path(sub.ID); len(path) != 3 || path[0].ID != g.ID || DisplayName(path[1]) != "Untitled" {
		t.Fatalf("path: %+v", path)
	}
	if c, _ := v.Container(sub.ID); c.Seal != 2 {
		t.Fatalf("folder seal = %d, want the group's", c.Seal)
	}

	// Everything survives a reopen, and nothing is stored in the clear.
	v2, err := Open(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := v2.Item(it.ID)
	if !ok || got.Name != "boarding.txt" {
		t.Fatalf("item after reopen: %+v %v", got, ok)
	}
	data, err := v2.ReadBlobBytes(got.Blob, 1<<20)
	if err != nil || string(data) != "gate 12" {
		t.Fatalf("content: %q %v", data, err)
	}
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if info != nil && !info.IsDir() {
			b, _ := os.ReadFile(p)
			if bytes.Contains(b, []byte("gate 12")) || bytes.Contains(b, []byte("Travel")) || bytes.Contains(b, []byte("boarding")) {
				t.Errorf("%s holds plaintext", p)
			}
		}
		return nil
	})
	if _, err := Open(dir, mustKey(t)); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("open with another key: %v", err)
	}

	if err := v2.DeleteContainer(g.ID); err != nil {
		t.Fatal(err)
	}
	if len(v2.Groups()) != 0 || len(v2.Folders(f.ID)) != 0 || len(v2.AllItems()) != 0 {
		t.Fatal("delete left things behind")
	}
	blobs, _ := os.ReadDir(filepath.Join(dir, blobDir))
	if len(blobs) != 0 {
		t.Fatalf("delete left %d blobs", len(blobs))
	}
}

func TestUpdateContainerAndCover(t *testing.T) {
	v, _, _ := testVault(t)
	g, _ := v.CreateGroup("Home", nil, 0)
	if err := v.UpdateContainer(g.ID, "", CoverChange{Keep: true}); !errors.Is(err, ErrNameOrCover) {
		t.Fatalf("clearing the only name: %v", err)
	}
	img := pngBytes(t, 1200, 800)
	prev, err := MakePreview(img, PreviewSide)
	if err != nil {
		t.Fatal(err)
	}
	it, _ := v.AddItem(g.ID, "p.png", "image/png", bytes.NewReader(img), prev)
	if err := v.UseAsCover(g.ID, it.ID); err != nil {
		t.Fatal(err)
	}
	if err := v.UpdateContainer(g.ID, "", CoverChange{Keep: true}); err != nil {
		t.Fatalf("cover-only group: %v", err)
	}
	c, _ := v.Container(g.ID)
	data, err := v.ReadBlobBytes(c.Cover, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	im, err := DecodeImage(data)
	if err != nil || im.Bounds().Dx() != PreviewSide || im.Bounds().Dy() != 426 {
		t.Fatalf("cover: %v %v", im.Bounds(), err)
	}
}

func TestSecuritySealed(t *testing.T) {
	v, dir, key := testVault(t)
	if v.SecuritySaved() || v.Security() != DefaultSecurity() {
		t.Fatal("fresh vault should use defaults")
	}
	s := Security{Lock: false, ShareInViewer: true}
	if err := v.SetSecurity(s); err != nil {
		t.Fatal(err)
	}
	v2, _ := Open(dir, key)
	if v2.Security() != s || !v2.SecuritySaved() {
		t.Fatalf("security after reopen: %+v", v2.Security())
	}
	// A forged file falls back to the defaults.
	os.WriteFile(filepath.Join(dir, securityFile), []byte(`{"lock":false}`), 0o600)
	v3, err := Open(dir, key)
	if err != nil || v3.Security() != DefaultSecurity() {
		t.Fatalf("forged security: %+v %v", v3.Security(), err)
	}
}

func TestExportAndNames(t *testing.T) {
	v, _, _ := testVault(t)
	g, _ := v.CreateGroup("G", nil, 0)
	it, _ := v.AddItem(g.ID, "../evil/a:b.txt", "text/plain", bytes.NewReader([]byte("hi")), nil)
	out := t.TempDir()
	p, err := v.Export(it.ID, out)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(filepath.Dir(p)) != out {
		t.Fatalf("export escaped its folder: %s", p)
	}
	if b, _ := os.ReadFile(p); string(b) != "hi" {
		t.Fatalf("export content %q", b)
	}
}

func TestKindOf(t *testing.T) {
	cases := map[[2]string]Kind{
		{"image/heic", "a.heic"}:               KindImage,
		{"", "clip.mov"}:                       KindVideo,
		{"", "notes.md"}:                       KindText,
		{"application/octet-stream", "x.json"}: KindText,
		{"application/pdf", "a.pdf"}:           KindPDF,
		{"", "song.mp3"}:                       KindAudio,
		{"", "archive.zip"}:                    KindFile,
	}
	for in, want := range cases {
		if got := KindOf(in[0], in[1]); got != want {
			t.Errorf("KindOf(%q, %q) = %v, want %v", in[0], in[1], got, want)
		}
	}
}

func TestOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	out := orient(src, 6) // rotate 90° clockwise
	if out.Bounds().Dx() != 2 || out.Bounds().Dy() != 3 {
		t.Fatalf("bounds %v", out.Bounds())
	}
	if r, _, _, _ := out.At(1, 0).RGBA(); r>>8 != 255 {
		t.Fatal("top-left pixel should move to the top-right")
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = byte(i)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func mustKey(t *testing.T) []byte {
	k, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}
