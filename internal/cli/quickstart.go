package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Mercury0226/vibevault/internal/install"
	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func init() {
	rootCmd.AddCommand(quickstartCmd)
}

var quickstartCmd = &cobra.Command{
	Use:   "quickstart",
	Short: "Interactive one-step setup wizard",
	Long: `Set up VibeVault in one command: initialize the vault, import secrets,
create a profile, link to the project, install into your AI coding tool,
and unlock -- all in a single interactive flow.

This is the fastest way to go from zero to working secrets in your AI tool.`,
	RunE: runQuickstart,
}

func runQuickstart(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)
	interactive := term.IsTerminal(int(os.Stdin.Fd()))

	fmt.Println("VibeVault quickstart")
	fmt.Println()

	// Step 1: Initialize vault if needed
	exists, err := vault.VaultExists()
	if err != nil {
		return err
	}
	if !exists {
		fmt.Println("[1/5] Initializing vault...")
		masterKey, err := vault.GenerateMasterKey()
		if err != nil {
			return fmt.Errorf("generate master key: %w", err)
		}
		if err := vault.StoreMasterKey(masterKey); err != nil {
			return fmt.Errorf("store master key: %w", err)
		}
		// Open store to trigger DB creation
		s, err := openStore()
		if err != nil {
			return err
		}
		s.Close()
		fmt.Println("  Vault created and master key stored in OS keyring.")
	} else {
		fmt.Println("[1/5] Vault already initialized.")
	}
	fmt.Println()

	store, err := openStore()
	if err != nil {
		return err
	}
	defer store.Close()

	// Step 2: Import secrets from .env or prompt
	fmt.Println("[2/5] Setting up secrets...")

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get cwd: %w", err)
	}

	envFiles := findEnvFiles(dir)
	profileName := "default"
	var importedCount int

	if len(envFiles) > 0 && interactive {
		fmt.Printf("  Found .env file(s): %s\n", strings.Join(envFiles, ", "))
		fmt.Printf("  Import secrets from %s? [Y/n] ", envFiles[0])
		answer := readLine(reader)
		if answer == "" || strings.ToLower(answer) == "y" || strings.ToLower(answer) == "yes" {
			fmt.Print("  Profile name [default]: ")
			name := readLine(reader)
			if name != "" {
				profileName = name
			}

			importedCount, err = quickImportEnv(store, envFiles[0], profileName)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Warning: import failed: %v\n", err)
			} else {
				fmt.Printf("  Imported %d secrets into profile %q\n", importedCount, profileName)
			}
		}
	}

	if importedCount == 0 && interactive {
		// No import happened, offer manual setup
		secrets, _ := store.ListSecrets()
		if len(secrets) == 0 {
			fmt.Println("  No secrets found. Add secrets now.")
			fmt.Println("  Enter secrets in format: name (e.g., openai.api_key)")
			fmt.Println("  Press Enter with empty name when done.")
			fmt.Println()

			var addedSecrets []string
			for {
				fmt.Print("  Secret name: ")
				name := readLine(reader)
				if name == "" {
					break
				}
				if err := vault.ValidateSecretName(name); err != nil {
					fmt.Printf("  Invalid name: %v\n", err)
					continue
				}
				value, err := vault.ReadSecretFromTerminal(fmt.Sprintf("  Value for %s: ", name))
				if err != nil {
					fmt.Fprintf(os.Stderr, "  Error reading value: %v\n", err)
					continue
				}
				if value == "" {
					fmt.Println("  Empty value, skipping.")
					continue
				}
				if err := store.SetSecret(name, value, ""); err != nil {
					fmt.Fprintf(os.Stderr, "  Error storing: %v\n", err)
					continue
				}
				addedSecrets = append(addedSecrets, name)
				fmt.Printf("  Stored: %s\n", name)
			}

			if len(addedSecrets) > 0 {
				// Create profile and add entries
				fmt.Print("  Profile name [default]: ")
				name := readLine(reader)
				if name != "" {
					profileName = name
				}
				_ = store.CreateProfile(profileName)
				for _, sn := range addedSecrets {
					envVar := vault.SecretNameToEnvVar(sn)
					_ = store.AddProfileEntry(profileName, sn, envVar)
				}
				fmt.Printf("  Created profile %q with %d entries\n", profileName, len(addedSecrets))
			}
		} else {
			fmt.Printf("  Found %d existing secret(s).\n", len(secrets))
			// Check if profiles exist
			profiles, _ := store.ListProfiles()
			if len(profiles) > 0 {
				profileName = profiles[0].Name
				fmt.Printf("  Using existing profile: %s\n", profileName)
			}
		}
	}
	fmt.Println()

	// Step 3: Link to project
	fmt.Println("[3/5] Linking to project...")
	_, _, cfgErr := project.LoadConfigFromDir(dir)
	if cfgErr != nil {
		profiles, _ := store.ListProfiles()
		if len(profiles) > 0 {
			cfg := &project.Config{
				VibeKey: project.VibeKeySection{
					Profiles: []string{profileName},
				},
			}
			path, err := project.WriteConfig(dir, cfg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Warning: could not write config: %v\n", err)
			} else {
				fmt.Printf("  Created: %s\n", path)
			}
		} else {
			fmt.Println("  No profiles to link. Skipping.")
		}
	} else {
		fmt.Println("  vibevault.toml already exists.")
	}
	fmt.Println()

	// Step 4: Install into AI tools
	fmt.Println("[4/5] Installing MCP server into AI tools...")
	if interactive {
		clients := install.SupportedClients()
		fmt.Println("  Select AI tools to configure (comma-separated numbers):")
		for i, c := range clients {
			fmt.Printf("    %d. %s\n", i+1, c.Name)
		}
		fmt.Print("  Enter numbers (e.g., 1,2) or 'all', empty to skip: ")
		selection := readLine(reader)

		selectedIDs := parseToolSelection(selection, clients)
		for _, id := range selectedIDs {
			result, err := install.Install(id, false)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Warning: %s install failed: %v\n", id, err)
				continue
			}
			if result.Created {
				fmt.Printf("  Created MCP config for %s\n", result.Client)
			} else {
				fmt.Printf("  Updated MCP config for %s\n", result.Client)
			}
			// Auto-setup policy
			autoSetupPolicy(id)
		}
	} else {
		fmt.Println("  Non-interactive mode: run 'vibevault install <tool>' manually.")
	}
	fmt.Println()

	// Step 5: Unlock
	fmt.Println("[5/5] Unlocking vault...")
	unlocked, _ := store.IsUnlocked()
	if !unlocked {
		ttl := time.Hour
		if err := store.CreateUnlockSession(ttl); err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: could not unlock: %v\n", err)
		} else {
			fmt.Printf("  Unlocked for %s (until %s)\n", ttl, time.Now().Add(ttl).Format("15:04:05"))
		}
	} else {
		fmt.Println("  Already unlocked.")
	}

	fmt.Println()
	fmt.Println("Setup complete. Next:")
	fmt.Println("  vibevault run -- npm run dev     # Run with secrets injected")
	fmt.Println("  vibevault materialize            # Write .env.local file")
	fmt.Println("  vibevault status                 # Check current state")
	fmt.Println()
	fmt.Println("MCP integrations can access VibeVault after installation.")
	return nil
}

