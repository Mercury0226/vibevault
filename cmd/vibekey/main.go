// Deprecated: use cmd/vibevault instead. This binary is kept for backward compatibility.
package main

import (
	"fmt"
	"os"

	"github.com/Mercury0226/vibevault/internal/cli"
)

func main() {
	// Force legacy mode (also auto-detected from os.Args[0], but set explicitly for clarity)
	cli.LegacyMode = true
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
