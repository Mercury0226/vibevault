package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
	"github.com/Mercury0226/vibevault/internal/vault"
)

func setupTestHandler(t *testing.T) (*handler, *vault.Store, string) {
	t.Helper()
	projectDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "vault.db")

	store, err := vault.OpenStoreAt(dbPath, "test-master-key")
	if err != nil {
		t.Fatalf("OpenStoreAt: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	h := &handler{store: store, clientID: "test-client"}
	return h, store, projectDir
}

func parseJSON(t *testing.T, text string) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		t.Fatalf("failed to parse JSON response: %v\ntext: %s", err, text)
	}
	return result
}

func TestProfilesList_Empty(t *testing.T) {
	h, _, _ := setupTestHandler(t)

	res, _, err := h.profilesList(context.Background())
	if err != nil {
		t.Fatalf("profilesList: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected error: %s", resultText(t, res))
	}

	data := parseJSON(t, resultText(t, res))
	count := data["count"].(float64)
	if count != 0 {
		t.Fatalf("expected 0 profiles, got %v", count)
	}
}

func TestProfilesList_WithProfiles(t *testing.T) {
	h, store, _ := setupTestHandler(t)

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("myprofile")
	store.AddProfileEntry("myprofile", "openai.api_key", "OPENAI_API_KEY")

	res, _, err := h.profilesList(context.Background())
	if err != nil {
		t.Fatalf("profilesList: %v", err)
	}

	text := resultText(t, res)
	data := parseJSON(t, text)
	count := data["count"].(float64)
	if count != 1 {
		t.Fatalf("expected 1 profile, got %v", count)
	}

	// Must not contain the secret value
	if strings.Contains(text, "sk-test") {
		t.Fatal("profilesList leaked secret value")
	}
}

func TestSecretsList_NoValues(t *testing.T) {
	h, store, _ := setupTestHandler(t)
	secretValue := "sk-super-secret-value"

	store.SetSecret("openai.api_key", secretValue, "service:openai")

	res, _, err := h.secretsList(context.Background())
	if err != nil {
		t.Fatalf("secretsList: %v", err)
	}

	text := resultText(t, res)
	data := parseJSON(t, text)
	count := data["count"].(float64)
	if count != 1 {
		t.Fatalf("expected 1 secret, got %v", count)
	}

	// Must NOT contain the actual value
	if strings.Contains(text, secretValue) {
		t.Fatal("secretsList leaked secret value")
	}

	// Should contain the name and tags
	if !strings.Contains(text, "openai.api_key") {
		t.Fatal("expected secret name in output")
	}
	if !strings.Contains(text, "service:openai") {
		t.Fatal("expected tags in output")
	}

	// Note about values never returned
	if !strings.Contains(text, "never returned") {
		t.Fatal("expected note about values not being returned")
	}
}

func TestAuditTail_DefaultLimit(t *testing.T) {
	h, store, _ := setupTestHandler(t)

	store.LogAudit("materialize", "cli", "/test", []string{"KEY1"})
	store.LogAudit("inject", "mcp", "/test", []string{"KEY2"})

	res, _, err := h.auditTail(context.Background(), 0) // 0 should default to 20
	if err != nil {
		t.Fatalf("auditTail: %v", err)
	}

	data := parseJSON(t, resultText(t, res))
	count := data["count"].(float64)
	if count != 2 {
		t.Fatalf("expected 2 entries, got %v", count)
	}
}

func TestAuditTail_WithLimit(t *testing.T) {
	h, store, _ := setupTestHandler(t)

	store.LogAudit("action1", "cli", "/test", []string{"KEY1"})
	store.LogAudit("action2", "mcp", "/test", []string{"KEY2"})
	store.LogAudit("action3", "cli", "/test", []string{"KEY3"})

	res, _, err := h.auditTail(context.Background(), 2)
	if err != nil {
		t.Fatalf("auditTail: %v", err)
	}

	data := parseJSON(t, resultText(t, res))
	count := data["count"].(float64)
	if count != 2 {
		t.Fatalf("expected 2 entries (limited), got %v", count)
	}
}

