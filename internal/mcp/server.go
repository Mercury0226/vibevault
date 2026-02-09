package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/secure"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerOptions configures MCP tool registration.
type ServerOptions struct {
	ClientID        string
	EnableSensitive bool
}

// RegisterTools creates and returns an MCP server with all VibeVault tools.
func RegisterTools(store *vault.Store, opts ServerOptions) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "vibevault",
		Version: "0.1.0",
	}, nil)

	h := &handler{store: store, clientID: opts.ClientID}

	type emptyArgs struct{}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "profiles_list",
		Description: "List all available profiles and their environment variable mappings. No secret values are returned.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args emptyArgs) (*mcp.CallToolResult, any, error) {
		return h.profilesList(ctx)
	})

	type projectInspectArgs struct {
		ProjectRoot string `json:"project_root" jsonschema:"description=Absolute path to the project root. If empty uses the current working directory."`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "project_inspect",
		Description: "Inspect the vibevault.toml for a project directory. Returns which profiles and env vars the project needs. No secret values.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args projectInspectArgs) (*mcp.CallToolResult, any, error) {
		return h.projectInspect(ctx, args.ProjectRoot)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "secrets_list",
		Description: "List all stored secret names and metadata. No values are ever returned.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args emptyArgs) (*mcp.CallToolResult, any, error) {
		return h.secretsList(ctx)
	})

	type auditTailArgs struct {
		Limit int `json:"limit" jsonschema:"description=Number of recent entries to return (default 20)."`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "audit_tail",
		Description: "View the most recent secret access audit log entries. No secret values only metadata.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args auditTailArgs) (*mcp.CallToolResult, any, error) {
		return h.auditTail(ctx, args.Limit)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "vault_status",
		Description: "Check the current vault status: whether it is unlocked, time remaining, number of secrets and profiles. Use this before attempting sensitive operations.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args emptyArgs) (*mcp.CallToolResult, any, error) {
		return h.vaultStatus(ctx)
	})

	type setupGuideArgs struct {
		ProjectRoot string `json:"project_root"`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "setup_guide",
		Description: "Get step-by-step guidance on what the user needs to do next based on the current vault and project state. Returns actionable commands.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args setupGuideArgs) (*mcp.CallToolResult, any, error) {
		return h.setupGuide(ctx, args.ProjectRoot)
	})

	type envMaterializeArgs struct {
		ProjectRoot string `json:"project_root" jsonschema:"description=Absolute path to the project root."`
		Filename    string `json:"filename" jsonschema:"description=Output filename (default .env.local)."`
	}

	if opts.EnableSensitive {
		mcp.AddTool(server, &mcp.Tool{
			Name:        "env_materialize",
			Description: "Write the project's required secrets to a .env.local file. Returns a redacted preview (no actual values). Also ensures .env.local is in .gitignore.",
		}, func(ctx context.Context, req *mcp.CallToolRequest, args envMaterializeArgs) (*mcp.CallToolResult, any, error) {
			return h.envMaterialize(ctx, args.ProjectRoot, args.Filename)
		})
	}

	type envInjectArgs struct {
		ProjectRoot string `json:"project_root" jsonschema:"description=Absolute path to the project root."`
		Command     string `json:"command" jsonschema:"required,description=The command to wrap (e.g. npm run dev)."`
	}

	if opts.EnableSensitive {
		mcp.AddTool(server, &mcp.Tool{
			Name:        "env_inject",
			Description: "Return the vibevault run command that injects all required env vars for the project into a subprocess. Does NOT execute the command.",
		}, func(ctx context.Context, req *mcp.CallToolRequest, args envInjectArgs) (*mcp.CallToolResult, any, error) {
			return h.envInject(ctx, args.ProjectRoot, args.Command)
		})
	}

	// --- New Tools: env_diff and doctor ---

	type envDiffArgs struct {
		ProjectRoot string `json:"project_root" jsonschema:"description=Absolute path to the project root. If empty uses the current working directory."`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "env_diff",
		Description: "Compare what env vars the project needs vs what's available in the vault. Shows missing, matched, and extra secrets. No values returned.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args envDiffArgs) (*mcp.CallToolResult, any, error) {
		return h.envDiff(ctx, args.ProjectRoot)
	})

	type doctorArgs struct {
		ProjectRoot string `json:"project_root" jsonschema:"description=Project root to include in diagnostics. If empty uses cwd."`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "doctor",
		Description: "Run diagnostic checks on the vault, MCP installations, and project config. Returns actionable fix suggestions for any issues found.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args doctorArgs) (*mcp.CallToolResult, any, error) {
		return h.doctor(ctx, args.ProjectRoot)
	})

	// --- MCP Resources ---

	server.AddResource(&mcp.Resource{
		URI:         "vibevault://vault/status",
		Name:        "VibeVault Vault Status",
		Description: "Current vault unlock status, secret and profile counts. Read this to understand the vault state before taking actions.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return h.resourceVaultStatus(ctx)
	})

	server.AddResource(&mcp.Resource{
		URI:         "vibevault://project/config",
		Name:        "VibeVault Project Config",
		Description: "Current project's vibevault.toml configuration showing linked profiles and env var mappings. No secret values.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return h.resourceProjectConfig(ctx)
	})

	// --- MCP Prompts ---

	server.AddPrompt(&mcp.Prompt{
		Name:        "setup-project",
		Description: "Guide the user through setting up VibeVault for their project step by step.",
		Arguments: []*mcp.PromptArgument{
			{Name: "project_root", Description: "Absolute path to the project root", Required: false},
		},
	}, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return h.promptSetupProject(ctx, req)
	})

	server.AddPrompt(&mcp.Prompt{
		Name:        "diagnose-issues",
		Description: "Diagnose and fix common VibeVault issues with actionable suggestions.",
		Arguments: []*mcp.PromptArgument{
			{Name: "project_root", Description: "Project root to diagnose", Required: false},
		},
	}, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return h.promptDiagnose(ctx, req)
	})

	return server
}

