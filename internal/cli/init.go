package cli

import (
	"fmt"
	"runtime"

	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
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

		store, err := openStore()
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
		fmt.Println("  vibevault set openai.api_key        # Store a secret")
		fmt.Println("  vibevault profile create fullstack   # Create a profile")
		fmt.Println("  vibevault install cursor             # Set up MCP server")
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
