package vault

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSetAndCheckPolicyRule(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	projectRoot := t.TempDir()

	// Default: deny
	allowed, err := store.IsPolicyAllowed("client1", projectRoot, "env_materialize")
	if err != nil {
		t.Fatalf("IsPolicyAllowed: %v", err)
	}
	if allowed {
		t.Fatal("expected default deny")
	}

	// Allow
	if err := store.SetPolicyRule("client1", projectRoot, "env_materialize", true); err != nil {
		t.Fatalf("SetPolicyRule (allow): %v", err)
	}
	allowed, err = store.IsPolicyAllowed("client1", projectRoot, "env_materialize")
	if err != nil {
		t.Fatalf("IsPolicyAllowed: %v", err)
	}
	if !allowed {
		t.Fatal("expected allowed after allow rule")
	}

	// Deny
	if err := store.SetPolicyRule("client1", projectRoot, "env_materialize", false); err != nil {
		t.Fatalf("SetPolicyRule (deny): %v", err)
	}
	allowed, err = store.IsPolicyAllowed("client1", projectRoot, "env_materialize")
	if err != nil {
		t.Fatalf("IsPolicyAllowed: %v", err)
	}
	if allowed {
		t.Fatal("expected denied after deny rule")
	}
}

func TestPolicyRule_DifferentOperations(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	projectRoot := t.TempDir()

	store.SetPolicyRule("client1", projectRoot, "env_materialize", true)
	store.SetPolicyRule("client1", projectRoot, "env_inject", false)

	allowed, _ := store.IsPolicyAllowed("client1", projectRoot, "env_materialize")
	if !allowed {
		t.Fatal("expected env_materialize allowed")
	}

	allowed, _ = store.IsPolicyAllowed("client1", projectRoot, "env_inject")
	if allowed {
		t.Fatal("expected env_inject denied")
	}

	// Other operations default deny
	allowed, _ = store.IsPolicyAllowed("client1", projectRoot, "other_op")
	if allowed {
		t.Fatal("expected other operations to default deny")
	}
}

func TestPolicyRule_DifferentClients(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	projectRoot := t.TempDir()

	store.SetPolicyRule("client_a", projectRoot, "env_materialize", true)

	allowed, _ := store.IsPolicyAllowed("client_a", projectRoot, "env_materialize")
	if !allowed {
		t.Fatal("expected client_a allowed")
	}

	// Different client should not be affected
	allowed, _ = store.IsPolicyAllowed("client_b", projectRoot, "env_materialize")
	if allowed {
		t.Fatal("expected client_b denied")
	}
}

func TestListPolicyRules_NoFilter(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	dir1 := t.TempDir()
	dir2 := t.TempDir()

	store.SetPolicyRule("c1", dir1, "op1", true)
	store.SetPolicyRule("c1", dir2, "op2", false)
	store.SetPolicyRule("c2", dir1, "op1", true)

	rules, err := store.ListPolicyRules("", "")
	if err != nil {
		t.Fatalf("ListPolicyRules: %v", err)
	}
	if len(rules) != 3 {
		t.Fatalf("expected 3 rules, got %d", len(rules))
	}
}

func TestListPolicyRules_FilterByClient(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	dir1 := t.TempDir()

	store.SetPolicyRule("c1", dir1, "op1", true)
	store.SetPolicyRule("c2", dir1, "op2", false)

	rules, err := store.ListPolicyRules("c1", "")
	if err != nil {
		t.Fatalf("ListPolicyRules: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule for c1, got %d", len(rules))
	}
	if rules[0].ClientID != "c1" {
		t.Fatalf("expected client c1, got %q", rules[0].ClientID)
	}
}

func TestListPolicyRules_FilterByProject(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	dir1 := t.TempDir()
	dir2 := t.TempDir()

	store.SetPolicyRule("c1", dir1, "op1", true)
	store.SetPolicyRule("c1", dir2, "op2", false)

	rules, err := store.ListPolicyRules("", dir1)
	if err != nil {
		t.Fatalf("ListPolicyRules: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule for dir1, got %d", len(rules))
	}
}

func TestNormalizeProjectRoot(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"empty string", "", true},
		{"whitespace only", "   ", true},
		{"valid path", t.TempDir(), false},
		{"relative path", "some/relative/path", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NormalizeProjectRoot(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !filepath.IsAbs(result) {
				t.Fatalf("expected absolute path, got %q", result)
			}
			if runtime.GOOS == "windows" && result != strings.ToLower(result) {
				t.Fatalf("expected lowercase on Windows, got %q", result)
			}
		})
	}
}

func TestPolicyRuleAllowedField(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	dir := t.TempDir()

	store.SetPolicyRule("c1", dir, "op1", true)
	store.SetPolicyRule("c1", dir, "op2", false)

	rules, err := store.ListPolicyRules("c1", "")
	if err != nil {
		t.Fatalf("ListPolicyRules: %v", err)
	}

	for _, r := range rules {
		if r.Operation == "op1" && !r.Allowed {
			t.Fatal("expected op1 to be allowed")
		}
		if r.Operation == "op2" && r.Allowed {
			t.Fatal("expected op2 to be denied")
		}
	}
}