type handler struct {
	store    *vault.Store
	clientID string
}

func text(s string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: s},
		},
	}, nil, nil
}

func textErr(msg string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: "Error: " + msg},
		},
		IsError: true,
	}, nil, nil
}

// Tool implementations.

func (h *handler) profilesList(_ context.Context) (*mcp.CallToolResult, any, error) {
	profiles, err := h.store.ListProfiles()
	if err != nil {
		return textErr(err.Error())
	}

	var out []map[string]interface{}
	for _, p := range profiles {
		full, err := h.store.GetProfile(p.Name)
		if err != nil {
			continue
		}
		var entries []map[string]string
		for _, e := range full.Entries {
			entries = append(entries, map[string]string{
				"secret": e.SecretName,
				"env":    e.EnvVar,
			})
		}
		out = append(out, map[string]interface{}{
			"name":       p.Name,
			"entries":    entries,
			"created_at": p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return marshalText(map[string]interface{}{"profiles": out, "count": len(out)})
}

func (h *handler) projectInspect(_ context.Context, projectRoot string) (*mcp.CallToolResult, any, error) {
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}

	cfg, configPath, err := project.LoadConfigFromDir(projectRoot)
	if err != nil {
		return textErr(err.Error())
	}

	envMap, err := h.store.ResolveProfiles(cfg.VibeKey.Profiles)
	if err != nil {
		return textErr(err.Error())
	}

	for secretName, envVar := range cfg.EnvOverrides {
		if origEnv, exists := findEnvForSecret(envMap, secretName); exists {
			delete(envMap, origEnv)
			envMap[envVar] = secretName
		}
	}
	for secretName, envVar := range cfg.ExtraSecrets {
		envMap[envVar] = secretName
	}

	var vars []map[string]string
	for envVar, secretName := range envMap {
		vars = append(vars, map[string]string{"env": envVar, "secret": secretName})
	}

	return marshalText(map[string]interface{}{
		"config_path": configPath,
		"profiles":    cfg.VibeKey.Profiles,
		"variables":   vars,
		"count":       len(vars),
	})
}

func (h *handler) secretsList(_ context.Context) (*mcp.CallToolResult, any, error) {
	secrets, err := h.store.ListSecrets()
	if err != nil {
		return textErr(err.Error())
	}

	var out []map[string]interface{}
	for _, sec := range secrets {
		entry := map[string]interface{}{
			"name":       sec.Name,
			"tags":       sec.Tags,
			"created_at": sec.CreatedAt.Format("2006-01-02 15:04:05"),
			"updated_at": sec.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if !sec.UsedAt.IsZero() {
			entry["used_at"] = sec.UsedAt.Format("2006-01-02 15:04:05")
		}
		out = append(out, entry)
	}

	return marshalText(map[string]interface{}{
		"secrets": out,
		"count":   len(out),
		"note":    "Values are never returned via MCP. Use 'vibevault run' or 'vibevault materialize' to inject secrets.",
	})
}

func (h *handler) auditTail(_ context.Context, limit int) (*mcp.CallToolResult, any, error) {
	if limit <= 0 {
		limit = 20
	}

	entries, err := h.store.GetAuditLog(limit)
	if err != nil {
		return textErr(err.Error())
	}

	var out []map[string]interface{}
	for _, e := range entries {
		out = append(out, map[string]interface{}{
			"id":        e.ID,
			"action":    e.Action,
			"client":    e.Client,
			"project":   e.Project,
			"variables": e.Variables,
			"timestamp": e.Timestamp.Format("2006-01-02 15:04:05"),
		})
	}

	return marshalText(map[string]interface{}{"entries": out, "count": len(out)})
}

func (h *handler) envMaterialize(_ context.Context, projectRoot, filename string) (*mcp.CallToolResult, any, error) {
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}
	if filename == "" {
		filename = ".env.local"
	}

	if err := h.requirePolicy(projectRoot, "env_materialize"); err != nil {
		return textErr(err.Error())
	}
	if err := h.requireUnlocked(); err != nil {
		return textErr(err.Error())
	}

	cfg, _, err := project.LoadConfigFromDir(projectRoot)
	if err != nil {
		return textErr(err.Error())
	}

	envValues, err := h.store.ResolveProjectEnv(cfg)
	if err != nil {
		return textErr(err.Error())
	}

	outPath := filepath.Join(projectRoot, filename)
	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return textErr(fmt.Sprintf("create %s: %v", outPath, err))
	}
	defer f.Close()

	fmt.Fprintln(f, "# Generated by vibevault - DO NOT COMMIT")
	fmt.Fprintln(f, "# Re-generate with: vibevault materialize")

	var varNames []string
	for envVar, val := range envValues {
		fmt.Fprintf(f, "%s=%s\n", envVar, val)
		varNames = append(varNames, envVar)
	}

	ignoreFiles, ignoreWarnings, ignoreErr := project.EnsureIgnoreFiles(projectRoot, filename)
	if ignoreErr != nil {
		ignoreWarnings = append(ignoreWarnings, fmt.Sprintf("ignore files: %v", ignoreErr))
	}

	permErr := secure.SetRestrictiveFilePermissions(outPath)
	if permErr != nil {
		if runtime.GOOS == "windows" {
			ignoreWarnings = append(ignoreWarnings, fmt.Sprintf("permissions: %v", permErr))
		} else {
			return textErr(fmt.Sprintf("set permissions: %v", permErr))
		}
	}

	h.store.LogAudit("materialize", h.clientLabel(), projectRoot, varNames)

	var redacted []string
	for _, name := range varNames {
		redacted = append(redacted, fmt.Sprintf("%s=***", name))
	}

	return marshalText(map[string]interface{}{
		"file":                   outPath,
		"count":                  len(varNames),
		"preview":                redacted,
		"ignore_files":           ignoreFiles,
		"warnings":               ignoreWarnings,
		"permissions_restricted": permErr == nil,
		"gitignore":              contains(ignoreFiles, ".gitignore"),
		"message":                fmt.Sprintf("Wrote %d variables to %s (values redacted in this response)", len(varNames), filename),
	})
}

func (h *handler) envInject(_ context.Context, projectRoot, command string) (*mcp.CallToolResult, any, error) {
	if command == "" {
		return textErr("command is required")
	}
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}

	if _, _, err := project.LoadConfigFromDir(projectRoot); err != nil {
		return textErr(err.Error())
	}

	if err := h.requirePolicy(projectRoot, "env_inject"); err != nil {
		return textErr(err.Error())
	}
	if err := h.requireUnlocked(); err != nil {
		return textErr(err.Error())
	}

	cmd := fmt.Sprintf("vibevault run -- %s", command)
	unlocked, _ := h.store.IsUnlocked()
	return marshalText(map[string]interface{}{
		"command":        cmd,
		"command_unlock": fmt.Sprintf("vibevault run --unlock -- %s", command),
		"project":        projectRoot,
		"vault_unlocked": unlocked,
		"description":    "Run this command to start the process with all required secrets injected as environment variables. No secrets are written to disk. Use the command_unlock variant to auto-unlock if needed.",
	})
}

