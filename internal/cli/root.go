package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// LegacyMode is set to true when the CLI is invoked via the deprecated "vibekey" binary.
var LegacyMode bool

var rootCmd = &cobra.Command{
	Use:   "vibevault",
	Short: "Centralized API key management for AI coding tools",
	Long: `VibeVault - One vault, every AI coding tool.

Store all your API keys once in a local encrypted vault.
Access them from Cursor, Claude Code, Continue, Cline, Windsurf, Zed,
or any tool -- via MCP, env injection, or .env materialization.

Quick start (3 commands):
  vibevault add openai.api_key         Add a key (auto-init, auto-profile, auto-link)
  vibevault install cursor             Set up MCP in your AI tool (one time)
  vibevault run -- npm run dev         Run with secrets injected

Advanced usage:
  vibevault set <name>                 Store a secret (no profile/link)
  vibevault profile create <name>      Create a profile manually
  vibevault link --profiles p1,p2      Link profiles to a project
  vibevault import .env --profile app  Import .env file into vault
  vibevault quickstart                 Interactive setup wizard`,
}

func init() {
	// Auto-detect legacy mode from the binary name (e.g. vibekey or vibekey.exe)
	if len(os.Args) > 0 {
		base := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
		if base == "vibekey" {
			LegacyMode = true
		}
	}
}

// Execute runs the CLI.
func Execute() error {
	if LegacyMode {
		fmt.Fprintln(os.Stderr, "WARNING: \"vibekey\" has been renamed to \"vibevault\". Please use \"vibevault\" instead. The \"vibekey\" command is deprecated and will be removed in a future release.")
		rootCmd.Use = "vibekey"
	}
	return rootCmd.Execute()
}