// findEnvFiles looks for .env files in the given directory.
func findEnvFiles(dir string) []string {
	patterns := []string{".env", ".env.local", ".env.development", ".env.production"}
	var found []string
	for _, p := range patterns {
		path := filepath.Join(dir, p)
		if _, err := os.Stat(path); err == nil {
			found = append(found, p)
		}
	}
	return found
}

// quickImportEnv imports secrets from an env file and creates a profile.
func quickImportEnv(store *vault.Store, filename, profileName string) (int, error) {
	entries, err := parseEnvFile(filename)
	if err != nil {
		return 0, err
	}
	if len(entries) == 0 {
		return 0, nil
	}

	// Import secrets
	count := 0
	for _, e := range entries {
		secretName := vault.EnvVarToSecretName(e.key)
		exists, _ := store.SecretExists(secretName)
		if exists {
			continue
		}
		if err := store.SetSecret(secretName, e.value, ""); err != nil {
			continue
		}
		count++
	}

	// Create profile
	_ = store.CreateProfile(profileName)
	for _, e := range entries {
		secretName := vault.EnvVarToSecretName(e.key)
		_ = store.AddProfileEntry(profileName, secretName, e.key)
	}

	return count, nil
}

// parseToolSelection parses user input for tool selection.
func parseToolSelection(input string, clients []install.ClientInfo) []string {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return nil
	}
	if input == "all" {
		var ids []string
		for _, c := range clients {
			ids = append(ids, c.ID)
		}
		return ids
	}

	var ids []string
	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		idx := 0
		if _, err := fmt.Sscanf(part, "%d", &idx); err == nil && idx >= 1 && idx <= len(clients) {
			ids = append(ids, clients[idx-1].ID)
		}
	}
	return ids
}

// readLine reads a line from the reader and trims whitespace.
func readLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}