// Helpers.

func findEnvForSecret(envMap map[string]string, secretName string) (string, bool) {
	for env, sec := range envMap {
		if sec == secretName {
			return env, true
		}
	}
	return "", false
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

func (h *handler) clientLabel() string {
	if h.clientID == "" {
		return "mcp"
	}
	return h.clientID
}

func (h *handler) requireUnlocked() error {
	return h.store.RequireUnlocked()
}

func (h *handler) requirePolicy(projectRoot, operation string) error {
	allowed, err := h.store.IsPolicyAllowed(h.clientLabel(), projectRoot, operation)
	if err != nil {
		return err
	}
	if !allowed {
		return fmt.Errorf("access denied: %s is not authorized for %q on this project.\n\nAsk the user to run:\n  vibevault policy allow %s --project %s --op %s\n\nOr re-run 'vibevault install %s' in the project directory for automatic setup.",
			h.clientLabel(), operation, h.clientLabel(), projectRoot, operation, h.clientLabel())
	}
	return nil
}

func (h *handler) vaultStatus(_ context.Context) (*mcp.CallToolResult, any, error) {
	result := map[string]interface{}{}

	// Unlock status
	unlocked, err := h.store.IsUnlocked()
	if err != nil {
		return textErr(err.Error())
	}
	result["unlocked"] = unlocked

	if unlocked {
		expiry, err := h.store.GetUnlockExpiry()
		if err == nil && expiry != nil {
			remaining := time.Until(*expiry).Round(time.Second)
			result["unlock_expires_in"] = remaining.String()
			result["unlock_expires_at"] = expiry.Format("2006-01-02 15:04:05")
		}
	}

	// Secrets count
	secrets, err := h.store.ListSecrets()
	if err == nil {
		result["secrets_count"] = len(secrets)
	}

	// Profiles
	profiles, err := h.store.ListProfiles()
	if err == nil {
		result["profiles_count"] = len(profiles)
		names := make([]string, len(profiles))
		for i, p := range profiles {
			names[i] = p.Name
		}
		result["profile_names"] = names
	}

	// Enhanced: project diff summary
	projectRoot, _ := os.Getwd()
	cfg, _, cfgErr := project.LoadConfigFromDir(projectRoot)
	if cfgErr == nil {
		diff, diffErr := h.store.DiffProjectEnv(cfg)
		if diffErr == nil {
			result["project_matched"] = len(diff.Matched)
			result["project_missing"] = len(diff.Missing)
			if len(diff.Missing) > 0 {
				var missingNames []string
				for _, m := range diff.Missing {
					missingNames = append(missingNames, m.SecretName)
				}
				result["missing_secrets"] = missingNames
			}
		}
	}

	// Enhanced: client policy status
	if h.clientLabel() != "mcp" && cfgErr == nil {
		materialize, _ := h.store.IsPolicyAllowed(h.clientLabel(), projectRoot, "env_materialize")
		inject, _ := h.store.IsPolicyAllowed(h.clientLabel(), projectRoot, "env_inject")
		result["policy"] = map[string]interface{}{
			"client_id":       h.clientLabel(),
			"env_materialize": materialize,
			"env_inject":      inject,
		}
	}

	// Enhanced: vault file size
	vaultPath, _ := vault.DefaultVaultPath()
	if info, statErr := os.Stat(vaultPath); statErr == nil {
		result["vault_size_bytes"] = info.Size()
	}

	return marshalText(result)
}

func (h *handler) envDiff(_ context.Context, projectRoot string) (*mcp.CallToolResult, any, error) {
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}

	cfg, _, err := project.LoadConfigFromDir(projectRoot)
	if err != nil {
		return textErr(err.Error())
	}

	diff, err := h.store.DiffProjectEnv(cfg)
	if err != nil {
		return textErr(err.Error())
	}

	return marshalText(map[string]interface{}{
		"project_root":  projectRoot,
		"matched":       diff.Matched,
		"matched_count": len(diff.Matched),
		"missing":       diff.Missing,
		"missing_count": len(diff.Missing),
		"extra":         diff.Extra,
		"extra_count":   len(diff.Extra),
		"ready":         len(diff.Missing) == 0,
		"message": fmt.Sprintf("%d matched, %d missing, %d extra secrets",
			len(diff.Matched), len(diff.Missing), len(diff.Extra)),
	})
}

