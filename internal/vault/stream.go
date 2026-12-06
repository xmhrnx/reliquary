package vault

import (
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
)

const (
	saltSize  = 16
	chunkSize = 64 << 10
	blobMagic = "RLQB1"
	// blobPurpose separates blob subkeys from the index's.
	blobPurpose = "reliquary/blob/v1"
)

// chunkNonce is the nonce of chunk n: an 8-byte counter, three zero
// bytes and a flag set on the last chunk.
func chunkNonce(n uint64, last bool) []byte {
	nonce := make([]byte, 12)
	binary.BigEndian.PutUint64(nonce, n)
	if last {
		nonce[11] = 1
	}
	return nonce
}

// encryptStream reads r to its end and writes it to w sealed in chunks.
// It returns the number of plaintext bytes read.
func encryptStream(master []byte, w io.Writer, r io.Reader) (int64, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return 0, err
	}
	aead, err := subkeyAEAD(master, salt, blobPurpose)
	if err != nil {
		return 0, err
	}
	if _, err := w.Write(append([]byte(blobMagic), salt...)); err != nil {
		return 0, err
	}
	// Read one chunk ahead so the last chunk is known when it's sealed.
	cur := make([]byte, chunkSize)
	next := make([]byte, chunkSize)
	n, err := io.ReadFull(r, cur)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return 0, err
	}
	var total int64
	out := make([]byte, 0, chunkSize+aead.Overhead())
	for i := uint64(0); ; i++ {
		m, rerr := io.ReadFull(r, next)
		if rerr != nil && !errors.Is(rerr, io.ErrUnexpectedEOF) && !errors.Is(rerr, io.EOF) {
			return total, rerr
		}
		last := m == 0
		out = aead.Seal(out[:0], chunkNonce(i, last), cur[:n], nil)
		if _, err := w.Write(out); err != nil {
			return total, err
		}
		total += int64(n)
		if last {
			return total, nil
		}
		cur, next = next, cur
		n = m
	}
}

// decryptStream reads a sealed blob from r and writes the plaintext to
// w. Nothing unauthenticated is written: each chunk is checked before
// it's passed on, and a blob cut short fails with ErrCorrupt.
func decryptStream(master []byte, w io.Writer, r io.Reader) error {
	head := make([]byte, len(blobMagic)+saltSize)
	if _, err := io.ReadFull(r, head); err != nil || string(head[:len(blobMagic)]) != blobMagic {
		return ErrCorrupt
	}
	aead, err := subkeyAEAD(master, head[len(blobMagic):], blobPurpose)
	if err != nil {
		return err
	}
	return decryptChunks(aead, w, r)
}

func decryptChunks(aead cipher.AEAD, w io.Writer, r io.Reader) error {
	sealedSize := chunkSize + aead.Overhead()
	cur := make([]byte, sealedSize)
	next := make([]byte, sealedSize)
	n, err := io.ReadFull(r, cur)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return ErrCorrupt
	}
	plain := make([]byte, 0, chunkSize)
	for i := uint64(0); ; i++ {
		m, rerr := io.ReadFull(r, next)
		if rerr != nil && !errors.Is(rerr, io.ErrUnexpectedEOF) && !errors.Is(rerr, io.EOF) {
			return rerr
		}
		last := m == 0
		plain, err = aead.Open(plain[:0], chunkNonce(i, last), cur[:n], nil)
		if err != nil {
			return ErrCorrupt
		}
		if _, err := w.Write(plain); err != nil {
			return err
		}
		if last {
			return nil
		}
		cur, next = next, cur
		n = m
	}
}
