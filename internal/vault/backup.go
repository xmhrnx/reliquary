package vault

import (
	"archive/tar"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// A protected backup is a header followed by a tar archive sealed with
// the same chunked AES-256-GCM as the vault's blobs, under a key derived
// from a password with Argon2id. The tar holds manifest.json (the
// groups, folders and items) and then each blob's plaintext. It opens
// on any device with the password, whatever key that device's vault
// uses.
const (
	backupMagic   = "RLQX1\n"
	backupVersion = 1
	manifestName  = "manifest.json"
	// MinPasswordLength is the shortest password a backup accepts.
	MinPasswordLength = 10
)

// Argon2id parameters: about a second on a recent phone.
const (
	kdfTime    = 3
	kdfMemory  = 64 * 1024 // KiB
	kdfThreads = 4
)

var (
	// ErrWrongPassword is returned when a backup doesn't open with the
	// password given, or was damaged.
	ErrWrongPassword = errors.New("wrong password, or the backup is damaged")
	// ErrNotBackup is returned for a file that isn't a Reliquary backup.
	ErrNotBackup = errors.New("this isn't a Reliquary backup")
	// ErrWeakPassword is returned for a password under
	// MinPasswordLength characters.
	ErrWeakPassword = fmt.Errorf("use a password of at least %d characters", MinPasswordLength)
)

type backupHeader struct {
	Time, Memory uint32
	Threads      uint8
	Salt         [saltSize]byte
}

// WriteBackup writes everything in the vault to w as a protected backup.
func (v *Vault) WriteBackup(w io.Writer, password string, progress Progress) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return ErrWeakPassword
	}
	h := backupHeader{Time: kdfTime, Memory: kdfMemory, Threads: kdfThreads}
	if _, err := randRead(h.Salt[:]); err != nil {
		return err
	}
	if _, err := io.WriteString(w, backupMagic); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, struct {
		Version byte
		H       backupHeader
	}{backupVersion, h}); err != nil {
		return err
	}
	key := argon2.IDKey([]byte(password), h.Salt[:], h.Time, h.Memory, h.Threads, KeySize)

	v.mu.RLock()
	snap := index{Version: indexVersion}
	for _, g := range v.idx.Groups {
		c := *g
		snap.Groups = append(snap.Groups, &c)
	}
	for _, f := range v.idx.Folders {
		c := *f
		snap.Folders = append(snap.Folders, &c)
	}
	for _, it := range v.idx.Items {
		c := *it
		snap.Items = append(snap.Items, &c)
	}
	v.mu.RUnlock()

	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(v.writeBackupTar(pw, snap, progress)) }()
	_, err := encryptStream(key, w, pr)
	pr.CloseWithError(err)
	return err
}

func (v *Vault) writeBackupTar(w io.Writer, snap index, progress Progress) error {
	tw := tar.NewWriter(w)
	manifest, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := tw.WriteHeader(&tar.Header{Name: manifestName, Mode: 0o600, Size: int64(len(manifest)), ModTime: now}); err != nil {
		return err
	}
	if _, err := tw.Write(manifest); err != nil {
		return err
	}
	var blobs []string
	for _, g := range snap.Groups {
		blobs = append(blobs, g.Cover)
	}
	for _, f := range snap.Folders {
		blobs = append(blobs, f.Cover)
	}
	for _, it := range snap.Items {
		blobs = append(blobs, it.Blob, it.Preview)
	}
	var live []string
	for _, b := range blobs {
		if b != "" {
			live = append(live, b)
		}
	}
	for i, b := range live {
		// The plaintext size is needed up front for the tar header, so
		// count it with one pass and stream it with a second.
		var n countWriter
		if err := v.ReadBlob(b, &n); err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: "blob/" + b, Mode: 0o600, Size: int64(n), ModTime: now}); err != nil {
			return err
		}
		if err := v.ReadBlob(b, tw); err != nil {
			return err
		}
		if progress != nil {
			progress(i+1, len(live))
		}
	}
	return tw.Close()
}

// RestoreResult is what a restore added.
type RestoreResult struct {
	Groups, Folders, Items int
}

