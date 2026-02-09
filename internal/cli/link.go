package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(linkCmd)
	linkCmd.Flags().String("profiles", "", "Comma-separated profile names to link")
	linkCmd.MarkFlagRequired("profiles")
}

var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link profiles to the current project (creates vibevault.toml)",
	Long: `Creates or updates vibevault.toml in the current directory.
This file declares which profiles the project uses and is safe to commit.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		profilesFlag, _ := cmd.Flags().GetString("profiles")
		raw := strings.Split(profilesFlag, ",")
		seen := map[string]struct{}{}
		var profileNames []string
		for _, p := range raw {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if err := vault.ValidateProfileName(p); err != nil {
				return err
			}
			if _, ok := seen[p]; ok {
				return fmt.Errorf("duplicate profile name %q", p)
			}
			seen[p] = struct{}{}
			profileNames = append(profileNames, p)
		}
		if len(profileNames) == 0 {
			return fmt.Errorf("no valid profile names provided")
		}

		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get cwd: %w", err)
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()
		for _, p := range profileNames {
			if _, err := store.GetProfile(p); err != nil {
				return err
			}
		}

		cfg := &project.Config{
			VibeKey: project.VibeKeySection{
				Profiles: profileNames,
			},
		}

		path, err := project.WriteConfig(dir, cfg)
		if err != nil {
			return err
		}

		fmt.Printf("Created: %s\n", path)
		fmt.Printf("Linked profiles: %s\n", strings.Join(profileNames, ", "))
		fmt.Println()
		fmt.Println("Now you can:")
		fmt.Println("  vibevault run -- npm run dev      # inject env vars into process")
		fmt.Println("  vibevault materialize              # write .env.local")
		return nil
	},
}
