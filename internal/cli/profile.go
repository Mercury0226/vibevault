package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Mercury0226/vibekey/internal/vault"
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
		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.CreateProfile(args[0]); err != nil {
			return err
		}
		fmt.Printf("Profile created: %s\n", args[0])
		fmt.Printf("\nAdd secrets to it:\n")
		fmt.Printf("  vibekey profile add %s openai.api_key --env OPENAI_API_KEY\n", args[0])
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

		store, err := vault.OpenStore()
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
		store, err := vault.OpenStore()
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
		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		profiles, err := store.ListProfiles()
		if err != nil {
			return err
		}

		if len(profiles) == 0 {
			fmt.Println("No profiles yet. Use 'vibekey profile create <name>' to create one.")
			return nil
		}

		for _, p := range profiles {
			full, err := store.GetProfile(p.Name)
			if err != nil {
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
		store, err := vault.OpenStore()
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
		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		if err := store.DeleteProfile(args[0]); err != nil {
			return err
		}
		fmt.Printf("Deleted profile: %s\n", args[0])
		return nil
	},
}