// RestoreBackup adds everything in a protected backup to the vault,
// alongside what's already there. Nothing is added unless the whole
// backup opens and checks out.
func (v *Vault) RestoreBackup(r io.Reader, password string, progress Progress) (RestoreResult, error) {
	magic := make([]byte, len(backupMagic))
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != backupMagic {
		return RestoreResult{}, ErrNotBackup
	}
	var head struct {
		Version byte
		H       backupHeader
	}
	if err := binary.Read(r, binary.BigEndian, &head); err != nil || head.Version != backupVersion {
		return RestoreResult{}, ErrNotBackup
	}
	h := head.H
	if h.Memory > 1<<20 || h.Time > 64 || h.Threads == 0 {
		return RestoreResult{}, ErrNotBackup
	}
	key := argon2.IDKey([]byte(password), h.Salt[:], h.Time, h.Memory, h.Threads, KeySize)

	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(decryptStream(key, pw, r)) }()
	res, err := v.restoreTar(pr, progress)
	pr.CloseWithError(err)
	if errors.Is(err, ErrCorrupt) {
		err = ErrWrongPassword
	}
	return res, err
}

func (v *Vault) restoreTar(r io.Reader, progress Progress) (RestoreResult, error) {
	tr := tar.NewReader(r)
	hdr, err := tr.Next()
	if err != nil || hdr.Name != manifestName || hdr.Size > 64<<20 {
		return RestoreResult{}, firstErr(err, ErrWrongPassword)
	}
	var snap index
	if err := json.NewDecoder(io.LimitReader(tr, hdr.Size)).Decode(&snap); err != nil {
		return RestoreResult{}, ErrWrongPassword
	}
	written := map[string]string{} // old blob ID → new
	cleanup := func() {
		for _, b := range written {
			v.removeBlobs(b)
		}
	}
	total := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			cleanup()
			return RestoreResult{}, err
		}
		old, ok := strings.CutPrefix(hdr.Name, "blob/")
		if !ok || written[old] != "" {
			continue
		}
		nb, _, err := v.writeBlob(tr)
		if err != nil {
			cleanup()
			return RestoreResult{}, err
		}
		written[old] = nb
		total++
		if progress != nil {
			progress(total, 0)
		}
	}
	res, err := v.mergeRestored(snap, written)
	if err != nil {
		cleanup()
	}
	return res, err
}

// mergeRestored adds the backup's containers and items with new IDs,
// pointing at the blobs just written.
func (v *Vault) mergeRestored(snap index, blobs map[string]string) (RestoreResult, error) {
	ids := map[string]string{}
	newOf := func(old string) string {
		if n, ok := ids[old]; ok {
			return n
		}
		n := newID()
		ids[old] = n
		return n
	}
	blob := func(old string) (string, error) {
		if old == "" {
			return "", nil
		}
		n, ok := blobs[old]
		if !ok {
			return "", ErrWrongPassword
		}
		return n, nil
	}
	known := map[string]bool{}
	for _, g := range snap.Groups {
		known[g.ID] = true
	}
	for _, f := range snap.Folders {
		known[f.ID] = true
	}
	var groups []*Group
	var folders []*Folder
	var items []*Item
	for _, g := range snap.Groups {
		c, err := blob(g.Cover)
		if err != nil {
			return RestoreResult{}, err
		}
		groups = append(groups, &Group{ID: newOf(g.ID), Name: g.Name, Cover: c, Seal: g.Seal, Created: g.Created})
	}
	for _, f := range snap.Folders {
		c, err := blob(f.Cover)
		if err != nil || !known[f.Parent] {
			return RestoreResult{}, firstErr(err, ErrWrongPassword)
		}
		folders = append(folders, &Folder{ID: newOf(f.ID), Parent: newOf(f.Parent), Name: f.Name, Cover: c, Created: f.Created})
	}
	for _, it := range snap.Items {
		b, err := blob(it.Blob)
		if err != nil || b == "" || !known[it.Parent] {
			return RestoreResult{}, firstErr(err, ErrWrongPassword)
		}
		p, err := blob(it.Preview)
		if err != nil {
			return RestoreResult{}, err
		}
		c := *it
		c.ID, c.Parent, c.Blob, c.Preview = newOf(it.ID), newOf(it.Parent), b, p
		items = append(items, &c)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	old := v.idx
	v.idx.Groups = append(append([]*Group{}, old.Groups...), groups...)
	v.idx.Folders = append(append([]*Folder{}, old.Folders...), folders...)
	v.idx.Items = append(append([]*Item{}, old.Items...), items...)
	if err := v.saveLocked(); err != nil {
		v.idx = old
		return RestoreResult{}, err
	}
	return RestoreResult{Groups: len(groups), Folders: len(folders), Items: len(items)}, nil
}

type countWriter int64

func (c *countWriter) Write(p []byte) (int, error) {
	*c += countWriter(len(p))
	return len(p), nil
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
