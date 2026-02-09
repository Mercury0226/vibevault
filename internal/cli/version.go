package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Set via ldflags at build time.
var (
	Version = "0.1.0-dev"
	Commit  = "unknown"
)

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version",
	Run: func(cmd *cobra.Command, args []string) {
		name := "vibevault"
		if LegacyMode {
			name = "vibekey"
		}
		fmt.Printf("%s %s (%s)\n", name, Version, Commit)
	},
}