func (h *handler) doctor(_ context.Context, projectRoot string) (*mcp.CallToolResult, any, error) {
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}

	report := vault.RunDiagnosticsWithStore(h.store, projectRoot)

	var checks []map[string]interface{}
	for _, r := range report.Results {
		entry := map[string]interface{}{
			"name":    r.Name,
			"status":  r.Status,
			"message": r.Message,
		}
		if r.Fix != "" {
			entry["fix"] = r.Fix
		}
		checks = append(checks, entry)
	}

	return marshalText(map[string]interface{}{
		"checks":  checks,
		"healthy": report.StatusOK(),
		"count":   len(checks),
	})
}

// --- Resource handlers ---

func (h *handler) resourceVaultStatus(_ context.Context) (*mcp.ReadResourceResult, error) {
	result := map[string]interface{}{}

	unlocked, err := h.store.IsUnlocked()
	if err != nil {
		return nil, err
	}
	result["unlocked"] = unlocked

	if unlocked {
		expiry, err := h.store.GetUnlockExpiry()
		if err == nil && expiry != nil {
			result["unlock_expires_in"] = time.Until(*expiry).Round(time.Second).String()
		}
	}

	secrets, _ := h.store.ListSecrets()
	result["secrets_count"] = len(secrets)

	profiles, _ := h.store.ListProfiles()
	result["profiles_count"] = len(profiles)

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      "vibevault://vault/status",
				MIMEType: "application/json",
				Text:     string(data),
			},
		},
	}, nil
}

