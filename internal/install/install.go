package install

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/Mercury0226/vibekey/internal/secure"
	"github.com/Mercury0226/vibekey/internal/vault"
	"gopkg.in/yaml.v3"
)

// ClientInfo describes an AI coding client's MCP configuration.
type ClientInfo struct {
	Name       string // display name
	ID         string // command-line identifier
	ConfigPath string // absolute path to MCP config file
	Format     string // "json-mcpServers" or "yaml" or "json-settings"
	DocURL     string // documentation link
}

// MCPServerConfig is the JSON structure for a single MCP server entry.
type MCPServerConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// GetVibeKeyBinary returns the absolute path of the vibekey binary.
func GetVibeKeyBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("get executable path: %w", err)
	}
	return filepath.Abs(exe)
}

// SupportedClients returns all supported AI coding tool clients.
func SupportedClients() []ClientInfo {
	home, _ := os.UserHomeDir()

	clients := []ClientInfo{
		{
			Name:   "Cursor",
			ID:     "cursor",
			Format: "json-mcpServers",
			DocURL: "https://docs.cursor.com/context/model-context-protocol",
		},
		{
			Name:   "Claude Code",
			ID:     "claude-code",
			Format: "json-mcpServers",
			DocURL: "https://docs.claude.com/en/docs/claude-code/mcp",
		},
		{
			Name:   "Continue",
			ID:     "continue",
			Format: "yaml",
			DocURL: "https://docs.continue.dev/customize/deep-dives/mcp",
		},
		{
			Name:   "Cline",
			ID:     "cline",
			Format: "json-mcpServers",
			DocURL: "https://docs.cline.bot/mcp/overview",
		},
		{
			Name:   "Windsurf",
			ID:     "windsurf",
			Format: "json-mcpServers",
			DocURL: "https://docs.codeium.com/windsurf/mcp",
		},
		{
			Name:   "Zed",
			ID:     "zed",
			Format: "json-settings",
			DocURL: "https://zed.dev/docs/ai/mcp",
		},
	}

	for i := range clients {
		clients[i].ConfigPath = resolveConfigPath(home, clients[i].ID)
	}

	return clients
}

// FindClient finds a client by its ID.
func FindClient(id string) (*ClientInfo, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, c := range SupportedClients() {
		if c.ID == id {
			return &c, nil
		}
	}
	var names []string
	for _, c := range SupportedClients() {
		names = append(names, c.ID)
	}
	return nil, fmt.Errorf("unknown client %q\n\nSupported: %s", id, strings.Join(names, ", "))
}

func resolveConfigPath(home, clientID string) string {
	switch clientID {
	case "cursor":
		return filepath.Join(home, ".cursor", "mcp.json")
	case "claude-code":
		return filepath.Join(home, ".claude", "mcp.json")
	case "continue":
		return filepath.Join(home, ".continue", "config.yaml")
	case "cline":
		return filepath.Join(vscodeDir(home), "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json")
	case "windsurf":
		return filepath.Join(home, ".codeium", "windsurf", "mcp_config.json")
	case "zed":
		return filepath.Join(home, ".config", "zed", "settings.json")
	}
	return ""
}

func vscodeDir(home string) string {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "Code", "User")
		}
		return filepath.Join(home, "AppData", "Roaming", "Code", "User")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Code", "User")
	default:
		return filepath.Join(home, ".config", "Code", "User")
	}
}

// InstallResult holds the result of an install operation.
type InstallResult struct {
	Client     string
	ConfigPath string
	Created    bool   // true if new file created, false if updated
	DryRun     string // non-empty if dry run
}

// Install configures the MCP server in the given AI client.
func Install(clientID string, dryRun bool) (*InstallResult, error) {
	client, err := FindClient(clientID)
	if err != nil {
		return nil, err
	}

	vibekeyBin, err := GetVibeKeyBinary()
	if err != nil {
		return nil, err
	}

	result := &InstallResult{
		Client:     client.Name,
		ConfigPath: client.ConfigPath,
	}

	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	if !dryRun {
		store, err := vault.OpenStore()
		if err != nil {
			return nil, err
		}
		defer store.Close()

		if err := store.UpsertMcpClient(client.ID, vault.HashToken(token)); err != nil {
			return nil, err
		}
	}

	useEnv := client.Format != "json-settings"
	serverEntry := buildMcpServerConfig(vibekeyBin, client.ID, token, useEnv)

	switch client.Format {
	case "json-mcpServers":
		return installJSONMcpServers(client, serverEntry, dryRun, result)
	case "json-settings":
		return installZedSettings(client, serverEntry, dryRun, result)
	case "yaml":
		return installContinueYAML(client, serverEntry, dryRun, result)
	default:
		return nil, fmt.Errorf("unsupported config format: %s", client.Format)
	}
}

