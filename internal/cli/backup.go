package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func init() {
	rootCmd.AddCommand(backupCmd)
	rootCmd.AddCommand(restoreCmd)
	backupCmd.Flags().StringP("output", "o", "", "Output file path")
	backupCmd.Flags().String("password-env", "", "Read backup password from environment variable (non-interactive)")
	backupCmd.Flags().Bool("password-stdin", false, "Read backup password from stdin (non-interactive)")

	restoreCmd.Flags().StringP("file", "f", "", "Backup file path (alternative to positional argument)")
	restoreCmd.Flags().Bool("force", false, "Overwrite existing vault without prompting")
	restoreCmd.Flags().String("password-env", "", "Read backup password from environment variable (non-interactive)")
	restoreCmd.Flags().Bool("password-stdin", false, "Read backup password from stdin (non-interactive)")
}

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Export an encrypted vault backup",
	Long:  "Creates an encrypted backup of the vault database and master key, protected by a password you choose.",
	RunE:  runBackup,
}

var restoreCmd = &cobra.Command{
	Use:   "restore [backup-file]",
	Short: "Restore vault from an encrypted backup",
	Long:  "Restores the vault from a backup file. WARNING: overwrites current vault and master key.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runRestore,
}

func runBackup(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")
	if output == "" {
		output = fmt.Sprintf("vibevault-backup-%s.vkb", time.Now().Format("20060102-150405"))
	}

	masterKey, err := vault.GetMasterKey()
	if err != nil {
		return fmt.Errorf("get master key: %w\n\nHave you run 'vibevault init'?", err)
	}

	store, err := openStore()
	if err != nil {
		return err
	}
	secretCount := 0
	profileCount := 0
	if s, e := store.ListSecrets(); e == nil {
		secretCount = len(s)
	}
	if p, e := store.ListProfiles(); e == nil {
		profileCount = len(p)
	}
	vaultPath, err := vault.DefaultVaultPath()
	if err != nil {
		_ = store.Close()
		return err
	}
	_ = store.Close()
	dbData, err := os.ReadFile(vaultPath)
	if err != nil {
		return fmt.Errorf("read vault database: %w", err)
	}

	pw, fromUser, err := readBackupPassword(cmd)
	if err != nil {
		return err
	}
	if fromUser && term.IsTerminal(int(os.Stdin.Fd())) {
		confirm, err := vault.ReadSecretFromTerminal("Confirm backup password: ")
		if err != nil {
			return err
		}
		if pw != confirm {
			return fmt.Errorf("passwords do not match")
		}
	}

	payload := vault.BackupPayload{
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		MasterKey: masterKey,
		VaultDB:   dbData,
	}
	encrypted, err := vault.EncryptBackup(payload, pw)
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, encrypted, 0600); err != nil {
		return fmt.Errorf("write backup: %w", err)
	}
	abs, _ := filepath.Abs(output)
	fmt.Printf("Backup created: %s\n", abs)
	fmt.Printf("  Secrets:  %d\n", secretCount)
	fmt.Printf("  Profiles: %d\n", profileCount)
	fmt.Println()
	fmt.Println("Store this file safely. You will need the password to restore.")
	return nil
}

func runRestore(cmd *cobra.Command, args []string) error {
	backupFile, _ := cmd.Flags().GetString("file")
	if backupFile == "" && len(args) > 0 {
		backupFile = args[0]
	}
	if strings.TrimSpace(backupFile) == "" {
		return fmt.Errorf("backup file is required\n\nUsage: vibevault restore <backup-file>\n   or: vibevault restore --file <backup-file>")
	}

	force, _ := cmd.Flags().GetBool("force")

	exists, err := vault.VaultExists()
	if err != nil {
		return err
	}
	if exists {
		if !force {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return fmt.Errorf("a vault already exists; refusing to overwrite in non-interactive mode\n\nRe-run with --force to proceed")
			}
			fmt.Println("WARNING: A vault already exists. Restoring will OVERWRITE it.")
			fmt.Print("Continue? [y/N] ")
			var answer string
			fmt.Scanln(&answer)
			if answer != "y" && answer != "Y" && answer != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}
	}

	data, err := os.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("read backup file: %w", err)
	}

	pw, _, err := readBackupPassword(cmd)
	if err != nil {
		return err
	}
	backup, err := vault.DecryptBackup(data, pw)
	if err != nil {
		return fmt.Errorf("decrypt failed (wrong password?): %w", err)
	}

	if err := vault.StoreMasterKey(backup.MasterKey); err != nil {
		return fmt.Errorf("restore master key: %w", err)
	}
	vaultPath, err := vault.DefaultVaultPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(vaultPath), 0700); err != nil {
		return fmt.Errorf("create vault dir: %w", err)
	}
	if len(backup.VaultDB) > 0 {
		if err := os.WriteFile(vaultPath, backup.VaultDB, 0600); err != nil {
			return fmt.Errorf("restore vault db: %w", err)
		}
	}
	fmt.Println("Vault restored successfully!")
	fmt.Printf("  From:    %s\n", backupFile)
	fmt.Printf("  Created: %s\n", backup.CreatedAt)
	fmt.Println()
	fmt.Println("Master key restored to OS keyring. Run 'vibevault status' to verify.")
	return nil
}

func readBackupPassword(cmd *cobra.Command) (password string, fromUser bool, err error) {
	useStdin, _ := cmd.Flags().GetBool("password-stdin")
	if useStdin {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", false, fmt.Errorf("read password from stdin: %w", err)
		}
		pw := strings.TrimSpace(string(b))
		if pw == "" {
			return "", false, fmt.Errorf("empty password from stdin")
		}
		return pw, false, nil
	}

	envName, _ := cmd.Flags().GetString("password-env")
	if strings.TrimSpace(envName) != "" {
		pw := strings.TrimSpace(os.Getenv(envName))
		if pw == "" {
			return "", false, fmt.Errorf("password env %s is set but empty", envName)
		}
		return pw, false, nil
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", false, fmt.Errorf("non-interactive mode: use --password-env or --password-stdin")
	}
	pw, err := vault.ReadSecretFromTerminal("Enter backup password: ")
	if err != nil {
		return "", false, err
	}
	if strings.TrimSpace(pw) == "" {
		return "", false, fmt.Errorf("password is required")
	}
	return pw, true, nil
}
