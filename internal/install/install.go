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

	"github.com/Mercury0226/vibevault/internal/secure"
	"github.com/Mercury0226/vibevault/internal/vault"
	"gopkg.in/yaml.v3"
)

// ClientInfo describes an AI coding client's MCP configuration.
type ClientInfo struct {
	Name       string // display name
	ID         string // command-line identifier
	ConfigPath string // absolute path to MCP config file
	Format     string // "json-mcpServers" or "yaml" or "json-settings" or "json-servers"
	DocURL     string // documentation link
}

// MCPServerConfig is the JSON structure for a single MCP server entry.
type MCPServerConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// GetBinary returns the absolute path of the vibevault (or vibekey) binary.
func GetBinary() (string, error) {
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
			Name:   "VS Code (Copilot Chat)",
			ID:     "copilot",
			Format: "json-servers",
			DocURL: "https://aka.ms/vscode-add-mcp",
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
	case "copilot":
		return filepath.Join(vscodeDir(home), "mcp.json")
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
	// TokenSource indicates how the token used for this install was chosen:
	// "existing" (reused from config), "generated" (new), "rotated" (replaced existing).
	TokenSource string
	// TokenStored is true if this run stored/updated the token hash in the vault.
	// Note: in dry-run mode this is only true if ActivateToken was requested.
	TokenStored bool
}

// InstallOptions configures install behavior.
type InstallOptions struct {
	DryRun        bool
	RotateToken   bool
	ActivateToken bool // when DryRun=true, also store the token hash in the vault
}

// Install configures the MCP server in the given AI client.
// It is kept for backward compatibility; prefer InstallWithOptions.
func Install(clientID string, dryRun bool) (*InstallResult, error) {
	return InstallWithOptions(clientID, InstallOptions{DryRun: dryRun})
}

// InstallWithOptions configures the MCP server in the given AI client.
func InstallWithOptions(clientID string, opts InstallOptions) (*InstallResult, error) {
	client, err := FindClient(clientID)
	if err != nil {
		return nil, err
	}

	binaryPath, err := GetBinary()
	if err != nil {
		return nil, err
	}

	// Determine which MCP client token to use.
	//  - Default: reuse token already present in the config file (safe re-run).
	//  - --rotate-token: always generate a fresh token.
	//  - First install (no existing token): generate a fresh token.
	existingToken, hasExisting, _ := loadExistingToken(client)

	var token, tokenSource string
	switch {
	case opts.RotateToken:
		token, err = generateToken()
		if err != nil {
			return nil, err
		}
		if hasExisting {
			tokenSource = "rotated"
		} else {
			tokenSource = "generated"
		}
	case hasExisting:
		token = existingToken
		tokenSource = "existing"
	default:
		token, err = generateToken()
		if err != nil {
			return nil, err
		}
		tokenSource = "generated"
	}

	// Register the token hash in the vault so the MCP server can validate it.
	// In dry-run mode we only do this when --activate-token is set.
	tokenStored := !opts.DryRun || opts.ActivateToken
	if tokenStored {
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
	serverEntry := buildMcpServerConfig(binaryPath, client.ID, token, useEnv)

	var res *InstallResult
	var err2 error

	switch client.Format {
	case "json-mcpServers":
		res, err2 = installJSONMcpServers(client, serverEntry, opts.DryRun, &InstallResult{})
	case "json-servers":
		res, err2 = installVSCodeMcpJSON(client, serverEntry, opts.DryRun, &InstallResult{})
	case "json-settings":
		res, err2 = installZedSettings(client, serverEntry, opts.DryRun, &InstallResult{})
	case "yaml":
		res, err2 = installContinueYAML(client, serverEntry, opts.DryRun, &InstallResult{})
	default:
		return nil, fmt.Errorf("unsupported config format: %s", client.Format)
	}
	if err2 != nil {
		return nil, err2
	}
	res.TokenSource = tokenSource
	res.TokenStored = tokenStored
	return res, nil
}

// --- testable path-override variants ---

// InstallJSONAt is the core JSON installer, testable with an explicit path.
func InstallJSONAt(configPath string, serverEntry MCPServerConfig, dryRun bool) (*InstallResult, string, error) {
	result := &InstallResult{ConfigPath: configPath}

	var config map[string]interface{}
	data, err := os.ReadFile(configPath)
	if err == nil {
		if jsonErr := json.Unmarshal(data, &config); jsonErr != nil {
			return nil, "", fmt.Errorf("existing config at %s is not valid JSON: %w\nPlease fix or remove it before running vibevault install", configPath, jsonErr)
		}
	} else {
		config = make(map[string]interface{})
		result.Created = true
	}

	servers, ok := config["mcpServers"].(map[string]interface{})
	if !ok {
		servers = make(map[string]interface{})
	}
	// Remove legacy "vibekey" entry if present to avoid duplicates.
	delete(servers, "vibekey")
	servers["vibevault"] = serverEntry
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
// It properly parses the existing config.yaml, upserts the vibevault entry in the
// mcpServers list (avoiding duplicate keys), and writes the result back.
func InstallContinueYAMLAt(configPath string, serverEntry MCPServerConfig, dryRun bool) (*InstallResult, string, error) {
	result := &InstallResult{ConfigPath: configPath}

	// Read or initialize
	var root yaml.Node
	data, readErr := os.ReadFile(configPath)
	if readErr == nil && len(data) > 0 {
		if err := yaml.Unmarshal(data, &root); err != nil {
			return nil, "", fmt.Errorf("existing config at %s is not valid YAML: %w\nPlease fix or remove it before running vibevault install", configPath, err)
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

	// Upsert: remove any existing vibevault/vibekey entry
	var filtered []*yaml.Node
	for _, item := range mcpServersNode.Content {
		if item.Kind == yaml.MappingNode {
			isOurs := false
			for j := 0; j < len(item.Content)-1; j += 2 {
				if item.Content[j].Value == "name" && (item.Content[j+1].Value == "vibevault" || item.Content[j+1].Value == "vibekey") {
					isOurs = true
					break
				}
			}
			if isOurs {
				continue
			}
		}
		filtered = append(filtered, item)
	}

	// Build vibevault entry node
	serverNode := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "name"},
		{Kind: yaml.ScalarNode, Value: "vibevault"},
		{Kind: yaml.ScalarNode, Value: "command"},
		{Kind: yaml.ScalarNode, Value: serverEntry.Command},
		{Kind: yaml.ScalarNode, Value: "args"},
		{Kind: yaml.SequenceNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "mcp-server"},
		}},
	}}
	if len(serverEntry.Args) > 0 {
		// Find the "args" sequence node by field name instead of hard-coded index
		for i := 0; i < len(serverNode.Content)-1; i += 2 {
			if serverNode.Content[i].Value == "args" {
				argsNode := serverNode.Content[i+1]
				argsNode.Content = nil
				for _, arg := range serverEntry.Args {
					argsNode.Content = append(argsNode.Content, &yaml.Node{
						Kind:  yaml.ScalarNode,
						Value: arg,
					})
				}
				break
			}
		}
	}
	if len(serverEntry.Env) > 0 {
		serverNode.Content = append(serverNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "env"},
			mapToYAMLNode(serverEntry.Env),
		)
	}
	filtered = append(filtered, serverNode)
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

