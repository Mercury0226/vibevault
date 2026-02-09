package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(statusCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show vault, unlock, secrets, profiles, and project status",
	Long:  "Displays a comprehensive overview of the VibeVault state including vault health, unlock sessions, stored secrets, profiles, and current project configuration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Vault existence
		exists, err := vault.VaultExists()
		if err != nil {
			return err
		}
		if !exists {
			fmt.Println("Vault:     not initialized")
			fmt.Println()
			fmt.Println("Run 'vibevault init' to get started.")
			return nil
		}

		// Try to get vault path info
		vaultPath, _ := vault.DefaultVaultPath()
		vaultSize := ""
		if info, err := os.Stat(vaultPath); err == nil {
			kb := info.Size() / 1024
			if kb < 1 {
				vaultSize = fmt.Sprintf(" (%d bytes)", info.Size())
			} else {
				vaultSize = fmt.Sprintf(" (%dKB)", kb)
			}
		}
		fmt.Printf("Vault:     initialized%s\n", vaultSize)

		store, err := openStore()
		if err != nil {
			fmt.Printf("           error: %v\n", err)
			return nil
		}
		defer store.Close()

		// Unlock status
		unlocked, err := store.IsUnlocked()
		if err != nil {
			fmt.Printf("Unlock:    error: %v\n", err)
		} else if unlocked {
			expiry, err := store.GetUnlockExpiry()
			if err == nil && expiry != nil {
				remaining := time.Until(*expiry).Round(time.Minute)
				if remaining < time.Minute {
					remaining = remaining.Round(time.Second)
				}
				fmt.Printf("Unlock:    active (expires in %s)\n", remaining)
			} else {
				fmt.Println("Unlock:    active")
			}
		} else {
			fmt.Println("Unlock:    locked")
		}

		// Secrets count
		secrets, err := store.ListSecrets()
		if err != nil {
			fmt.Printf("Secrets:   error: %v\n", err)
		} else {
			fmt.Printf("Secrets:   %d stored\n", len(secrets))
		}

		// Profiles
		profiles, err := store.ListProfiles()
		if err != nil {
			fmt.Printf("Profiles:  error: %v\n", err)
		} else if len(profiles) == 0 {
			fmt.Println("Profiles:  none")
		} else {
			names := make([]string, len(profiles))
			for i, p := range profiles {
				names[i] = p.Name
			}
			fmt.Printf("Profiles:  %d (%s)\n", len(profiles), strings.Join(names, ", "))
		}

		// Current project
		dir, err := os.Getwd()
		if err == nil {
			cfg, configPath, loadErr := project.LoadConfigFromDir(dir)
			if loadErr != nil {
				fmt.Println("Project:   no vibevault.toml found")
			} else {
				fmt.Printf("Project:   %s\n", configPath)
				if len(cfg.VibeKey.Profiles) > 0 {
					// Count total env vars
					totalVars := 0
					for _, pName := range cfg.VibeKey.Profiles {
						p, err := store.GetProfile(pName)
						if err == nil {
							totalVars += len(p.Entries)
						}
					}
					totalVars += len(cfg.ExtraSecrets)
					fmt.Printf("  Linked:  %s (%d env vars)\n",
						strings.Join(cfg.VibeKey.Profiles, ", "), totalVars)
				}
				if len(cfg.EnvOverrides) > 0 {
					fmt.Printf("  Overrides: %d\n", len(cfg.EnvOverrides))
				}
				if len(cfg.ExtraSecrets) > 0 {
					fmt.Printf("  Extras:  %d\n", len(cfg.ExtraSecrets))
				}
			}
		}

		// Policy rules count
		rules, err := store.ListPolicyRules("", "")
		if err == nil && len(rules) > 0 {
			fmt.Printf("Policies:  %d rules\n", len(rules))
		}

		return nil
	},
}
