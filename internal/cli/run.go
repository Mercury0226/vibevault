package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Mercury0226/vibekey/internal/project"
	"github.com/Mercury0226/vibekey/internal/vault"
)

func init() {
	rootCmd.AddCommand(runCmd)
}

var runCmd = &cobra.Command{
	Use:                "run -- <command> [args...]",
	Short:              "Run a command with secrets injected as environment variables",
	Long:               "Resolves all secrets from linked profiles and injects them as env vars into the child process. No secrets are written to disk.",
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmdArgs := args
		for i, a := range args {
			if a == "--" {
				cmdArgs = args[i+1:]
				break
			}
		}

		if len(cmdArgs) == 0 {
			return fmt.Errorf("no command specified\n\nUsage: vibekey run -- <command> [args...]")
		}

		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get cwd: %w", err)
		}

		cfg, _, err := project.LoadConfigFromDir(dir)
		if err != nil {
			return err
		}

		store, err := vault.OpenStore()
		if err != nil {
			return err
		}
		defer store.Close()

		envValues, err := store.ResolveEnvValues(cfg.VibeKey.Profiles)
		if err != nil {
			return err
		}

		if cfg.EnvOverrides != nil {
			envMap, _ := store.ResolveProfiles(cfg.VibeKey.Profiles)
			for secretName, newEnvVar := range cfg.EnvOverrides {
				for oldEnvVar, sec := range envMap {
					if sec == secretName {
						if val, ok := envValues[oldEnvVar]; ok {
							delete(envValues, oldEnvVar)
							envValues[newEnvVar] = val
						}
						break
					}
				}
			}
		}

		if cfg.ExtraSecrets != nil {
			for secretName, envVar := range cfg.ExtraSecrets {
				sec, err := store.GetSecret(secretName)
				if err != nil {
					return fmt.Errorf("extra secret %s: %w", secretName, err)
				}
				envValues[envVar] = sec.Value
			}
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

		fmt.Fprintf(os.Stderr, "[vibekey] Injected %d env vars: %s\n", len(varNames), strings.Join(varNames, ", "))

		if err := child.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}
		return nil
	},
}