func TestProjectInspect_NoConfig(t *testing.T) {
	h, _, projectDir := setupTestHandler(t)

	res, _, err := h.projectInspect(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("projectInspect: %v", err)
	}

	if !res.IsError {
		t.Fatal("expected error for missing vibevault.toml")
	}
}

func TestProjectInspect_WithConfig(t *testing.T) {
	h, store, projectDir := setupTestHandler(t)

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("web")
	store.AddProfileEntry("web", "openai.api_key", "OPENAI_API_KEY")

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"web"}},
	}
	project.WriteConfig(projectDir, cfg)

	res, _, err := h.projectInspect(context.Background(), projectDir)
	if err != nil {
		t.Fatalf("projectInspect: %v", err)
	}

	text := resultText(t, res)
	if res.IsError {
		t.Fatalf("unexpected error: %s", text)
	}

	data := parseJSON(t, text)
	count := data["count"].(float64)
	if count != 1 {
		t.Fatalf("expected 1 variable, got %v", count)
	}

	// Must not contain secret value
	if strings.Contains(text, "sk-test") {
		t.Fatal("projectInspect leaked secret value")
	}
}

func TestEnvInject_EmptyCommand(t *testing.T) {
	h, _, projectDir := setupTestHandler(t)

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"web"}},
	}
	project.WriteConfig(projectDir, cfg)

	res, _, err := h.envInject(context.Background(), projectDir, "")
	if err != nil {
		t.Fatalf("envInject: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected error for empty command")
	}
}

func TestEnvInject_PolicyDenied(t *testing.T) {
	h, store, projectDir := setupTestHandler(t)

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("web")
	store.AddProfileEntry("web", "openai.api_key", "KEY")
	store.CreateUnlockSession(time.Hour)

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"web"}},
	}
	project.WriteConfig(projectDir, cfg)

	// No policy rule set -> denied
	res, _, err := h.envInject(context.Background(), projectDir, "npm run dev")
	if err != nil {
		t.Fatalf("envInject: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected error for policy denied")
	}
	if !strings.Contains(resultText(t, res), "access denied") {
		t.Fatalf("expected access denied message, got: %s", resultText(t, res))
	}
}

func TestEnvMaterialize_RequiresUnlock(t *testing.T) {
	h, store, projectDir := setupTestHandler(t)

	store.SetSecret("openai.api_key", "sk-test", "")
	store.CreateProfile("web")
	store.AddProfileEntry("web", "openai.api_key", "KEY")
	store.SetPolicyRule(h.clientID, projectDir, "env_materialize", true)

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{Profiles: []string{"web"}},
	}
	project.WriteConfig(projectDir, cfg)

	// Not unlocked -> should fail
	res, _, err := h.envMaterialize(context.Background(), projectDir, ".env.local")
	if err != nil {
		t.Fatalf("envMaterialize: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected error for locked vault")
	}
}

func TestHelperFunctions(t *testing.T) {
	// Test contains helper
	if !contains([]string{"a", "b", "c"}, "b") {
		t.Fatal("expected contains to find 'b'")
	}
	if contains([]string{"a", "b", "c"}, "d") {
		t.Fatal("expected contains to not find 'd'")
	}
	if contains(nil, "a") {
		t.Fatal("expected contains to return false for nil slice")
	}

	// Test findEnvForSecret helper
	envMap := map[string]string{"OPENAI_API_KEY": "openai.api_key", "DB_URL": "db.url"}
	env, ok := findEnvForSecret(envMap, "openai.api_key")
	if !ok || env != "OPENAI_API_KEY" {
		t.Fatalf("expected OPENAI_API_KEY, got %q (found=%v)", env, ok)
	}
	_, ok = findEnvForSecret(envMap, "nonexistent")
	if ok {
		t.Fatal("expected not found for nonexistent secret")
	}
}

func TestClientLabel(t *testing.T) {
	h := &handler{clientID: ""}
	if h.clientLabel() != "mcp" {
		t.Fatalf("expected 'mcp' for empty clientID, got %q", h.clientLabel())
	}

	h.clientID = "cursor"
	if h.clientLabel() != "cursor" {
		t.Fatalf("expected 'cursor', got %q", h.clientLabel())
	}
}
