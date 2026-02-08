package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Mercury0226/vibekey/internal/project"
	"github.com/Mercury0226/vibekey/internal/secure"
	"github.com/Mercury0226/vibekey/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerOptions configures MCP tool registration.
type ServerOptions struct {
	ClientID       string
	EnableSensitive bool
}

// RegisterTools creates and returns an MCP server with all VibeKey tools.
func RegisterTools(store *vault.Store, opts ServerOptions) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "vibekey",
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
		Description: "Inspect the vibekey.toml for a project directory. Returns which profiles and env vars the project needs. No secret values.",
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
			Description: "Return the vibekey run command that injects all required env vars for the project into a subprocess. Does NOT execute the command.",
		}, func(ctx context.Context, req *mcp.CallToolRequest, args envInjectArgs) (*mcp.CallToolResult, any, error) {
			return h.envInject(ctx, args.ProjectRoot, args.Command)
		})
	}

	return server
}

type handler struct {
	store *vault.Store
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
		"note":    "Values are never returned via MCP. Use 'vibekey run' or 'vibekey materialize' to inject secrets.",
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

	envValues, err := h.store.ResolveEnvValues(cfg.VibeKey.Profiles)
	if err != nil {
		return textErr(err.Error())
	}

	for secretName, newEnvVar := range cfg.EnvOverrides {
		for oldEnvVar := range envValues {
			envMap, _ := h.store.ResolveProfiles(cfg.VibeKey.Profiles)
			if envMap[oldEnvVar] == secretName {
				val := envValues[oldEnvVar]
				delete(envValues, oldEnvVar)
				envValues[newEnvVar] = val
				break
			}
		}
	}

	for secretName, envVar := range cfg.ExtraSecrets {
		val, err := h.store.GetSecretValue(secretName)
		if err != nil {
			return textErr(fmt.Sprintf("extra secret %s: %v", secretName, err))
		}
		envValues[envVar] = val
	}

	outPath := filepath.Join(projectRoot, filename)
	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return textErr(fmt.Sprintf("create %s: %v", outPath, err))
	}
	defer f.Close()

	fmt.Fprintln(f, "# Generated by vibekey - DO NOT COMMIT")
	fmt.Fprintln(f, "# Re-generate with: vibekey materialize")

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
		"file":                 outPath,
		"count":                len(varNames),
		"preview":              redacted,
		"ignore_files":         ignoreFiles,
		"warnings":             ignoreWarnings,
		"permissions_restricted": permErr == nil,
		"gitignore":            contains(ignoreFiles, ".gitignore"),
		"message":              fmt.Sprintf("Wrote %d variables to %s (values redacted in this response)", len(varNames), filename),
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

	cmd := fmt.Sprintf("vibekey run -- %s", command)
	return marshalText(map[string]interface{}{
		"command":     cmd,
		"project":     projectRoot,
		"description": "Run this command to start the process with all required secrets injected as environment variables. No secrets are written to disk.",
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
		return fmt.Errorf("policy denied %s for client %q (run 'vibekey policy allow %s --project %s --op %s')", operation, h.clientLabel(), h.clientLabel(), projectRoot, operation)
	}
	return nil
}

func marshalText(v interface{}) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return textErr(fmt.Sprintf("marshal: %v", err))
	}
	return text(string(data))
}
