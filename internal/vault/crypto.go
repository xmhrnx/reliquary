// Package vault keeps groups, folders and items encrypted on disk.
//
// Every file the vault writes is sealed with AES-256-GCM. Blobs are
// split into 64 KiB chunks so videos of any size stream through a
// fixed amount of memory; each blob has its own subkey derived from the
// master key and a random salt, and the chunk nonces carry a counter
// and a final-chunk flag so chunks can't be reordered, dropped or
// truncated without the read failing.
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
)

// KeySize is the length of the master key in bytes.
const KeySize = 32

// ErrCorrupt is returned when sealed data fails authentication: it was
// changed, truncated, or sealed with another key.
var ErrCorrupt = errors.New("vault: data is damaged or was sealed with another key")

// NewKey returns a random master key.
func NewKey() ([]byte, error) {
	k := make([]byte, KeySize)
	if _, err := rand.Read(k); err != nil {
		return nil, fmt.Errorf("vault: generating key: %w", err)
	}
	return k, nil
}

// subkeyAEAD derives the AEAD for one sealed object from the master key
// and the object's salt.
func subkeyAEAD(master, salt []byte, purpose string) (cipher.AEAD, error) {
	mac := hmac.New(sha256.New, master)
	mac.Write([]byte(purpose))
	mac.Write(salt)
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// sealSmall encrypts a small value (the index) in one piece:
// salt || nonce || ciphertext.
func sealSmall(master, plain []byte, purpose string) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := subkeyAEAD(master, salt, purpose)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append(append(salt, nonce...), aead.Seal(nil, nonce, plain, []byte(purpose))...)
	return out, nil
}

// openSmall reverses sealSmall.
func openSmall(master, sealed []byte, purpose string) ([]byte, error) {
	if len(sealed) < saltSize+12 {
		return nil, ErrCorrupt
	}
	salt := sealed[:saltSize]
	aead, err := subkeyAEAD(master, salt, purpose)
	if err != nil {
		return nil, err
	}
	ns := aead.NonceSize()
	if len(sealed) < saltSize+ns {
		return nil, ErrCorrupt
	}
	nonce := sealed[saltSize : saltSize+ns]
	plain, err := aead.Open(nil, nonce, sealed[saltSize+ns:], []byte(purpose))
	if err != nil {
		return nil, ErrCorrupt
	}
	return plain, nil
}
