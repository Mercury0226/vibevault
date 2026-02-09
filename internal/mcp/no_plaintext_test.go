package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMcpNoPlaintextInOutputs(t *testing.T) {
	secretValue := "SUPER_SECRET_VALUE_123"
	projectDir := t.TempDir()
	dbPath := filepath.Join(projectDir, "vault.db")

	store, err := vault.OpenStoreAt(dbPath, "test-master-key")
	if err != nil {
		t.Fatalf("OpenStoreAt: %v", err)
	}
	defer store.Close()

	if err := store.SetSecret("openai.api_key", secretValue, ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.CreateProfile("fullstack"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.AddProfileEntry("fullstack", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}
	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}
	if err := store.SetPolicyRule("cursor", projectDir, "env_materialize", true); err != nil {
		t.Fatalf("SetPolicyRule (materialize): %v", err)
	}
	if err := store.SetPolicyRule("cursor", projectDir, "env_inject", true); err != nil {
		t.Fatalf("SetPolicyRule (inject): %v", err)
	}

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"fullstack"}},
	}
	if _, err := project.WriteConfig(projectDir, cfg); err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	h := &handler{store: store, clientID: "cursor"}

	// Ensure vault_status/setup_guide use this project as cwd when needed.
	oldWD, _ := os.Getwd()
	_ = os.Chdir(projectDir)
	defer func() { _ = os.Chdir(oldWD) }()

	res, _, err := h.envMaterialize(context.Background(), projectDir, ".env.local")
	if err != nil {
		t.Fatalf("envMaterialize: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "envMaterialize response")

	res, _, err = h.envInject(context.Background(), projectDir, "go version")
	if err != nil {
		t.Fatalf("envInject: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "envInject response")

	res, _, err = h.envDiff(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("envDiff: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "envDiff response")

	res, _, err = h.vaultStatus(context.Background())
	if err != nil {
		t.Fatalf("vaultStatus: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "vaultStatus response")

	res, _, err = h.setupGuide(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("setupGuide: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "setupGuide response")

	res, _, err = h.doctor(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("doctor: %v", err)
	}
	assertNoPlaintext(t, secretValue, resultText(t, res), "doctor response")

	entries, err := store.GetAuditLog(10)
	if err != nil {
		t.Fatalf("GetAuditLog: %v", err)
	}
	for _, e := range entries {
		assertNoPlaintext(t, secretValue, e.Variables, "audit variables")
	}
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res == nil || len(res.Content) == 0 {
		return ""
	}
	if text, ok := res.Content[0].(*mcp.TextContent); ok {
		return text.Text
	}
	t.Fatalf("unexpected MCP content type: %T", res.Content[0])
	return ""
}

func assertNoPlaintext(t *testing.T, secret, content, label string) {
	t.Helper()
	if strings.Contains(content, secret) {
		t.Fatalf("%s leaked secret value", label)
	}
}
