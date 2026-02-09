package vault

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const (
	keyringService       = "vibevault"
	keyringServiceLegacy = "vibekey"
	keyringUser          = "master-key"
)

// StoreMasterKey stores the master key in the OS keyring under the new service name.
func StoreMasterKey(masterKey string) error {
	if err := keyring.Set(keyringService, keyringUser, masterKey); err != nil {
		return fmt.Errorf("store master key in OS keyring: %w", err)
	}
	return nil
}

// GetMasterKey retrieves the master key from the OS keyring.
// It first tries the new service name ("vibevault"), then falls back to the
// legacy name ("vibekey"). If the key is found via the legacy name it is
// transparently migrated to the new service.
func GetMasterKey() (string, error) {
	// Try new service first.
	mk, err := keyring.Get(keyringService, keyringUser)
	if err == nil {
		return mk, nil
	}

	// Fallback: try legacy service name.
	mk, legacyErr := keyring.Get(keyringServiceLegacy, keyringUser)
	if legacyErr != nil {
		// Neither found — return the original error (for new service).
		return "", fmt.Errorf("get master key from OS keyring: %w", err)
	}

	// Migrate: write to new service so next call uses it directly.
	_ = keyring.Set(keyringService, keyringUser, mk) // best-effort
	return mk, nil
}

// DeleteMasterKey removes the master key from the OS keyring (both new and legacy).
func DeleteMasterKey() error {
	// Delete from new service.
	if err := keyring.Delete(keyringService, keyringUser); err != nil {
		// If it doesn't exist under the new name, try legacy only.
		if err2 := keyring.Delete(keyringServiceLegacy, keyringUser); err2 != nil {
			return fmt.Errorf("delete master key from OS keyring: %w", err)
		}
		return nil
	}
	// Also clean up legacy if present (best-effort).
	_ = keyring.Delete(keyringServiceLegacy, keyringUser)
	return nil
}
