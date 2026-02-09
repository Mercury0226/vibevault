package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAndLoadConfig(t *testing.T) {
	dir := t.TempDir()

	cfg := &Config{
		VibeKey: VibeKeySection{
			Profiles: []string{"openai", "supabase"},
		},
		EnvOverrides: map[string]string{
			"openai.api_key": "NEXT_PUBLIC_OPENAI_KEY",
		},
		ExtraSecrets: map[string]string{
			"twilio.auth_token": "TWILIO_AUTH_TOKEN",
		},
	}

	path, err := WriteConfig(dir, cfg)
	if err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	if filepath.Base(path) != ConfigFileName {
		t.Fatalf("expected %s, got %s", ConfigFileName, filepath.Base(path))
	}

	// Read back
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}

	if len(loaded.VibeKey.Profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(loaded.VibeKey.Profiles))
	}
	if loaded.VibeKey.Profiles[0] != "openai" {
		t.Fatalf("expected 'openai', got %q", loaded.VibeKey.Profiles[0])
	}
	if loaded.EnvOverrides["openai.api_key"] != "NEXT_PUBLIC_OPENAI_KEY" {
		t.Fatal("env override not preserved")
	}
	if loaded.ExtraSecrets["twilio.auth_token"] != "TWILIO_AUTH_TOKEN" {
		t.Fatal("extra secret not preserved")
	}
}

func TestFindConfig(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "src", "app")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	// Write config at root
	cfg := &Config{VibeKey: VibeKeySection{Profiles: []string{"test"}}}
	if _, err := WriteConfig(dir, cfg); err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	// Find from subdirectory
	found, err := FindConfig(subDir)
	if err != nil {
		t.Fatalf("FindConfig: %v", err)
	}
	if filepath.Dir(found) != dir {
		t.Fatalf("expected config in %s, found %s", dir, found)
	}
}

func TestFindConfigNotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := FindConfig(dir)
	if err == nil {
		t.Fatal("expected error when no config found")
	}
}

func TestEnsureGitignore(t *testing.T) {
	dir := t.TempDir()

	// First call: creates .gitignore
	if err := EnsureGitignore(dir, ".env.local"); err != nil {
		t.Fatalf("EnsureGitignore: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(data), ".env.local") {
		t.Fatal("expected .env.local in .gitignore")
	}

	// Second call: should not duplicate
	if err := EnsureGitignore(dir, ".env.local"); err != nil {
		t.Fatalf("EnsureGitignore (2nd): %v", err)
	}

	data, _ = os.ReadFile(filepath.Join(dir, ".gitignore"))
	count := strings.Count(string(data), ".env.local")
	if count != 1 {
		t.Fatalf("expected 1 occurrence, got %d", count)
	}
}

func TestEnsureIgnoreFiles(t *testing.T) {
	dir := t.TempDir()

	written, warnings, err := EnsureIgnoreFiles(dir, ".env.local")
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	checkContains := func(path, want string) {
		data, readErr := os.ReadFile(filepath.Join(dir, path))
		if readErr != nil {
			t.Fatalf("read %s: %v", path, readErr)
		}
		if !strings.Contains(string(data), want) {
			t.Fatalf("expected %s to contain %q", path, want)
		}
	}

	checkContains(".gitignore", ".env.local")
	checkContains(".cursorignore", ".env.local")
	checkContains(".cursorignore", ".env*")
	checkContains(".clineignore", ".env.local")
	checkContains(".clineignore", ".env*")
	checkContains(".codeiumignore", ".env.local")
	checkContains(".codeiumignore", ".env*")

	// Ensure .git/info/exclude wasn't written when .git is missing.
	for _, path := range written {
		if path == filepath.Join(".git", "info", "exclude") {
			t.Fatal("expected no .git/info/exclude without .git directory")
		}
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFileName)
	if err := os.WriteFile(path, []byte("invalid = ["), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected error for invalid TOML")
	}
}

func TestWriteConfigNil(t *testing.T) {
	dir := t.TempDir()
	if _, err := WriteConfig(dir, nil); err == nil {
		t.Fatal("expected error for nil config")
	}
}

func TestSplitLines(t *testing.T) {
	input := "a\nb\r\n\nc"
	lines := splitLines(input)
	expected := []string{"a", "b", "", "c"}
	if len(lines) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(lines))
	}
	for i, want := range expected {
		if lines[i] != want {
			t.Fatalf("line %d: expected %q, got %q", i, want, lines[i])
		}
	}
}
