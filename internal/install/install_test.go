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

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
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
	vk, ok := servers["vibevault"]
	if !ok {
		t.Fatal("missing vibevault server entry")
	}
	vkMap := vk.(map[string]interface{})
	if vkMap["command"] != "/usr/bin/vibevault" {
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

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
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
	if _, ok := servers["vibevault"]; !ok {
		t.Fatal("vibevault server not added")
	}
}

func TestInstallJSONAt_RejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "mcp.json")

	os.WriteFile(configPath, []byte("not valid json{{{"), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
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

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
	result, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}
	if !result.Created {
		t.Fatal("expected Created=true for new file")
	}
	if !strings.Contains(content, "vibevault") {
		t.Fatal("output should contain vibevault")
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

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
	_, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}

	// Must preserve other-tool AND add vibevault
	if !strings.Contains(content, "other-tool") {
		t.Fatal("existing MCP server was clobbered")
	}
	if !strings.Contains(content, "vibevault") {
		t.Fatal("vibevault not added")
	}
}

func TestInstallContinueYAMLAt_UpsertDedup(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	// First install
	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
	InstallContinueYAMLAt(configPath, entry, false)
	// Second install (should not duplicate)
	entry = MCPServerConfig{Command: "/new/path/vibevault", Args: []string{"mcp-server"}}
	_, content, err := InstallContinueYAMLAt(configPath, entry, false)
	if err != nil {
		t.Fatalf("InstallContinueYAMLAt: %v", err)
	}

	count := strings.Count(content, "name: vibevault")
	if count != 1 {
		t.Fatalf("expected exactly 1 vibevault entry, got %d", count)
	}

	// Should use the new path
	if !strings.Contains(content, "/new/path/vibevault") {
		t.Fatal("vibevault entry not updated with new path")
	}
}

func TestInstallContinueYAMLAt_RejectsInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")

	os.WriteFile(configPath, []byte(":\n  :\n    - [invalid"), 0644)

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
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

	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server"}}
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

func TestFindClientInvalidID(t *testing.T) {
	if _, err := FindClient("not-a-client"); err == nil {
		t.Fatal("expected error for unknown client")
	}
}

func TestInstallZedSettings_DryRun(t *testing.T) {
	dir := t.TempDir()
	client := &ClientInfo{
		Name:       "Zed",
		ID:         "zed",
		ConfigPath: filepath.Join(dir, "settings.json"),
		Format:     "json-settings",
	}
	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server", "--client", "zed", "--token", "test"}}
	res, err := installZedSettings(client, entry, true, &InstallResult{})
	if err != nil {
		t.Fatalf("installZedSettings: %v", err)
	}
	if res.DryRun == "" {
		t.Fatal("expected DryRun output for Zed install")
	}
	if !strings.Contains(res.DryRun, "context_servers") {
		t.Fatal("expected context_servers in output")
	}
	if !strings.Contains(res.DryRun, "vibevault") {
		t.Fatal("expected vibevault entry in output")
	}
}

func TestInstallVSCodeMcpJSON_DryRun(t *testing.T) {
	dir := t.TempDir()
	client := &ClientInfo{
		Name:       "VS Code (Copilot Chat)",
		ID:         "copilot",
		ConfigPath: filepath.Join(dir, "mcp.json"),
		Format:     "json-servers",
	}
	entry := MCPServerConfig{Command: "/usr/bin/vibevault", Args: []string{"mcp-server", "--client", "copilot", "--token-env", "VIBEKEY_MCP_TOKEN"}, Env: map[string]string{"VIBEKEY_MCP_TOKEN": "test"}}
	res, err := installVSCodeMcpJSON(client, entry, true, &InstallResult{})
	if err != nil {
		t.Fatalf("installVSCodeMcpJSON: %v", err)
	}
	if res.DryRun == "" {
		t.Fatal("expected DryRun output for VS Code install")
	}
	if !strings.Contains(res.DryRun, `"servers"`) {
		t.Fatal("expected servers key in output")
	}
	if !strings.Contains(res.DryRun, `"type": "stdio"`) {
		t.Fatal("expected stdio type in output")
	}
	if !strings.Contains(res.DryRun, `"vibevault"`) {
		t.Fatal("expected vibevault entry in output")
	}
}

func TestTokenExtraction_JSONMcpServers(t *testing.T) {
	data := []byte(`{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server", "--client", "cursor", "--token-env", "VIBEKEY_MCP_TOKEN"],
      "env": { "VIBEKEY_MCP_TOKEN": "TOKEN123" }
    }
  }
}`)
	token, ok, err := extractTokenFromJSONServers(data, "mcpServers")
	if err != nil {
		t.Fatalf("extractTokenFromJSONServers: %v", err)
	}
	if !ok || token != "TOKEN123" {
		t.Fatalf("expected TOKEN123, got %q (ok=%v)", token, ok)
	}
}

func TestTokenExtraction_JSONServers(t *testing.T) {
	data := []byte(`{
  "servers": {
    "vibekey": {
      "type": "stdio",
      "command": "/path/to/vibekey",
      "args": ["mcp-server", "--client", "copilot", "--token-env", "VIBEKEY_MCP_TOKEN"],
      "env": { "VIBEKEY_MCP_TOKEN": "TOKEN456" }
    }
  }
}`)
	token, ok, err := extractTokenFromJSONServers(data, "servers")
	if err != nil {
		t.Fatalf("extractTokenFromJSONServers: %v", err)
	}
	if !ok || token != "TOKEN456" {
		t.Fatalf("expected TOKEN456, got %q (ok=%v)", token, ok)
	}
}

func TestTokenExtraction_ZedSettings(t *testing.T) {
	data := []byte(`{
  "context_servers": {
    "vibekey": {
      "command": {
        "path": "/path/to/vibekey",
        "args": ["mcp-server", "--client", "zed", "--token", "TOKZED"]
      },
      "settings": {}
    }
  }
}`)
	token, ok, err := extractTokenFromZedSettings(data)
	if err != nil {
		t.Fatalf("extractTokenFromZedSettings: %v", err)
	}
	if !ok || token != "TOKZED" {
		t.Fatalf("expected TOKZED, got %q (ok=%v)", token, ok)
	}
}

func TestTokenExtraction_ContinueYAML(t *testing.T) {
	data := []byte(`
mcpServers:
  - name: vibekey
    command: /path/to/vibekey
    args:
      - mcp-server
      - --client
      - continue
      - --token-env
      - VIBEKEY_MCP_TOKEN
    env:
      VIBEKEY_MCP_TOKEN: TOKYAML
`)
	token, ok, err := extractTokenFromContinueYAML(data)
	if err != nil {
		t.Fatalf("extractTokenFromContinueYAML: %v", err)
	}
	if !ok || token != "TOKYAML" {
		t.Fatalf("expected TOKYAML, got %q (ok=%v)", token, ok)
	}
}