func installVSCodeMcpJSON(client *ClientInfo, serverEntry MCPServerConfig, dryRun bool, result *InstallResult) (*InstallResult, error) {
	res := &InstallResult{Client: client.Name, ConfigPath: client.ConfigPath}

	var config map[string]interface{}
	data, err := os.ReadFile(client.ConfigPath)
	if err == nil {
		if jsonErr := json.Unmarshal(data, &config); jsonErr != nil {
			return nil, fmt.Errorf("existing config at %s is not valid JSON: %w\nPlease fix or remove it before running vibevault install", client.ConfigPath, jsonErr)
		}
	} else {
		config = make(map[string]interface{})
		res.Created = true
	}

	servers, ok := config["servers"].(map[string]interface{})
	if !ok {
		servers = make(map[string]interface{})
	}
	delete(servers, "vibekey") // remove legacy entry
	servers["vibevault"] = map[string]interface{}{
		"type":    "stdio",
		"command": serverEntry.Command,
		"args":    serverEntry.Args,
		"env":     serverEntry.Env,
	}
	config["servers"] = servers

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

func installZedSettings(client *ClientInfo, serverEntry MCPServerConfig, dryRun bool, result *InstallResult) (*InstallResult, error) {
	res := &InstallResult{Client: client.Name, ConfigPath: client.ConfigPath}

	var config map[string]interface{}
	data, err := os.ReadFile(client.ConfigPath)
	if err == nil {
		if jsonErr := json.Unmarshal(data, &config); jsonErr != nil {
			return nil, fmt.Errorf("existing config at %s is not valid JSON: %w\nPlease fix or remove it before running vibevault install", client.ConfigPath, jsonErr)
		}
	} else {
		config = make(map[string]interface{})
		res.Created = true
	}

	contextServers, ok := config["context_servers"].(map[string]interface{})
	if !ok {
		contextServers = make(map[string]interface{})
	}
	delete(contextServers, "vibekey") // remove legacy entry
	contextServers["vibevault"] = map[string]interface{}{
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

func buildMcpServerConfig(binaryPath, clientID, token string, useEnv bool) MCPServerConfig {
	args := []string{"mcp-server", "--client", clientID}
	env := map[string]string{}
	if useEnv {
		envVar := "VIBEVAULT_MCP_TOKEN"
		args = append(args, "--token-env", envVar)
		env[envVar] = token
	} else {
		args = append(args, "--token", token)
	}
	return MCPServerConfig{
		Command: binaryPath,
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

func loadExistingToken(client *ClientInfo) (string, bool, error) {
	if client == nil || strings.TrimSpace(client.ConfigPath) == "" {
		return "", false, nil
	}
	data, err := os.ReadFile(client.ConfigPath)
	if err != nil || len(data) == 0 {
		return "", false, nil
	}
	switch client.Format {
	case "json-mcpServers":
		return extractTokenFromJSONServers(data, "mcpServers")
	case "json-servers":
		return extractTokenFromJSONServers(data, "servers")
	case "json-settings":
		return extractTokenFromZedSettings(data)
	case "yaml":
		return extractTokenFromContinueYAML(data)
	default:
		return "", false, nil
	}
}

func extractTokenFromJSONServers(data []byte, serversKey string) (string, bool, error) {
	var root map[string]interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		return "", false, err
	}
	servers, ok := root[serversKey].(map[string]interface{})
	if !ok {
		return "", false, nil
	}
	// Try new key first, then legacy.
	entry, ok := servers["vibevault"].(map[string]interface{})
	if !ok {
		entry, ok = servers["vibekey"].(map[string]interface{})
	}
	if !ok {
		return "", false, nil
	}

	args := toStringSlice(entry["args"])
	env := toStringMap(entry["env"])
	token := findToken(args, env)
	if token == "" {
		return "", false, nil
	}
	return token, true, nil
}

func extractTokenFromZedSettings(data []byte) (string, bool, error) {
	var root map[string]interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		return "", false, err
	}
	contextServers, ok := root["context_servers"].(map[string]interface{})
	if !ok {
		return "", false, nil
	}
	entry, ok := contextServers["vibevault"].(map[string]interface{})
	if !ok {
		entry, ok = contextServers["vibekey"].(map[string]interface{})
	}
	if !ok {
		return "", false, nil
	}
	cmd, ok := entry["command"].(map[string]interface{})
	if !ok {
		return "", false, nil
	}
	args := toStringSlice(cmd["args"])
	token := findToken(args, nil)
	if token == "" {
		return "", false, nil
	}
	return token, true, nil
}

func extractTokenFromContinueYAML(data []byte) (string, bool, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return "", false, err
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return "", false, nil
	}
	top := root.Content[0]
	if top.Kind != yaml.MappingNode {
		return "", false, nil
	}

	// Find mcpServers
	var mcpServersNode *yaml.Node
	for i := 0; i < len(top.Content)-1; i += 2 {
		if top.Content[i].Value == "mcpServers" {
			mcpServersNode = top.Content[i+1]
			break
		}
	}
	if mcpServersNode == nil || mcpServersNode.Kind != yaml.SequenceNode {
		return "", false, nil
	}

	for _, item := range mcpServersNode.Content {
		if item.Kind != yaml.MappingNode {
			continue
		}
		name := ""
		var argsNode *yaml.Node
		var envNode *yaml.Node
		for j := 0; j < len(item.Content)-1; j += 2 {
			switch item.Content[j].Value {
			case "name":
				name = item.Content[j+1].Value
			case "args":
				argsNode = item.Content[j+1]
			case "env":
				envNode = item.Content[j+1]
			}
		}
		if name != "vibevault" && name != "vibekey" {
			continue
		}

		var args []string
		if argsNode != nil && argsNode.Kind == yaml.SequenceNode {
			for _, n := range argsNode.Content {
				args = append(args, n.Value)
			}
		}
		env := map[string]string{}
		if envNode != nil && envNode.Kind == yaml.MappingNode {
			for k := 0; k < len(envNode.Content)-1; k += 2 {
				env[envNode.Content[k].Value] = envNode.Content[k+1].Value
			}
		}

		token := findToken(args, env)
		if token == "" {
			return "", false, nil
		}
		return token, true, nil
	}
	return "", false, nil
}

func findToken(args []string, env map[string]string) string {
	tokenEnv := "VIBEVAULT_MCP_TOKEN"
	for i := 0; i < len(args); i++ {
		if args[i] == "--token-env" && i+1 < len(args) && strings.TrimSpace(args[i+1]) != "" {
			tokenEnv = args[i+1]
			break
		}
	}
	if env != nil {
		if v := strings.TrimSpace(env[tokenEnv]); v != "" {
			return v
		}
		// Fallback: legacy env var name
		if v := strings.TrimSpace(env["VIBEKEY_MCP_TOKEN"]); v != "" {
			return v
		}
	}

	for i := 0; i < len(args); i++ {
		if args[i] == "--token" && i+1 < len(args) && strings.TrimSpace(args[i+1]) != "" {
			return args[i+1]
		}
	}
	return ""
}

func toStringSlice(v interface{}) []string {
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, it := range raw {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func toStringMap(v interface{}) map[string]string {
	raw, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, val := range raw {
		if s, ok := val.(string); ok {
			out[k] = s
		}
	}
	return out
}
