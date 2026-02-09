package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/Mercury0226/vibevault/internal/vault"
	"golang.org/x/term"
)

const defaultInlineUnlockTTL = time.Hour

// ensureUnlocked checks if the vault is unlocked. If not, and the terminal is
// interactive, it prompts the user to unlock. Returns nil if the vault is
// unlocked (or was just unlocked), or ErrUnlockRequired otherwise.
func ensureUnlocked(store *vault.Store, inlineUnlock bool) error {
	unlocked, err := store.IsUnlocked()
	if err != nil {
		return err
	}
	if unlocked {
		return nil
	}

	// If --unlock flag was passed, unlock automatically
	if inlineUnlock {
		if err := store.CreateUnlockSession(defaultInlineUnlockTTL); err != nil {
			return fmt.Errorf("auto-unlock: %w", err)
		}
		fmt.Fprintf(os.Stderr, "[vibevault] Auto-unlocked for %s\n", defaultInlineUnlockTTL)
		return nil
	}

	// If running in an interactive terminal, offer to unlock
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprintf(os.Stderr, "Vault is locked. Unlock now for 1 hour? [Y/n] ")
		buf := make([]byte, 1)
		os.Stdin.Read(buf)
		if buf[0] == 'n' || buf[0] == 'N' {
			return vault.ErrUnlockRequired
		}
		if err := store.CreateUnlockSession(defaultInlineUnlockTTL); err != nil {
			return fmt.Errorf("unlock: %w", err)
		}
		fmt.Fprintf(os.Stderr, "[vibevault] Unlocked for %s (until %s)\n",
			defaultInlineUnlockTTL, time.Now().Add(defaultInlineUnlockTTL).Format("15:04:05"))
		return nil
	}

	// Non-interactive: return a clear error
	return fmt.Errorf("vault is locked\n\nRun 'vibevault unlock --ttl 1h' first, or use --unlock flag")
}
