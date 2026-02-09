package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "vibekey",
	Short: "Centralized API key management for AI coding tools",
	Long: `VibeKey - One vault, every AI coding tool.

Store all your API keys once in a local encrypted vault.
Access them from Cursor, Claude Code, Continue, Cline, Windsurf, Zed,
or any tool -- via MCP, env injection, or .env materialization.

Quick start (3 commands):
  vibekey add openai.api_key         Add a key (auto-init, auto-profile, auto-link)
  vibekey install cursor             Set up MCP in your AI tool (one time)
  vibekey run -- npm run dev         Run with secrets injected

Advanced usage:
  vibekey set <name>                 Store a secret (no profile/link)
  vibekey profile create <name>      Create a profile manually
  vibekey link --profiles p1,p2      Link profiles to a project
  vibekey import .env --profile app  Import .env file into vault
  vibekey quickstart                 Interactive setup wizard`,
}

// Execute runs the CLI.
func Execute() error {
	return rootCmd.Execute()
}
