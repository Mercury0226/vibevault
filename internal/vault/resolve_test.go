package vault

import (
	"testing"
	"time"

	"github.com/Mercury0226/vibevault/internal/project"
)

func TestResolveProjectEnv(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}

	if err := store.SetSecret("openai.api_key", "sk-test", ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.SetSecret("stripe.secret_key", "stripe-test", ""); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	if err := store.CreateProfile("fullstack"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if err := store.AddProfileEntry("fullstack", "openai.api_key", "OPENAI_API_KEY"); err != nil {
		t.Fatalf("AddProfileEntry: %v", err)
	}

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{
			Profiles: []string{"fullstack"},
		},
		EnvOverrides: map[string]string{
			"openai.api_key": "NEXT_PUBLIC_OPENAI_KEY",
		},
		ExtraSecrets: map[string]string{
			"stripe.secret_key": "STRIPE_SECRET_KEY",
		},
	}

	envValues, err := store.ResolveProjectEnv(cfg)
	if err != nil {
		t.Fatalf("ResolveProjectEnv: %v", err)
	}

	if _, ok := envValues["OPENAI_API_KEY"]; ok {
		t.Fatal("expected OPENAI_API_KEY to be overridden")
	}
	if envValues["NEXT_PUBLIC_OPENAI_KEY"] != "sk-test" {
		t.Fatalf("override failed, got %q", envValues["NEXT_PUBLIC_OPENAI_KEY"])
	}
	if envValues["STRIPE_SECRET_KEY"] != "stripe-test" {
		t.Fatalf("extra secret missing, got %q", envValues["STRIPE_SECRET_KEY"])
	}
}

func TestResolveProjectEnvUnknownOverride(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	if err := store.CreateUnlockSession(time.Hour); err != nil {
		t.Fatalf("CreateUnlockSession: %v", err)
	}

	if err := store.CreateProfile("fullstack"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}

	cfg := &project.Config{
		VibeKey: project.VibeKeySection{
			Profiles: []string{"fullstack"},
		},
		EnvOverrides: map[string]string{
			"openai.api_key": "NEXT_PUBLIC_OPENAI_KEY",
		},
	}

	if _, err := store.ResolveProjectEnv(cfg); err == nil {
		t.Fatal("expected error for unknown secret override")
	}
}
