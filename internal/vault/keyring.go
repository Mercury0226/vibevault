package vault

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "vibekey"
	keyringUser    = "master-key"
)

// StoreMasterKey stores the master key in the OS keyring.
func StoreMasterKey(masterKey string) error {
	if err := keyring.Set(keyringService, keyringUser, masterKey); err != nil {
		return fmt.Errorf("store master key in OS keyring: %w", err)
	}
	return nil
}

// GetMasterKey retrieves the master key from the OS keyring.
func GetMasterKey() (string, error) {
	mk, err := keyring.Get(keyringService, keyringUser)
	if err != nil {
		return "", fmt.Errorf("get master key from OS keyring: %w\n\nHave you run 'vibekey init'?", err)
	}
	return mk, nil
}

// DeleteMasterKey removes the master key from the OS keyring. Irreversible.
func DeleteMasterKey() error {
	if err := keyring.Delete(keyringService, keyringUser); err != nil {
		return fmt.Errorf("delete master key from OS keyring: %w", err)
	}
	return nil
}