func (h *handler) resourceProjectConfig(_ context.Context) (*mcp.ReadResourceResult, error) {
	projectRoot, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	cfg, configPath, err := project.LoadConfigFromDir(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("no vibevault.toml found: %w", err)
	}

	envMap, _ := h.store.ResolveProfiles(cfg.VibeKey.Profiles)
	for secretName, envVar := range cfg.EnvOverrides {
		if origEnv, exists := findEnvForSecret(envMap, secretName); exists {
			delete(envMap, origEnv)
			envMap[envVar] = secretName
		}
	}
	for secretName, envVar := range cfg.ExtraSecrets {
		envMap[envVar] = secretName
	}

	var vars []map[string]string
	for envVar, secretName := range envMap {
		vars = append(vars, map[string]string{"env": envVar, "secret": secretName})
	}

	result := map[string]interface{}{
		"config_path": configPath,
		"profiles":    cfg.VibeKey.Profiles,
		"variables":   vars,
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      "vibevault://project/config",
				MIMEType: "application/json",
				Text:     string(data),
			},
		},
	}, nil
}

// --- Prompt handlers ---

func (h *handler) promptSetupProject(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	projectRoot := ""
	if req.Params.Arguments != nil {
		projectRoot = req.Params.Arguments["project_root"]
	}
	if projectRoot == "" {
		projectRoot, _ = os.Getwd()
	}

	// Gather current state
	var stateLines []string
	secrets, _ := h.store.ListSecrets()
	profiles, _ := h.store.ListProfiles()
	unlocked, _ := h.store.IsUnlocked()
	_, _, cfgErr := project.LoadConfigFromDir(projectRoot)

	stateLines = append(stateLines, fmt.Sprintf("Vault: %d secrets, %d profiles", len(secrets), len(profiles)))
	stateLines = append(stateLines, fmt.Sprintf("Unlocked: %v", unlocked))
	stateLines = append(stateLines, fmt.Sprintf("Project config: %v", cfgErr == nil))

	prompt := fmt.Sprintf(`You are helping a user set up VibeVault for their project at: %s

Current state:
%s

Guide them through the following steps as needed:
1. If no secrets: help them store secrets with 'vibevault set <name>' or import from .env
2. If no profiles: help create one with 'vibevault profile create <name>'  
3. If no vibevault.toml: help link profiles with 'vibevault link --profiles <name>'
4. If vault is locked: suggest 'vibevault unlock --ttl 1h'
5. Show them how to use secrets: 'vibevault run -- <command>' or 'vibevault materialize'

Be concise and provide exact commands. Skip steps that are already done.`,
		projectRoot, fmt.Sprintf("  %s", joinLines(stateLines)))

	return &mcp.GetPromptResult{
		Description: "Step-by-step VibeVault setup guidance",
		Messages: []*mcp.PromptMessage{
			{
				Role:    "user",
				Content: &mcp.TextContent{Text: prompt},
			},
		},
	}, nil
}

