package cli

import (
	"os"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(completionCmd)
}

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate a shell completion script for vibevault.

To load completions:

Bash:
  $ source <(vibevault completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ vibevault completion bash > /etc/bash_completion.d/vibevault
  # macOS:
  $ vibevault completion bash > $(brew --prefix)/etc/bash_completion.d/vibevault

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. Execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc
  # To load completions for each session, execute once:
  $ vibevault completion zsh > "${fpath[1]}/_vibevault"
  # You will need to start a new shell for this setup to take effect.

Fish:
  $ vibevault completion fish | source
  # To load completions for each session, execute once:
  $ vibevault completion fish > ~/.config/fish/completions/vibevault.fish

PowerShell:
  PS> vibevault completion powershell | Out-String | Invoke-Expression
  # To load completions for every new session, add the output to your profile:
  PS> vibevault completion powershell >> $PROFILE
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}
