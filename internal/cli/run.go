package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(runCmd)
}

var runCmd = &cobra.Command{
	Use:                "run [--unlock] -- <command> [args...]",
	Short:              "Run a command with secrets injected as environment variables",
	Long:               "Resolves all secrets from linked profiles and injects them as env vars into the child process. No secrets are written to disk.\n\nUse --unlock to automatically create an unlock session if the vault is locked.",
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Manual flag parsing since DisableFlagParsing is true
		autoUnlock := false
		var cmdArgs []string
		foundSep := false
		for _, a := range args {
			if a == "--" {
				foundSep = true
				cmdArgs = nil // reset, take everything after --
				continue
			}
			if foundSep {
				cmdArgs = append(cmdArgs, a)
			} else if a == "--unlock" {
				autoUnlock = true
			}
		}
		// If no -- separator, treat all non-flag args as command
		if !foundSep {
			for _, a := range args {
				if a != "--unlock" {
					cmdArgs = append(cmdArgs, a)
				}
			}
		}

		if len(cmdArgs) == 0 {
			return fmt.Errorf("no command specified\n\nUsage: vibevault run [--unlock] -- <command> [args...]")
		}

		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get cwd: %w", err)
		}

		cfg, _, err := project.LoadConfigFromDir(dir)
		if err != nil {
			return err
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer store.Close()

		// Smart unlock: check and handle before resolving
		if err := ensureUnlocked(store, autoUnlock); err != nil {
			return err
		}

		envValues, err := store.ResolveProjectEnv(cfg)
		if err != nil {
			return err
		}

		env := os.Environ()
		var varNames []string
		for k, v := range envValues {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
			varNames = append(varNames, k)
		}

		store.LogAudit("inject", "cli", dir, varNames)

		child := exec.Command(cmdArgs[0], cmdArgs[1:]...)
		child.Env = env
		child.Stdin = os.Stdin
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr

		fmt.Fprintf(os.Stderr, "[vibevault] Injected %d env vars: %s\n", len(varNames), strings.Join(varNames, ", "))

		if err := child.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}
		return nil
	},
}
