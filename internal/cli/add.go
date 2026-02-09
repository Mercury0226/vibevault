package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("env", "e", "", "Environment variable name (auto-inferred if omitted)")
	addCmd.Flags().StringP("profile", "p", "default", "Profile to add the secret to")
	addCmd.Flags().StringP("value", "v", "", "Secret value (reads interactively if omitted)")
	addCmd.Flags().Bool("no-link", false, "Skip creating/updating vibevault.toml")
	addCmd.Flags().Bool("no-unlock", false, "Skip auto-unlock")
}

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a secret and update the current project setup",
	Long: `Adds a secret to the encrypted vault and updates local setup in one command:

  1. Initializes the vault if needed (first time only)
  2. Stores the secret with encryption
  3. Creates/updates a profile entry (secret -> env var)
  4. Creates/updates vibevault.toml for the current project
  5. Unlocks the vault for immediate use

Secret names use dot notation: service.key_name

Examples:
  vibevault add openai.api_key                    # Interactive (reads value securely)
  vibevault add stripe.secret_key --env STRIPE_KEY # Custom env var name
  vibevault add supabase.url -p myapp             # Use a specific profile
  echo "sk-xxx" | vibevault add openai.api_key    # Pipe value from stdin`,
	Args: cobra.ExactArgs(1),
	RunE: runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	envVar, _ := cmd.Flags().GetString("env")
	profileName, _ := cmd.Flags().GetString("profile")
	value, _ := cmd.Flags().GetString("value")
	noLink, _ := cmd.Flags().GetBool("no-link")
	noUnlock, _ := cmd.Flags().GetBool("no-unlock")

	// Validate secret name
	if err := vault.ValidateSecretName(name); err != nil {
		return err
	}

	// Auto-infer env var from secret name if not specified
	if envVar == "" {
		envVar = vault.SecretNameToEnvVar(name)
	}
	if err := vault.ValidateEnvVarName(envVar); err != nil {
		return err
	}

	// Validate profile name
	if err := vault.ValidateProfileName(profileName); err != nil {
		return err
	}

	// --- Step 1: Auto-init vault ---
	exists, err := vault.VaultExists()
	if err != nil {
		return err
	}
	if !exists {
		masterKey, err := vault.GenerateMasterKey()
		if err != nil {
			return fmt.Errorf("generate master key: %w", err)
		}
		if err := vault.StoreMasterKey(masterKey); err != nil {
			return fmt.Errorf("store master key: %w", err)
		}
		// Open store to trigger DB creation, then close
		s, err := openStore()
		if err != nil {
			return err
		}
		s.Close()
		fmt.Println("Vault: initialized (master key stored in OS keyring)")
	}

	store, err := openStore()
	if err != nil {
		return err
	}
	defer store.Close()

	// --- Step 2: Read secret value ---
	if value == "" {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			// Reading from pipe
			scanner := bufio.NewScanner(os.Stdin)
			if scanner.Scan() {
				value = strings.TrimSpace(scanner.Text())
			}
		} else {
			// Interactive: read without echo
			var err error
			value, err = vault.ReadSecretFromTerminal(fmt.Sprintf("Enter value for %s: ", name))
			if err != nil {
				return err
			}
		}
	}
	if value == "" {
		return fmt.Errorf("secret value cannot be empty")
	}

	existed, err := store.SecretExists(name)
	if err != nil {
		return err
	}
	if err := store.SetSecret(name, value, ""); err != nil {
		return err
	}
	if existed {
		fmt.Printf("Updated: %s\n", name)
	} else {
		fmt.Printf("Stored:  %s -> %s\n", name, envVar)
	}

	// --- Step 3: Create profile + add mapping ---
	_ = store.CreateProfile(profileName) // ignore "already exists" error
	if err := store.AddProfileEntry(profileName, name, envVar); err != nil {
		return fmt.Errorf("add to profile: %w", err)
	}
	fmt.Printf("Profile: %s (%s -> %s)\n", profileName, name, envVar)

	// --- Step 4: Link to project ---
	if !noLink {
		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get cwd: %w", err)
		}

		// Load existing config or create new one
		cfg, _, cfgErr := project.LoadConfigFromDir(dir)
		if cfgErr != nil {
			// No config yet, create one
			cfg = &project.Config{
				VibeKey: project.VibeKeySection{
					Profiles: []string{profileName},
				},
			}
		} else {
			// Config exists, add profile if not already present
			found := false
			for _, p := range cfg.VibeKey.Profiles {
				if p == profileName {
					found = true
					break
				}
			}
			if !found {
				cfg.VibeKey.Profiles = append(cfg.VibeKey.Profiles, profileName)
			}
		}

		if _, err := project.WriteConfig(dir, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not write vibevault.toml: %v\n", err)
		} else {
			fmt.Println("Linked:  vibevault.toml updated")
		}
	}

	// --- Step 5: Auto-unlock ---
	if !noUnlock {
		unlocked, _ := store.IsUnlocked()
		if !unlocked {
			ttl := time.Hour
			if err := store.CreateUnlockSession(ttl); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not auto-unlock: %v\n", err)
			} else {
				fmt.Printf("Unlock:  active for 1h (until %s)\n", time.Now().Add(ttl).Format("15:04"))
			}
		}
	}

	// --- Next steps (minimal) ---
	fmt.Println()
	fmt.Println("Next:")
	fmt.Println("  vibevault install cursor")
	fmt.Println("  vibevault run -- <command>")

	return nil
}
