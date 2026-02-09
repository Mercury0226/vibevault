package cli

import (
	"fmt"
	"os"

	"github.com/Mercury0226/vibevault/internal/install"
	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(installListCmd)

	installCmd.Flags().Bool("dry-run", false, "Show what would be written without making changes")
	installCmd.Flags().Bool("rotate-token", false, "Generate a new MCP token for this client (rotates existing token)")
	installCmd.Flags().Bool("activate-token", false, "In --dry-run mode, also store the token hash in the vault so manual config works")
	installCmd.Flags().Bool("no-auto-policy", false, "Skip automatic policy setup for the current project")
}

var installCmd = &cobra.Command{
	Use:   "install <client>",
	Short: "Configure the MCP server in an AI coding tool",
	Long: `Writes the MCP server configuration to the given AI coding tool.

Supported clients: cursor, claude-code, continue, cline, windsurf, zed
Also supported: copilot (VS Code Copilot Chat)

By default, if the current directory has a vibevault.toml, the install command
will also set up allow policies for the client. Use --no-auto-policy to skip.

Use --dry-run to preview changes without writing. For first-time manual setup,
use --dry-run --activate-token to register the token hash in your vault without
writing the config file.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		rotateToken, _ := cmd.Flags().GetBool("rotate-token")
		activateToken, _ := cmd.Flags().GetBool("activate-token")
		noAutoPolicy, _ := cmd.Flags().GetBool("no-auto-policy")

		result, err := install.InstallWithOptions(args[0], install.InstallOptions{
			DryRun:        dryRun,
			RotateToken:   rotateToken,
			ActivateToken: activateToken,
		})
		if err != nil {
			return err
		}

		if dryRun {
			fmt.Printf("=== Dry run: %s ===\n", result.Client)
			fmt.Printf("Config path: %s\n\n", result.ConfigPath)
			fmt.Println(result.DryRun)
			if !activateToken && result.TokenSource != "existing" {
				fmt.Println()
				fmt.Println("Note: this is a dry run. The token shown above was NOT registered in your vault.")
				fmt.Printf("To make a copied/manual config work, run:\n  vibevault install %s\n", args[0])
				fmt.Printf("Or register the token without writing the config file:\n  vibevault install %s --dry-run --activate-token\n", args[0])
			}
			if activateToken && result.TokenStored {
				fmt.Println()
				fmt.Println("Token registered in vault (dry-run mode). You can now copy the config above into the target file.")
			}
			return nil
		}

		if result.Created {
			fmt.Printf("Created MCP config for %s\n", result.Client)
		} else {
			fmt.Printf("Updated MCP config for %s\n", result.Client)
		}
		fmt.Printf("Config: %s\n", result.ConfigPath)

		// Auto-policy: if current directory has vibevault.toml, set up allow rules
		if !noAutoPolicy {
			autoSetupPolicy(args[0])
		}

		fmt.Println()
		fmt.Printf("Restart %s to activate the VibeVault MCP server.\n", result.Client)
		return nil
	},
}

// autoSetupPolicy sets allow policies for the client on the current project.
func autoSetupPolicy(clientID string) {
	dir, err := os.Getwd()
	if err != nil {
		return
	}

	// Only auto-configure if vibevault.toml exists
	_, _, err = project.LoadConfigFromDir(dir)
	if err != nil {
		return
	}

	store, err := openStore()
	if err != nil {
		return
	}
	defer store.Close()

	ops := []string{"env_materialize", "env_inject"}
	for _, op := range ops {
		// Only set if not already configured
		allowed, err := store.IsPolicyAllowed(clientID, dir, op)
		if err != nil || allowed {
			continue
		}
		if err := store.SetPolicyRule(clientID, dir, op, true); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not auto-set policy for %s: %v\n", op, err)
			continue
		}
	}
	fmt.Printf("Policy: auto-allowed env_materialize and env_inject for %s on %s\n", clientID, dir)
}

var installListCmd = &cobra.Command{
	Use:   "install-list",
	Short: "List all supported AI coding tools",
	RunE: func(cmd *cobra.Command, args []string) error {
		clients := install.SupportedClients()

		fmt.Println("Supported AI coding tools:")
		fmt.Println()
		fmt.Printf("%-15s %-50s\n", "ID", "CONFIG PATH")
		fmt.Printf("%-15s %-50s\n", "--", "-----------")
		for _, c := range clients {
			fmt.Printf("%-15s %-50s\n", c.ID, c.ConfigPath)
		}
		fmt.Println()
		fmt.Println("Install with: vibevault install <id>")
		fmt.Println("Preview with: vibevault install <id> --dry-run")
		return nil
	},
}
