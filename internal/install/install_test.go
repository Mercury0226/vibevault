package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallJSONAt_NewFile(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mcp.json")

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	result, content, err := InstallJSONAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallJSONAt: %v", err)
	}
	if !result.Created {
		t.Fatal("expected Created=true for new file")
	}

	// Verify JSON structure
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	servers, ok := parsed["mcpServers"].(map[string]interface{})
	if !ok {
		t.Fatal("missing mcpServers key")
	}
	vk, ok := servers["vibekey"]
	if !ok {
		t.Fatal("missing vibekey server entry")
	}
	vkMap := vk.(map[string]interface{})
	if vkMap["command"] != "/usr/bin/vibekey" {
		t.Fatalf("unexpected command: %v", vkMap["command"])
	}
}

func TestInstallJSONAt_MergeExisting(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mcp.json")

	// Write existing config with another server
	existing := `{
  "mcpServers": {
    "other-server": {
      "command": "other",
      "args": ["run"]
    }
  }
}`
	os.WriteFile(configPath, []byte(existing), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	result, content, err := InstallJSONAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallJSONAt: %v", err)
	}
	if result.Created {
		t.Fatal("expected Created=false for existing file")
	}

	// Verify both servers exist
	var parsed map[string]interface{}
	json.Unmarshal([]byte(content), &parsed)
	servers := parsed["mcpServers"].(map[string]interface{})
	if _, ok := servers["other-server"]; !ok {
		t.Fatal("existing server was clobbered")
	}
	if _, ok := servers["vibekey"]; !ok {
		t.Fatal("vibekey server not added")
	}
}

func TestInstallJSONAt_RejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mcp.json")

	os.WriteFile(configPath, []byte("not valid json{{{"), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	_, _, err := InstallJSONAt(configPath, entry, false)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if !strings.Contains(err.Error(), "not valid JSON") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInstallContinueYAMLAt_NewFile(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	result, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}
	if !result.Created {
		t.Fatal("expected Created=true for new file")
	}
	if !strings.Contains(content, "vibekey") {
		t.Fatal("output should contain vibekey")
	}
	if !strings.Contains(content, "mcp-server") {
		t.Fatal("output should contain mcp-server arg")
	}
}

func TestInstallContinueYAMLAt_MergeExisting(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	// Write existing config with another MCP server
	existing := `models:
  - title: GPT-4
    provider: openai
mcpServers:
  - name: other-tool
    command: other
    args:
      - run
`
	os.WriteFile(configPath, []byte(existing), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	_, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}

	// Must preserve other-tool AND add vibekey
	if !strings.Contains(content, "other-tool") {
		t.Fatal("existing MCP server was clobbered")
	}
	if !strings.Contains(content, "vibekey") {
		t.Fatal("vibekey not added")
	}
}

func TestInstallContinueYAMLAt_UpsertDedup(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	// First install
	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	InstallContinueYAMLAt(configPath, entry, false)
	// Second install (should not duplicate)
	entry = MCPServerConfig{Command: "/new/path/vibekey", Args: []string{"mcp-server"}}
	_, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}

	count := strings.Count(content, "name: vibekey")
	if count != 1 {
		t.Fatalf("expected exactly 1 vibekey entry, got %d", count)
	}

	// Should use the new path
	if !strings.Contains(content, "/new/path/vibekey") {
		t.Fatal("vibekey entry not updated with new path")
	}
}

func TestInstallContinueYAMLAt_RejectsInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	os.WriteFile(configPath, []byte(":\n  :\n    - [invalid"), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	_, _, err := InstallContinueYAMLAt(configPath, entry, false)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
	if !strings.Contains(err.Error(), "not valid YAML") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInstallJSONAt_DryRun(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mcp.json")

	entry := MCPServerConfig{Command: "/usr/bin/vibekey", Args: []string{"mcp-server"}}
	result, _, err := InstallJSONAt(configPath, entry, true)
	if err != nil {
		t.Fatalf("InstallJSONAt dry run: %v", err)
	}
	if result.DryRun == "" {
		t.Fatal("expected non-empty DryRun output")
	}

	// File should NOT exist
	if _, err := os.Stat(configPath); err == nil {
		t.Fatal("dry run should not create file")
	}
}
