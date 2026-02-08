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

Get started:
  vibekey init                       Initialize your vault
  vibekey set openai.api_key         Store a secret
  vibekey profile create fullstack   Create a profile
  vibekey install cursor             Set up MCP in Cursor
  vibekey link --profiles fullstack  Link profiles to a project
  vibekey run -- npm run dev         Run with secrets injected`,
}

// Execute runs the CLI.
func Execute() error {
	return rootCmd.Execute()
}
