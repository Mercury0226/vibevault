package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Mercury0226/vibekey/internal/install"
)

func init() {
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(installListCmd)

	installCmd.Flags().Bool("dry-run", false, "Show what would be written without making changes")
}

var installCmd = &cobra.Command{
	Use:   "install <client>",
	Short: "Configure the MCP server in an AI coding tool",
	Long: `Writes the MCP server configuration to the given AI coding tool.

Supported clients: cursor, claude-code, continue, cline, windsurf, zed

Use --dry-run to preview changes without writing.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		result, err := install.Install(args[0], dryRun)
		if err != nil {
			return err
		}

		if dryRun {
			fmt.Printf("=== Dry run: %s ===\n", result.Client)
			fmt.Printf("Config path: %s\n\n", result.ConfigPath)
			fmt.Println(result.DryRun)
			return nil
		}

		if result.Created {
			fmt.Printf("Created MCP config for %s\n", result.Client)
		} else {
			fmt.Printf("Updated MCP config for %s\n", result.Client)
		}
		fmt.Printf("Config: %s\n", result.ConfigPath)
		fmt.Println()
		fmt.Printf("Restart %s to activate the VibeKey MCP server.\n", result.Client)
		return nil
	},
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
		fmt.Println("Install with: vibekey install <id>")
		fmt.Println("Preview with: vibekey install <id> --dry-run")
		return nil
	},
}