func (h *handler) promptDiagnose(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	projectRoot := ""
	if req.Params.Arguments != nil {
		projectRoot = req.Params.Arguments["project_root"]
	}
	if projectRoot == "" {
		projectRoot, _ = os.Getwd()
	}

	report := vault.RunDiagnostics(projectRoot)

	var diagLines []string
	for _, r := range report.Results {
		line := fmt.Sprintf("[%s] %s: %s", r.Status, r.Name, r.Message)
		if r.Fix != "" && r.Status != "ok" {
			line += fmt.Sprintf(" (fix: %s)", r.Fix)
		}
		diagLines = append(diagLines, line)
	}

	prompt := fmt.Sprintf(`The user is having issues with VibeVault. Here are the diagnostic results:

%s

Overall health: %v

Please analyze these results and:
1. Explain what each issue means in simple terms
2. Provide step-by-step fix instructions for any warnings or errors
3. Verify the fixes would resolve the issues
4. If everything is OK, confirm the setup is healthy`,
		joinLines(diagLines), report.StatusOK())

	return &mcp.GetPromptResult{
		Description: "VibeVault diagnostic analysis and fix suggestions",
		Messages: []*mcp.PromptMessage{
			{
				Role:    "user",
				Content: &mcp.TextContent{Text: prompt},
			},
		},
	}, nil
}

func joinLines(lines []string) string {
	result := ""
	for i, l := range lines {
		if i > 0 {
			result += "\n"
		}
		result += l
	}
	return result
}

func (h *handler) setupGuide(_ context.Context, projectRoot string) (*mcp.CallToolResult, any, error) {
	if projectRoot == "" {
		var err error
		projectRoot, err = os.Getwd()
		if err != nil {
			return textErr(fmt.Sprintf("get cwd: %v", err))
		}
	}

	var steps []map[string]string
	var status string

	// Check secrets
	secrets, err := h.store.ListSecrets()
	if err != nil {
		return textErr(err.Error())
	}
	if len(secrets) == 0 {
		steps = append(steps, map[string]string{
			"action":  "Store secrets",
			"command": "vibevault set <service.key_name>",
			"hint":    "Or import from .env file: vibevault import .env --profile myapp --link",
		})
		status = "No secrets stored yet"
	}

	// Check profiles
	profiles, _ := h.store.ListProfiles()
	if len(profiles) == 0 && len(secrets) > 0 {
		steps = append(steps, map[string]string{
			"action":  "Create a profile",
			"command": "vibevault profile create <name>",
			"hint":    "Profiles group secrets with env var mappings",
		})
		status = "Secrets exist but no profiles"
	}

	// Check project config
	_, _, cfgErr := project.LoadConfigFromDir(projectRoot)
	if cfgErr != nil && len(profiles) > 0 {
		steps = append(steps, map[string]string{
			"action":  "Link profiles to project",
			"command": "vibevault link --profiles <name>",
			"hint":    "Creates vibevault.toml in the project root",
		})
		if status == "" {
			status = "No vibevault.toml in project"
		}
	}

	// Check unlock
	unlocked, _ := h.store.IsUnlocked()
	if !unlocked && cfgErr == nil {
		steps = append(steps, map[string]string{
			"action":  "Unlock vault for sensitive operations",
			"command": "vibevault unlock --ttl 1h",
			"hint":    "Required for run/materialize. Or use --unlock flag inline.",
		})
		if status == "" {
			status = "Vault is locked"
		}
	}

	// Check policy for current client
	if cfgErr == nil && unlocked {
		allowed, _ := h.store.IsPolicyAllowed(h.clientLabel(), projectRoot, "env_materialize")
		if !allowed {
			steps = append(steps, map[string]string{
				"action":  "Authorize this MCP client",
				"command": fmt.Sprintf("vibevault policy allow %s --project %s --op env_materialize,env_inject", h.clientLabel(), projectRoot),
				"hint":    "Grants this AI tool permission to materialize/inject secrets for this project",
			})
			if status == "" {
				status = "MCP client not authorized for this project"
			}
		}
	}

	if len(steps) == 0 {
		status = "Ready"
		steps = append(steps, map[string]string{
			"action":  "All set! You can now use secrets",
			"command": "vibevault run -- <your command>",
			"hint":    "Or use env_materialize / env_inject MCP tools",
		})
	}

	return marshalText(map[string]interface{}{
		"status":       status,
		"project_root": projectRoot,
		"next_steps":   steps,
	})
}

func marshalText(v interface{}) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return textErr(fmt.Sprintf("marshal: %v", err))
	}
	return text(string(data))
}
