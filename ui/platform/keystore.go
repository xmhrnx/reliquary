// Package platform holds what the app needs from the device: the
// master key's storage, the biometric gate and the folders it works in.
package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2/system/securestore"
	"github.com/xmhrnx/reliquary/internal/vault"
)

const (
	keyName      = "master-key"
	fallbackFile = "fallback.key"
)

// KeyStorage says where the master key lives.
type KeyStorage int

const (
	// KeyInKeystore is the device's credential store (the Android
	// Keystore, the iOS Keychain).
	KeyInKeystore KeyStorage = iota
	// KeyInAppFolder is a file in the app's private folder, used only
	// where the device has no credential store the app can reach.
	KeyInAppFolder
)

// LoadKey returns the vault's master key, creating it on first run. The
// key goes in the device's credential store; only where there is none
// does it fall back to a file in the app's private folder.
func LoadKey(dataDir, vaultDir string) ([]byte, KeyStorage, error) {
	securestore.Service = "app.reliquary.vault"
	fallback := filepath.Join(dataDir, fallbackFile)

	key, err := securestore.Get(keyName)
	switch {
	case err == nil && len(key) == vault.KeySize:
		return key, KeyInKeystore, nil
	case err == nil:
		return nil, 0, errors.New("the stored key is damaged")
	}
	if data, ferr := os.ReadFile(fallback); ferr == nil && len(data) == vault.KeySize {
		return data, KeyInAppFolder, nil
	}
	if vault.Exists(vaultDir) {
		// Never make a new key over an existing vault: it couldn't be
		// opened again.
		return nil, 0, fmt.Errorf("the vault's key can't be read: %w", err)
	}
	key, err = vault.NewKey()
	if err != nil {
		return nil, 0, err
	}
	if serr := securestore.Set(keyName, key); serr == nil {
		return key, KeyInKeystore, nil
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, 0, err
	}
	if err := os.WriteFile(fallback, key, 0o600); err != nil {
		return nil, 0, err
	}
	return key, KeyInAppFolder, nil
}
