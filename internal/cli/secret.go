package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(setCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(removeCmd)

	setCmd.Flags().StringP("tags", "t", "", "Comma-separated tags (e.g., service:openai,env:prod)")
	setCmd.Flags().StringP("value", "v", "", "Secret value (if not provided, reads interactively)")
	removeCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
}

var setCmd = &cobra.Command{
	Use:   "set <name>",
	Short: "Store or update a secret",
	Long: `Store a secret in the encrypted vault. The value is read interactively
(without echoing) unless provided via --value or stdin pipe.

Secret names use dot notation: service.key_name (e.g., openai.api_key, supabase.url)`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		tags, _ := cmd.Flags().GetString("tags")
		value, _ := cmd.Flags().GetString("value")
		if err := vault.ValidateSecretName(name); err != nil {
			return err
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if value == "" {
			// Check if stdin is a pipe
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) == 0 {
				// Reading from pipe
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					value = strings.TrimSpace(scanner.Text())
				}
			} else {
				// Interactive: read without echo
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
		if err := store.SetSecret(name, value, tags); err != nil {
			return err
		}

		if existed {
			fmt.Printf("Updated: %s\n", name)
		} else {
			fmt.Printf("Stored:  %s\n", name)
		}
		return nil
	},
}

var getCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Show secret metadata (value is never printed)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := vault.ValidateSecretName(args[0]); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		// We call GetSecretMetadata but never print the value
		sec, err := store.GetSecretMetadata(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Name:       %s\n", sec.Name)
		fmt.Printf("Tags:       %s\n", sec.Tags)
		fmt.Printf("Created:    %s\n", sec.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated:    %s\n", sec.UpdatedAt.Format("2006-01-02 15:04:05"))
		if !sec.UsedAt.IsZero() {
			fmt.Printf("Last used:  %s\n", sec.UsedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Printf("Value:      *** (use 'vibevault run' or 'vibevault materialize' to inject)\n")
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all secrets (metadata only, no values)",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		secrets, err := store.ListSecrets()
		if err != nil {
			return err
		}

		if len(secrets) == 0 {
			fmt.Println("No secrets stored yet. Use 'vibevault set <name>' to add one.")
			return nil
		}

		fmt.Printf("%-30s %-20s %-20s\n", "NAME", "TAGS", "UPDATED")
		fmt.Printf("%-30s %-20s %-20s\n", "----", "----", "-------")
		for _, s := range secrets {
			fmt.Printf("%-30s %-20s %-20s\n",
				s.Name,
				truncate(s.Tags, 18),
				s.UpdatedAt.Format("2006-01-02 15:04"),
			)
		}
		fmt.Printf("\n%d secret(s) total\n", len(secrets))
		return nil
	},
}

var removeCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Delete a secret from the vault",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		skipConfirm, _ := cmd.Flags().GetBool("yes")
		name := args[0]

		if err := vault.ValidateSecretName(name); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		// Check dependencies
		profiles, err := store.FindProfilesUsingSecret(name)
		if err != nil {
			return err
		}

		if !skipConfirm {
			if len(profiles) > 0 {
				fmt.Printf("Warning: %s is used in %d profile(s): %s\n", name, len(profiles), strings.Join(profiles, ", "))
				fmt.Println("Removing it will also remove it from these profiles.")
			}
			fmt.Printf("Delete secret %q? [y/N] ", name)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}

		if err := store.RemoveSecret(name); err != nil {
			return err
		}
		fmt.Printf("Removed: %s\n", name)
		if len(profiles) > 0 {
			fmt.Printf("Also removed from profiles: %s\n", strings.Join(profiles, ", "))
		}
		return nil
	},
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
