package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(importCmd)

	importCmd.Flags().String("profile", "", "Create a profile and add all imported secrets to it")
	importCmd.Flags().Bool("link", false, "Also create vibevault.toml linking the profile (requires --profile)")
	importCmd.Flags().Bool("overwrite", false, "Overwrite existing secrets without prompting")
}

var importCmd = &cobra.Command{
	Use:   "import <file>",
	Short: "Import secrets from a .env file",
	Long: `Import secrets from a .env file into the encrypted vault.

Each KEY=value line is stored as a secret. Environment variable names are
automatically converted to dot notation (e.g., OPENAI_API_KEY -> openai.api_key).

Use --profile to also create a profile with env var mappings for all imported
secrets. Use --link to additionally create a vibevault.toml in the current directory.

Examples:
  vibevault import .env
  vibevault import .env --profile myapp
  vibevault import .env --profile myapp --link
  vibevault import .env.production --profile prod --overwrite`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		profileName, _ := cmd.Flags().GetString("profile")
		doLink, _ := cmd.Flags().GetBool("link")
		overwrite, _ := cmd.Flags().GetBool("overwrite")

		if doLink && profileName == "" {
			return fmt.Errorf("--link requires --profile")
		}
		if profileName != "" {
			if err := vault.ValidateProfileName(profileName); err != nil {
				return err
			}
		}

		// Parse the .env file
		entries, err := parseEnvFile(filePath)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			fmt.Println("No key-value pairs found in the file.")
			return nil
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		// Import secrets
		var imported, updated, skipped int
		type importedEntry struct {
			secretName string
			envVar     string
		}
		var importedEntries []importedEntry

		for _, e := range entries {
			secretName := vault.EnvVarToSecretName(e.key)

			exists, err := store.SecretExists(secretName)
			if err != nil {
				return err
			}
			if exists && !overwrite {
				fmt.Printf("  Skip:    %s (already exists, use --overwrite)\n", secretName)
				skipped++
				// Still track for profile mapping
				importedEntries = append(importedEntries, importedEntry{secretName: secretName, envVar: e.key})
				continue
			}

			if err := store.SetSecret(secretName, e.value, ""); err != nil {
				return fmt.Errorf("store %s: %w", secretName, err)
			}

			if exists {
				fmt.Printf("  Update:  %s <- %s\n", secretName, e.key)
				updated++
			} else {
				fmt.Printf("  Import:  %s <- %s\n", secretName, e.key)
				imported++
			}
			importedEntries = append(importedEntries, importedEntry{secretName: secretName, envVar: e.key})
		}

		fmt.Printf("\nImported: %d new, %d updated, %d skipped\n", imported, updated, skipped)

		// Create profile if requested
		if profileName != "" && len(importedEntries) > 0 {
			// Try to create profile (ignore error if already exists)
			err := store.CreateProfile(profileName)
			if err != nil && !strings.Contains(err.Error(), "UNIQUE constraint") {
				return fmt.Errorf("create profile: %w", err)
			}

			addedToProfile := 0
			for _, ie := range importedEntries {
				if err := store.AddProfileEntry(profileName, ie.secretName, ie.envVar); err != nil {
					fmt.Fprintf(os.Stderr, "  Warning: could not add %s to profile: %v\n", ie.secretName, err)
					continue
				}
				addedToProfile++
			}
			fmt.Printf("Profile %q: %d entries\n", profileName, addedToProfile)
		}

		// Link to project if requested
		if doLink && profileName != "" {
			dir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get cwd: %w", err)
			}
			cfg := &project.Config{
				VibeKey: project.VibeKeySection{
					Profiles: []string{profileName},
				},
			}
			path, err := project.WriteConfig(dir, cfg)
			if err != nil {
				return fmt.Errorf("write config: %w", err)
			}
			fmt.Printf("Linked: %s\n", path)
		}

		// Show next steps
		fmt.Println()
		if profileName == "" {
			fmt.Println("Next steps:")
			fmt.Println("  vibevault profile create <name>     # Create a profile")
			fmt.Println("  vibevault profile add <name> <secret> --env VAR  # Add mappings")
		} else if !doLink {
			fmt.Println("Next steps:")
			fmt.Printf("  vibevault link --profiles %s   # Link to current project\n", profileName)
			fmt.Println("  vibevault unlock --ttl 1h           # Unlock for sensitive ops")
			fmt.Println("  vibevault run -- npm run dev         # Run with secrets")
		} else {
			fmt.Println("Next steps:")
			fmt.Println("  vibevault unlock --ttl 1h            # Unlock for sensitive ops")
			fmt.Println("  vibevault run -- npm run dev          # Run with secrets")
			fmt.Println("  vibevault materialize                 # Or write .env.local")
		}

		return nil
	},
}

type envEntry struct {
	key   string
	value string
}

// parseEnvFile reads a .env file and returns key-value pairs.
func parseEnvFile(path string) ([]envEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var entries []envEntry
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		// Skip export prefix
		line = strings.TrimPrefix(line, "export ")

		// Split on first =
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}

		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])

		// Remove surrounding quotes from value
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		if key == "" || value == "" {
			continue
		}

		// Validate the env var name
		if err := vault.ValidateEnvVarName(key); err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: skipping line %d: %v\n", lineNum, err)
			continue
		}

		entries = append(entries, envEntry{key: key, value: value})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return entries, nil
}
