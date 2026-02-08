package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/Mercury0226/vibekey/internal/vault"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the local encrypted vault",
	Long:  "Creates the vault database and generates a master key stored in the OS keyring.",
	RunE: func(cmd *cobra.Command, args []string) error {
		exists, err := vault.VaultExists()
		if err != nil {
			return err
		}
		if exists {
			fmt.Println("Vault already exists. Nothing to do.")
			return nil
		}

		masterKey, err := vault.GenerateMasterKey()
		if err != nil {
			return fmt.Errorf("generate master key: %w", err)
		}

		if err := vault.StoreMasterKey(masterKey); err != nil {
			return err
		}

		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		vaultDir, _ := vault.DefaultVaultDir()
		fmt.Println("Vault initialized successfully!")
		fmt.Printf("  Location:   %s\n", vaultDir)
		fmt.Printf("  Master key: stored in OS keyring (%s)\n", keyringBackendName())
		fmt.Println("  Encryption: AES-256-GCM")
		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Println("  vibekey set openai.api_key        # Store a secret")
		fmt.Println("  vibekey profile create fullstack   # Create a profile")
		fmt.Println("  vibekey install cursor             # Set up MCP server")
		return nil
	},
}

func keyringBackendName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS Keychain"
	case "windows":
		return "Windows Credential Manager"
	default:
		return "Linux secret-service"
	}
}
