package vault

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DiagnosticResult represents a single diagnostic check result.
type DiagnosticResult struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // "ok", "warning", "error"
	Message string `json:"message"`
	Fix     string `json:"fix,omitempty"`
}

// DiagnosticReport holds all diagnostic results.
type DiagnosticReport struct {
	Results []DiagnosticResult `json:"results"`
}

// StatusOK returns true if all checks passed.
func (r *DiagnosticReport) StatusOK() bool {
	for _, res := range r.Results {
		if res.Status == "error" {
			return false
		}
	}
	return true
}

// RunDiagnostics performs all health checks and returns a report.
// It opens the vault via OS keyring. MCP installation checks are not
// included here to avoid import cycles; use AddResult from the cli layer.
func RunDiagnostics(projectRoot string) *DiagnosticReport {
	report := &DiagnosticReport{}

	report.checkVault()
	report.checkKeyring()
	report.checkDBIntegrity(nil)
	if projectRoot != "" {
		report.checkProjectConfig(projectRoot)
	}
	report.checkProfileReferences(nil)
	report.checkAuditChain(nil)
	report.checkPermissions()

	return report
}

// RunDiagnosticsWithStore performs diagnostics using an already-open store,
// avoiding OS keyring access. Suitable for the MCP server and tests.
func RunDiagnosticsWithStore(store *Store, projectRoot string) *DiagnosticReport {
	if store == nil {
		return RunDiagnostics(projectRoot)
	}

	report := &DiagnosticReport{}

	// Vault check using the provided store.
	secrets, _ := store.ListSecrets()
	profiles, _ := store.ListProfiles()
	report.add("Vault", "ok",
		fmt.Sprintf("opened (%d secrets, %d profiles)", len(secrets), len(profiles)), "")

	// Keyring is not checked when a store is provided directly.
	report.add("Keyring", "ok", "skipped (store provided)", "")

	report.checkDBIntegrity(store)
	if projectRoot != "" {
		report.checkProjectConfig(projectRoot)
	}
	report.checkProfileReferences(store)
	report.checkAuditChain(store)
	report.checkPermissions()

	return report
}

// AddResult allows external code to append diagnostic results (e.g., MCP checks).
func (r *DiagnosticReport) AddResult(name, status, message, fix string) {
	r.add(name, status, message, fix)
}

func (r *DiagnosticReport) add(name, status, message, fix string) {
	r.Results = append(r.Results, DiagnosticResult{
		Name:    name,
		Status:  status,
		Message: message,
		Fix:     fix,
	})
}

// --- individual checks ---

func (r *DiagnosticReport) checkVault() {
	exists, err := VaultExists()
	if err != nil {
		r.add("Vault", "error", fmt.Sprintf("check failed: %v", err), "")
		return
	}
	if !exists {
		r.add("Vault", "error", "not initialized", "vibevault init")
		return
	}

	vaultPath, err := DefaultVaultPath()
	if err != nil {
		r.add("Vault", "error", fmt.Sprintf("path error: %v", err), "")
		return
	}
	info, err := os.Stat(vaultPath)
	if err != nil {
		r.add("Vault", "error", fmt.Sprintf("stat failed: %v", err), "")
		return
	}

	store, err := OpenStore()
	if err != nil {
		r.add("Vault", "error", fmt.Sprintf("open failed: %v", err), "vibevault init")
		return
	}
	defer func() { _ = store.Close() }()

	secrets, _ := store.ListSecrets()
	profiles, _ := store.ListProfiles()
	r.add("Vault", "ok",
		fmt.Sprintf("initialized (%d secrets, %d profiles, %s)",
			len(secrets), len(profiles), humanizeBytes(info.Size())),
		"")
}

func (r *DiagnosticReport) checkKeyring() {
	_, err := GetMasterKey()
	if err != nil {
		r.add("Keyring", "error", fmt.Sprintf("access failed: %v", err), "vibevault init")
		return
	}
	r.add("Keyring", "ok", "master key accessible", "")
}

