package vault

import (
	"testing"
	"time"
)

func TestValidateSecretName(t *testing.T) {
	valid := []string{
		"openai.api_key",
		"supabase.url",
		"service.key-name",
	}
	invalid := []string{
		"",
		"openai",
		".bad",
		"bad.",
		"no spaces.allowed",
		"bad..name",
	}
	for _, name := range valid {
		if err := ValidateSecretName(name); err != nil {
			t.Fatalf("expected valid secret name %q: %v", name, err)
		}
	}
	for _, name := range invalid {
		if err := ValidateSecretName(name); err == nil {
			t.Fatalf("expected invalid secret name %q", name)
		}
	}
}

func TestValidateProfileName(t *testing.T) {
	valid := []string{"default", "fullstack", "dev_profile-1"}
	invalid := []string{"", "bad name", "bad.name", "-bad"}
	for _, name := range valid {
		if err := ValidateProfileName(name); err != nil {
			t.Fatalf("expected valid profile name %q: %v", name, err)
		}
	}
	for _, name := range invalid {
		if err := ValidateProfileName(name); err == nil {
			t.Fatalf("expected invalid profile name %q", name)
		}
	}
}

func TestValidateEnvVarName(t *testing.T) {
	valid := []string{"OPENAI_API_KEY", "SUPABASE_URL", "_PRIVATE_KEY"}
	invalid := []string{"", "lowercase", "HAS-DASH", "9INVALID"}
	for _, name := range valid {
		if err := ValidateEnvVarName(name); err != nil {
			t.Fatalf("expected valid env var %q: %v", name, err)
		}
	}
	for _, name := range invalid {
		if err := ValidateEnvVarName(name); err == nil {
			t.Fatalf("expected invalid env var %q", name)
		}
	}
}

func TestValidateTTL(t *testing.T) {
	if err := ValidateTTL(30 * time.Second); err == nil {
		t.Fatal("expected error for TTL below minimum")
	}
	if err := ValidateTTL(25 * time.Hour); err == nil {
		t.Fatal("expected error for TTL above maximum")
	}
	if err := ValidateTTL(time.Hour); err != nil {
		t.Fatalf("expected valid TTL: %v", err)
	}
}
