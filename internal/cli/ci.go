package cli

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/secure"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(ciCmd)
	ciCmd.AddCommand(ciExportCmd)
	ciCmd.AddCommand(ciRunCmd)

	addCiCommonFlags(ciExportCmd)
	addCiCommonFlags(ciRunCmd)

	ciExportCmd.Flags().Bool("github-env", false, "Write variables to $GITHUB_ENV (recommended for GitHub Actions)")
	ciExportCmd.Flags().String("dotenv", "", "Write variables to a dotenv file (e.g. .env.ci). If set, values are written to disk.")

	ciRunCmd.Flags().Bool("print-vars", false, "Print injected variable names (never prints values)")
}

var ciCmd = &cobra.Command{
	Use:   "ci",
	Short: "CI helpers (inject secrets from encrypted backups without OS keyring)",
	Long: `CI helpers for environments where OS keyrings are unavailable (e.g., GitHub Actions runners).

These commands decrypt an encrypted VibeVault backup (.vkb) in-memory, open a temporary vault using
the embedded master key, create a short unlock session, and then export or inject secrets.

No secret values are printed by default.`,
}

var ciExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export secrets from a backup to CI environment",
	Long: `Export secrets for the current project from an encrypted backup file.

By default, secrets are resolved from vibevault.toml (profiles + overrides + extra_secrets).

Recommended for GitHub Actions:
  vibevault ci export --backup .vibevault-backup.vkb --password-env VIBEVAULT_BACKUP_PASSWORD --github-env`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, backupPath, pw, profiles, err := readCiInputs(cmd)
		if err != nil {
			return err
		}
		githubEnv, _ := cmd.Flags().GetBool("github-env")
		dotenv, _ := cmd.Flags().GetString("dotenv")

		if !githubEnv && strings.TrimSpace(dotenv) == "" {
			return fmt.Errorf("no output selected: use --github-env or --dotenv <file>")
		}
		if githubEnv && os.Getenv("GITHUB_ENV") == "" {
			return fmt.Errorf("GITHUB_ENV is not set (are you running in GitHub Actions?)")
		}

		store, cleanup, err := openTempStoreFromBackup(backupPath, pw)
		if err != nil {
			return err
		}
		defer cleanup()

		cfg, err := loadCiProjectConfig(projectRoot, profiles)
		if err != nil {
			return err
		}

		envValues, varNames, err := resolveCiEnv(store, cfg)
		if err != nil {
			return err
		}

		if githubEnv {
			if err := writeGitHubEnv(os.Getenv("GITHUB_ENV"), envValues); err != nil {
				return err
			}
		}
		if strings.TrimSpace(dotenv) != "" {
			outPath := filepath.Join(projectRoot, dotenv)
			if err := writeDotenv(outPath, envValues); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "[vibevault] Wrote %d variables to %s\n", len(envValues), dotenv)
		}

		store.LogAudit("ci_export", "ci", projectRoot, varNames)
		fmt.Fprintf(os.Stderr, "[vibevault] Exported %d env vars\n", len(envValues))
		return nil
	},
}

var ciRunCmd = &cobra.Command{
	Use:   "run -- <command> [args...]",
	Short: "Run a command with secrets injected from a backup",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectRoot, backupPath, pw, profiles, err := readCiInputs(cmd)
		if err != nil {
			return err
		}
		printVars, _ := cmd.Flags().GetBool("print-vars")

		store, cleanup, err := openTempStoreFromBackup(backupPath, pw)
		if err != nil {
			return err
		}
		defer cleanup()

		cfg, err := loadCiProjectConfig(projectRoot, profiles)
		if err != nil {
			return err
		}
		envValues, varNames, err := resolveCiEnv(store, cfg)
		if err != nil {
			return err
		}

		env := os.Environ()
		for k, v := range envValues {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}

		store.LogAudit("ci_inject", "ci", projectRoot, varNames)

		child := exec.Command(args[0], args[1:]...)
		child.Env = env
		child.Stdin = os.Stdin
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr

		if printVars {
			sort.Strings(varNames)
			fmt.Fprintf(os.Stderr, "[vibevault] Injected %d env vars: %s\n", len(varNames), strings.Join(varNames, ", "))
		} else {
			fmt.Fprintf(os.Stderr, "[vibevault] Injected %d env vars\n", len(varNames))
		}

		if err := child.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}
		return nil
	},
}

func addCiCommonFlags(cmd *cobra.Command) {
	cmd.Flags().String("backup", "", "Path to encrypted backup file (.vkb)")
	cmd.Flags().String("password-env", "VIBEVAULT_BACKUP_PASSWORD", "Environment variable containing the backup password")
	cmd.Flags().Bool("password-stdin", false, "Read backup password from stdin")
	cmd.Flags().String("project-root", "", "Project root (defaults to current working directory)")
	cmd.Flags().String("profiles", "", "Comma-separated profile names to resolve instead of vibevault.toml")

	_ = cmd.MarkFlagRequired("backup")
}

