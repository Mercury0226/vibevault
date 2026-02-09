package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Mercury0226/vibevault/internal/install"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(doctorCmd)
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose vault health, MCP installations, and project configuration",
	Long: `Runs a comprehensive set of diagnostic checks:

  - Vault existence and accessibility
  - OS keyring access
  - Database integrity (PRAGMA integrity_check)
  - MCP server installation status for all supported AI tools
  - Project vibevault.toml validity
  - Profile references to secrets
  - Audit log HMAC chain integrity
  - File permissions

Use this to troubleshoot issues or verify your setup is correct.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := os.Getwd()

		fmt.Println("VibeVault Doctor")
		fmt.Println("================")
		fmt.Println()

		report := vault.RunDiagnostics(dir)

		// Add MCP installation checks (done here to avoid import cycles)
		addMCPChecks(report)

		hasIssues := false
		for _, r := range report.Results {
			icon := "OK"
			switch r.Status {
			case "ok":
				icon = "OK"
			case "warning":
				icon = "WARN"
				hasIssues = true
			case "error":
				icon = "FAIL"
				hasIssues = true
			}

			fmt.Printf("  %-20s %s  %s\n", r.Name+":", icon, r.Message)
			if r.Fix != "" && r.Status != "ok" {
				fmt.Printf("  %-20s      Fix: %s\n", "", r.Fix)
			}
		}

		fmt.Println()
		if hasIssues {
			fmt.Println("Some issues were found. See fix suggestions above.")
		} else {
			fmt.Println("All checks passed! Your VibeVault setup is healthy.")
		}

		return nil
	},
}

// addMCPChecks appends MCP installation diagnostics to the report.
func addMCPChecks(report *vault.DiagnosticReport) {
	clients := install.SupportedClients()
	for _, c := range clients {
		if c.ConfigPath == "" {
			continue
		}
		data, err := os.ReadFile(c.ConfigPath)
		if err != nil {
			report.AddResult(fmt.Sprintf("MCP: %s", c.Name), "warning",
				"not installed",
				fmt.Sprintf("vibevault install %s", c.ID))
			continue
		}
		if hasServerEntry(data, c.Format) {
			report.AddResult(fmt.Sprintf("MCP: %s", c.Name), "ok", "installed", "")
		} else {
			report.AddResult(fmt.Sprintf("MCP: %s", c.Name), "warning",
				"config exists but vibevault entry not found",
				fmt.Sprintf("vibevault install %s", c.ID))
		}
	}
}

func hasServerEntry(data []byte, format string) bool {
	switch format {
	case "json-mcpServers":
		var config map[string]interface{}
		if json.Unmarshal(data, &config) != nil {
			return false
		}
		servers, ok := config["mcpServers"].(map[string]interface{})
		if !ok {
			return false
		}
		_, exists := servers["vibevault"]
		if !exists {
			_, exists = servers["vibekey"] // backward compat
		}
		return exists
	case "json-settings":
		var config map[string]interface{}
		if json.Unmarshal(data, &config) != nil {
			return false
		}
		servers, ok := config["context_servers"].(map[string]interface{})
		if !ok {
			return false
		}
		_, exists := servers["vibevault"]
		if !exists {
			_, exists = servers["vibekey"] // backward compat
		}
		return exists
	case "yaml":
		return strings.Contains(string(data), "vibevault") || strings.Contains(string(data), "vibekey")
	}
	return false
}