// --- testable path-override variants ---

// InstallJSONAt is the core JSON installer, testable with an explicit path.
func InstallJSONAt(configPath string, serverEntry MCPServerConfig, dryRun bool) (*InstallResult, string, error) {
	result := &InstallResult{ConfigPath: configPath}

	var config map[string]interface{}
	data, err := os.ReadFile(configPath)
	if err == nil {
		if jsonErr := json.Unmarshal(data, &config); jsonErr != nil {
			return nil, "", fmt.Errorf("existing config at %s is not valid JSON: %w\nPlease fix or remove it before running vibekey install", configPath, jsonErr)
		}
	} else {
		config = make(map[string]interface{})
		result.Created = true
	}

	servers, ok := config["mcpServers"].(map[string]interface{})
	if !ok {
		servers = make(map[string]interface{})
	}
	servers["vibekey"] = serverEntry
	config["mcpServers"] = servers

	output, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("marshal config: %w", err)
	}

	if dryRun {
		result.DryRun = string(output)
		return result, string(output), nil
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return nil, "", fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(configPath, output, 0600); err != nil {
		return nil, "", fmt.Errorf("write config: %w", err)
	}
	if err := tightenPermissions(configPath); err != nil {
		return nil, "", fmt.Errorf("set permissions: %w", err)
	}
	return result, string(output), nil
}

// InstallContinueYAMLAt is the core Continue YAML installer, testable with an explicit path.
// It properly parses the existing config.yaml, upserts the vibekey entry in the
// mcpServers list (avoiding duplicate keys), and writes the result back.
func InstallContinueYAMLAt(configPath string, serverEntry MCPServerConfig, dryRun bool) (*InstallResult, string, error) {
	result := &InstallResult{ConfigPath: configPath}

	// Read or initialize
	var root yaml.Node
	data, readErr := os.ReadFile(configPath)
	if readErr == nil && len(data) > 0 {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return nil, "", fmt.Errorf("existing config at %s is not valid YAML: %w\nPlease fix or remove it before running vibekey install", configPath, err)
		}
	}

	// If the file was empty or didn't parse into a document, bootstrap a mapping
	if root.Kind == 0 {
		root = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{
			{Kind: yaml.MappingNode},
		}}
	}

	mapping := root.Content[0] // the top-level mapping

	// Find or create the mcpServers key
	var mcpServersNode *yaml.Node
	for i := 0; i < len(mapping.Content)-1; i += 2 {
		if mapping.Content[i].Value == "mcpServers" {
			mcpServersNode = mapping.Content[i+1]
			break
		}
	}
	if mcpServersNode == nil {
		keyNode := &yaml.Node{Kind: yaml.ScalarNode, Value: "mcpServers"}
		valNode := &yaml.Node{Kind: yaml.SequenceNode}
		mapping.Content = append(mapping.Content, keyNode, valNode)
		mcpServersNode = valNode
	}

	// Upsert: remove any existing vibekey entry
	var filtered []*yaml.Node
	for _, item := range mcpServersNode.Content {
		if item.Kind == yaml.MappingNode {
			isVibeKey := false
			for j := 0; j < len(item.Content)-1; j += 2 {
				if item.Content[j].Value == "name" && item.Content[j+1].Value == "vibekey" {
					isVibeKey = true
					break
				}
			}
			if isVibeKey {
				continue
			}
		}
		filtered = append(filtered, item)
	}

	// Build vibekey entry node
	vibekeyEntry := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "name"},
		{Kind: yaml.ScalarNode, Value: "vibekey"},
		{Kind: yaml.ScalarNode, Value: "command"},
		{Kind: yaml.ScalarNode, Value: serverEntry.Command},
		{Kind: yaml.ScalarNode, Value: "args"},
		{Kind: yaml.SequenceNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "mcp-server"},
		}},
	}}
	if len(serverEntry.Args) > 0 {
		vibekeyEntry.Content[9].Content = nil
		for _, arg := range serverEntry.Args {
			vibekeyEntry.Content[9].Content = append(vibekeyEntry.Content[9].Content, &yaml.Node{
				Kind:  yaml.ScalarNode,
				Value: arg,
			})
		}
	}
	if len(serverEntry.Env) > 0 {
		vibekeyEntry.Content = append(vibekeyEntry.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "env"},
			mapToYAMLNode(serverEntry.Env),
		)
	}
	filtered = append(filtered, vibekeyEntry)
	mcpServersNode.Content = filtered

	out, err := yaml.Marshal(&root)
	if err != nil {
		return nil, "", fmt.Errorf("marshal YAML: %w", err)
	}

	if dryRun {
		result.DryRun = string(out)
		return result, string(out), nil
	}

	if readErr != nil {
		result.Created = true
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return nil, "", fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(configPath, out, 0600); err != nil {
		return nil, "", fmt.Errorf("write config: %w", err)
	}
	if err := tightenPermissions(configPath); err != nil {
		return nil, "", fmt.Errorf("set permissions: %w", err)
	}
	return result, string(out), nil
}

