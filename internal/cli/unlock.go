package cli

import (
	"fmt"
	"time"

	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(unlockCmd)
	rootCmd.AddCommand(lockCmd)

	unlockCmd.Flags().Duration("ttl", 1*time.Hour, "Time-to-live for the unlock session (e.g., 30m, 1h, 2h)")
}

var unlockCmd = &cobra.Command{
	Use:   "unlock",
	Short: "Create a time-limited unlock session for sensitive operations",
	Long:  "Enables sensitive operations (materialize/inject/run) for the specified duration. After the TTL expires, the session is automatically revoked.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ttl, _ := cmd.Flags().GetDuration("ttl")
		if err := vault.ValidateTTL(ttl); err != nil {
			return err
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.CreateUnlockSession(ttl); err != nil {
			return err
		}

		fmt.Printf("Unlocked for %s (until %s)\n", ttl, time.Now().Add(ttl).Format("15:04:05"))
		fmt.Println("Sensitive operations (materialize/inject/run) are now available.")
		fmt.Println("Run 'vibevault lock' to revoke early.")
		return nil
	},
}

var lockCmd = &cobra.Command{
	Use:   "lock",
	Short: "Revoke all unlock sessions",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.RevokeUnlock(); err != nil {
			return err
		}
		fmt.Println("All unlock sessions revoked. Sensitive operations are now locked.")
		return nil
	},
}
