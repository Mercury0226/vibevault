package cli

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/Mercury0226/vibevault/internal/vault"
)

// openStore is a test seam for replacing vault.OpenStore.
var openStore = openStoreWithHint

func openStoreWithHint() (*vault.Store, error) {
	store, err := vault.OpenStore()
	if err == nil {
		return store, nil
	}

	msg := err.Error()

	// Keyring errors
	if strings.Contains(msg, "get master key from OS keyring") || strings.Contains(msg, "keyring") {
		hint := "Run 'vibevault init' to create your vault and store a master key."
		if runtime.GOOS == "linux" {
			hint += "\n\nOn Linux, ensure a D-Bus secret service is running (e.g., gnome-keyring, KeePassXC)."
		}
		return nil, fmt.Errorf("%w\n\n%s", err, hint)
	}

	// Vault file errors
	if strings.Contains(msg, "open database") || strings.Contains(msg, "no such file") {
		return nil, fmt.Errorf("%w\n\nThe vault database was not found. Run 'vibevault init' to create it.", err)
	}

	// Migration errors
	if strings.Contains(msg, "migration") {
		return nil, fmt.Errorf("%w\n\nThe vault database may be corrupted. Try restoring from a backup:\n  vibevault restore <backup-file>", err)
	}

	return nil, err
}
