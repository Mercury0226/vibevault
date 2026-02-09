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
	rootCmd.AddCommand(profileCmd)
	profileCmd.AddCommand(profileCreateCmd)
	profileCmd.AddCommand(profileAddCmd)
	profileCmd.AddCommand(profileRemoveEntryCmd)
	profileCmd.AddCommand(profileListCmd)
	profileCmd.AddCommand(profileShowCmd)
	profileCmd.AddCommand(profileDeleteCmd)

	profileAddCmd.Flags().String("env", "", "Environment variable name (e.g., OPENAI_API_KEY)")
	profileAddCmd.MarkFlagRequired("env")

	profileDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
}

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage profiles (reusable secret sets with env var mappings)",
}

var profileCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := vault.ValidateProfileName(args[0]); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.CreateProfile(args[0]); err != nil {
			return err
		}
		fmt.Printf("Profile created: %s\n", args[0])
		fmt.Printf("\nAdd secrets to it:\n")
		fmt.Printf("  vibevault profile add %s openai.api_key --env OPENAI_API_KEY\n", args[0])
		return nil
	},
}

var profileAddCmd = &cobra.Command{
	Use:   "add <profile> <secret>",
	Short: "Add a secret to a profile with an env var mapping",
	Long:  "Maps a stored secret to an environment variable name within a profile.",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		profileName := args[0]
		secretName := args[1]
		envVar, _ := cmd.Flags().GetString("env")
		if err := vault.ValidateProfileName(profileName); err != nil {
			return err
		}
		if err := vault.ValidateSecretName(secretName); err != nil {
			return err
		}
		if err := vault.ValidateEnvVarName(envVar); err != nil {
			return err
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.AddProfileEntry(profileName, secretName, envVar); err != nil {
			return err
		}
		fmt.Printf("Added: %s -> %s (in profile %s)\n", secretName, envVar, profileName)
		return nil
	},
}

var profileRemoveEntryCmd = &cobra.Command{
	Use:   "remove-entry <profile> <secret>",
	Short: "Remove a secret from a profile",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := vault.ValidateProfileName(args[0]); err != nil {
			return err
		}
		if err := vault.ValidateSecretName(args[1]); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.RemoveProfileEntry(args[0], args[1]); err != nil {
			return err
		}
		fmt.Printf("Removed %s from profile %s\n", args[1], args[0])
		return nil
	},
}

var profileListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		profiles, err := store.ListProfiles()
		if err != nil {
			return err
		}

		if len(profiles) == 0 {
			fmt.Println("No profiles yet. Use 'vibevault profile create <name>' to create one.")
			return nil
		}

		for _, p := range profiles {
			full, err := store.GetProfile(p.Name)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not read profile %s: %v\n", p.Name, err)
				continue
			}
			fmt.Printf("%s (%d entries)\n", p.Name, len(full.Entries))
			for _, e := range full.Entries {
				fmt.Printf("  %s -> %s\n", e.SecretName, e.EnvVar)
			}
		}
		return nil
	},
}

var profileShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show profile details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := vault.ValidateProfileName(args[0]); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		p, err := store.GetProfile(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Profile: %s\n", p.Name)
		fmt.Printf("Created: %s\n", p.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()

		if len(p.Entries) == 0 {
			fmt.Println("No entries yet.")
			return nil
		}

		fmt.Printf("%-30s %-30s\n", "SECRET", "ENV VAR")
		fmt.Printf("%-30s %-30s\n", "------", "-------")
		for _, e := range p.Entries {
			fmt.Printf("%-30s %-30s\n", e.SecretName, e.EnvVar)
		}
		return nil
	},
}

var profileDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a profile (does not delete the secrets themselves)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		skipConfirm, _ := cmd.Flags().GetBool("yes")
		name := args[0]

		if err := vault.ValidateProfileName(name); err != nil {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		// Show what will be deleted
		p, err := store.GetProfile(name)
		if err != nil {
			return err
		}

		if !skipConfirm {
			if len(p.Entries) > 0 {
				fmt.Printf("Profile %q has %d entries:\n", name, len(p.Entries))
				for _, e := range p.Entries {
					fmt.Printf("  %s -> %s\n", e.SecretName, e.EnvVar)
				}
				fmt.Println("(The secrets themselves will NOT be deleted.)")
			}
			fmt.Printf("Delete profile %q? [y/N] ", name)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}

		if err := store.DeleteProfile(name); err != nil {
			return err
		}
		fmt.Printf("Deleted profile: %s\n", name)
		return nil
	},
}