func readCiInputs(cmd *cobra.Command) (projectRoot string, backupPath string, password string, profiles []string, err error) {
	backupPath, _ = cmd.Flags().GetString("backup")
	if strings.TrimSpace(backupPath) == "" {
		return "", "", "", nil, fmt.Errorf("--backup is required")
	}

	projectRoot, _ = cmd.Flags().GetString("project-root")
	if strings.TrimSpace(projectRoot) == "" {
		projectRoot, err = os.Getwd()
		if err != nil {
			return "", "", "", nil, fmt.Errorf("get cwd: %w", err)
		}
	}
	projectRoot, err = filepath.Abs(projectRoot)
	if err != nil {
		return "", "", "", nil, fmt.Errorf("resolve project root: %w", err)
	}

	profilesFlag, _ := cmd.Flags().GetString("profiles")
	if strings.TrimSpace(profilesFlag) != "" {
		for _, p := range strings.Split(profilesFlag, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			profiles = append(profiles, p)
		}
	}

	passwordStdin, _ := cmd.Flags().GetBool("password-stdin")
	pwEnvName, _ := cmd.Flags().GetString("password-env")
	password, err = readPasswordForCI(passwordStdin, pwEnvName)
	if err != nil {
		return "", "", "", nil, err
	}

	return projectRoot, backupPath, password, profiles, nil
}

func readPasswordForCI(fromStdin bool, envName string) (string, error) {
	if fromStdin {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("read password from stdin: %w", err)
		}
		pw := strings.TrimSpace(string(b))
		if pw == "" {
			return "", fmt.Errorf("empty password from stdin")
		}
		return pw, nil
	}

	if strings.TrimSpace(envName) == "" {
		envName = "VIBEVAULT_BACKUP_PASSWORD"
	}
	pw := strings.TrimSpace(os.Getenv(envName))
	if pw == "" {
		// Fall back to interactive prompt if available
		if password, err := vault.ReadSecretFromTerminal("Enter backup password: "); err == nil && strings.TrimSpace(password) != "" {
			return password, nil
		}
		return "", fmt.Errorf("backup password not found in %s (set it or use --password-stdin)", envName)
	}
	return pw, nil
}

func openTempStoreFromBackup(backupPath string, password string) (*vault.Store, func(), error) {
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read backup file: %w", err)
	}
	payload, err := vault.DecryptBackup(data, password)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypt backup failed (wrong password?): %w", err)
	}

	tmp, err := os.CreateTemp("", "vibevault-ci-*.db")
	if err != nil {
		return nil, nil, fmt.Errorf("create temp vault db: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()

	if err := os.WriteFile(tmpPath, payload.VaultDB, 0600); err != nil {
		_ = os.Remove(tmpPath)
		return nil, nil, fmt.Errorf("write temp vault db: %w", err)
	}
	_ = secure.SetRestrictiveFilePermissions(tmpPath)

	store, err := vault.OpenStoreAt(tmpPath, payload.MasterKey)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, nil, err
	}

	// Ensure unlocked for resolution functions (CI explicitly provides backup password).
	_ = store.CreateUnlockSession(time.Hour)

	cleanup := func() {
		_ = store.Close()
		_ = os.Remove(tmpPath)
	}
	return store, cleanup, nil
}

func loadCiProjectConfig(projectRoot string, profiles []string) (*project.Config, error) {
	if len(profiles) > 0 {
		return &project.Config{
			VibeKey: project.VibeKeySection{Profiles: profiles},
		}, nil
	}
	cfg, _, err := project.LoadConfigFromDir(projectRoot)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func resolveCiEnv(store *vault.Store, cfg *project.Config) (map[string]string, []string, error) {
	envValues, err := store.ResolveProjectEnv(cfg)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for k := range envValues {
		names = append(names, k)
	}
	sort.Strings(names)
	return envValues, names, nil
}

func writeGitHubEnv(path string, env map[string]string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("open GITHUB_ENV: %w", err)
	}
	defer f.Close()

	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := env[k]
		// Mask value in GitHub logs (single-line only). For multi-line secrets,
		// do not emit ::add-mask:: because it would print plaintext lines.
		if !strings.ContainsAny(v, "\n\r") && v != "" {
			fmt.Fprintf(os.Stdout, "::add-mask::%s\n", v)
		}

		if strings.ContainsAny(v, "\n\r") {
			delim, _ := randomDelimiter()
			fmt.Fprintf(f, "%s<<%s\n%s\n%s\n", k, delim, v, delim)
			continue
		}
		fmt.Fprintf(f, "%s=%s\n", k, v)
	}
	return nil
}

func writeDotenv(path string, env map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create dotenv dir: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("write dotenv: %w", err)
	}
	defer f.Close()

	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(f, "%s=%s\n", k, env[k])
	}
	_ = secure.SetRestrictiveFilePermissions(path)
	return nil
}

func randomDelimiter() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("VIBEVAULT_%d", time.Now().UnixNano()), err
	}
	return "VIBEVAULT_" + base64.RawStdEncoding.EncodeToString(b), nil
}