// --- wrappers that delegate to the testable core ---

func installJSONMcpServers(client *ClientInfo, serverEntry MCPServerConfig, dryRun bool, result *InstallResult) (*InstallResult, error) {
	r, _, err := InstallJSONAt(client.ConfigPath, serverEntry, dryRun)
	if err != nil {
		return nil, err
	}
	r.Client = client.Name
	return r, nil
}

func installZedSettings(client *ClientInfo, serverEntry MCPServerConfig, dryRun bool, result *InstallResult) (*InstallResult, error) {
	res := &InstallResult{Client: client.Name, ConfigPath: client.ConfigPath}

	var config map[string]interface{}
	data, err := os.ReadFile(client.ConfigPath)
	if err == nil {
		if jsonErr := json.Unmarshal(data, &config); jsonErr != nil {
			return nil, fmt.Errorf("existing config at %s is not valid JSON: %w\nPlease fix or remove it before running vibekey install", client.ConfigPath, jsonErr)
		}
	} else {
		config = make(map[string]interface{})
		res.Created = true
	}

	contextServers, ok := config["context_servers"].(map[string]interface{})
	if !ok {
		contextServers = make(map[string]interface{})
	}
	contextServers["vibekey"] = map[string]interface{}{
		"command":  map[string]interface{}{"path": serverEntry.Command, "args": serverEntry.Args},
		"settings": map[string]interface{}{},
	}
	config["context_servers"] = contextServers

	output, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	if dryRun {
		res.DryRun = string(output)
		return res, nil
	}

	if err := os.MkdirAll(filepath.Dir(client.ConfigPath), 0755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(client.ConfigPath, output, 0600); err != nil {
		return nil, fmt.Errorf("write config: %w", err)
	}
	if err := tightenPermissions(client.ConfigPath); err != nil {
		return nil, fmt.Errorf("set permissions: %w", err)
	}
	return res, nil
}

func installContinueYAML(client *ClientInfo, serverEntry MCPServerConfig, dryRun bool, result *InstallResult) (*InstallResult, error) {
	r, _, err := InstallContinueYAMLAt(client.ConfigPath, serverEntry, dryRun)
	if err != nil {
		return nil, err
	}
	r.Client = client.Name
	return r, nil
}

func buildMcpServerConfig(vibekeyBin, clientID, token string, useEnv bool) MCPServerConfig {
	args := []string{"mcp-server", "--client", clientID}
	env := map[string]string{}
	if useEnv {
		envVar := "VIBEKEY_MCP_TOKEN"
		args = append(args, "--token-env", envVar)
		env[envVar] = token
	} else {
		args = append(args, "--token", token)
	}
	return MCPServerConfig{
		Command: vibekeyBin,
		Args:    args,
		Env:     env,
	}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func mapToYAMLNode(m map[string]string) *yaml.Node {
	node := &yaml.Node{Kind: yaml.MappingNode}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		node.Content = append(node.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: k},
			&yaml.Node{Kind: yaml.ScalarNode, Value: m[k]},
		)
	}
	return node
}

func tightenPermissions(path string) error {
	if err := secure.SetRestrictiveFilePermissions(path); err != nil {
		if runtime.GOOS == "windows" {
			return nil
		}
		return err
	}
	return nil
}