// checkDBIntegrity runs PRAGMA integrity_check. If store is nil it opens one.
func (r *DiagnosticReport) checkDBIntegrity(store *Store) {
	if store == nil {
		s, err := OpenStore()
		if err != nil {
			r.add("DB integrity", "error", fmt.Sprintf("cannot open: %v", err), "")
			return
		}
		defer func() { _ = s.Close() }()
		store = s
	}

	var result string
	if err := store.db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil {
		r.add("DB integrity", "error", fmt.Sprintf("check failed: %v", err), "")
		return
	}
	if result != "ok" {
		r.add("DB integrity", "error", fmt.Sprintf("integrity issue: %s", result), "vibevault backup && vibevault restore")
		return
	}
	r.add("DB integrity", "ok", "passed", "")
}

func (r *DiagnosticReport) checkProjectConfig(projectRoot string) {
	configPath := filepath.Join(projectRoot, "vibevault.toml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Fall back to legacy config name
		configPath = filepath.Join(projectRoot, "vibekey.toml")
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			r.add("Project", "warning", "no vibevault.toml found", "vibevault link --profiles <name>")
			return
		}
	}

	if _, err := os.ReadFile(configPath); err != nil {
		r.add("Project", "error", fmt.Sprintf("read failed: %v", err), "")
		return
	}
	r.add("Project", "ok", fmt.Sprintf("config found at %s", configPath), "")
}

// checkProfileReferences verifies each profile entry points to an existing secret.
func (r *DiagnosticReport) checkProfileReferences(store *Store) {
	if store == nil {
		s, err := OpenStore()
		if err != nil {
			return
		}
		defer func() { _ = s.Close() }()
		store = s
	}

	profiles, err := store.ListProfiles()
	if err != nil {
		return
	}

	var warnings []string
	for _, p := range profiles {
		full, err := store.GetProfile(p.Name)
		if err != nil {
			continue
		}
		for _, e := range full.Entries {
			exists, _ := store.SecretExists(e.SecretName)
			if !exists {
				warnings = append(warnings, fmt.Sprintf("profile %q references missing secret %q", p.Name, e.SecretName))
			}
		}
	}

	if len(warnings) > 0 {
		r.add("Secrets", "warning", strings.Join(warnings, "; "), "vibevault set <missing_secret>")
	} else {
		r.add("Secrets", "ok", "all profile references valid", "")
	}
}

// checkAuditChain verifies the HMAC chain of the audit log.
func (r *DiagnosticReport) checkAuditChain(store *Store) {
	if store == nil {
		s, err := OpenStore()
		if err != nil {
			return
		}
		defer func() { _ = s.Close() }()
		store = s
	}

	valid, _, verifyErr := store.VerifyAuditChain()
	if verifyErr != nil {
		if verifyErr == sql.ErrNoRows {
			r.add("Audit chain", "ok", "no entries yet", "")
			return
		}
		r.add("Audit chain", "error", fmt.Sprintf("verification failed: %v", verifyErr), "")
		return
	}

	entries, _ := store.GetAuditLog(0)
	if valid {
		r.add("Audit chain", "ok", fmt.Sprintf("%d entries, chain intact", len(entries)), "")
	} else {
		r.add("Audit chain", "error", "chain integrity compromised", "")
	}
}

func (r *DiagnosticReport) checkPermissions() {
	vaultDir, err := DefaultVaultDir()
	if err != nil {
		return
	}
	info, err := os.Stat(vaultDir)
	if err != nil {
		r.add("Permissions", "error", fmt.Sprintf("vault dir stat failed: %v", err), "")
		return
	}

	if runtime.GOOS != "windows" {
		perm := info.Mode().Perm()
		if perm&0077 != 0 {
			r.add("Permissions", "warning",
				fmt.Sprintf("vault dir has permissive mode %o (expected 0700)", perm),
				fmt.Sprintf("chmod 0700 %s", vaultDir))
			return
		}
	}
	r.add("Permissions", "ok", "vault directory permissions correct", "")
}

func humanizeBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d bytes", b)
	}
	return fmt.Sprintf("%dKB", b/1024)
}
