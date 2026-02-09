package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureIgnoreFiles_DefaultFilename(t *testing.T) {
	dir := t.TempDir()

	written, warnings, err := EnsureIgnoreFiles(dir, "")
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(written) == 0 {
		t.Fatal("expected at least one file written")
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(data), ".env.local") {
		t.Fatal("expected .env.local in .gitignore with empty filename")
	}
}

func TestEnsureIgnoreFiles_CustomFilename(t *testing.T) {
	dir := t.TempDir()

	written, _, err := EnsureIgnoreFiles(dir, ".env.production")
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}
	if len(written) == 0 {
		t.Fatal("expected files written")
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(data), ".env.production") {
		t.Fatal("expected .env.production in .gitignore")
	}
}

func TestEnsureIgnoreFiles_Idempotent(t *testing.T) {
	dir := t.TempDir()

	// First call
	if _, _, err := EnsureIgnoreFiles(dir, ".env.local"); err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}

	// Second call should not duplicate entries
	written, _, err := EnsureIgnoreFiles(dir, ".env.local")
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles (2nd): %v", err)
	}
	if len(written) != 0 {
		t.Fatalf("expected no files written on second call, got %v", written)
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	count := strings.Count(string(data), ".env.local")
	if count != 1 {
		t.Fatalf("expected 1 occurrence of .env.local, got %d", count)
	}
}

func TestEnsureIgnoreFiles_WithGitDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	written, _, err := EnsureIgnoreFiles(dir, ".env.local")
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}

	hasExclude := false
	for _, path := range written {
		if path == filepath.Join(".git", "info", "exclude") {
			hasExclude = true
			break
		}
	}
	if !hasExclude {
		t.Fatal("expected .git/info/exclude to be written when .git exists")
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if !strings.Contains(string(data), ".env.local") {
		t.Fatal("expected .env.local in .git/info/exclude")
	}
}

func TestEnsureIgnoreFiles_AIIgnorePatterns(t *testing.T) {
	dir := t.TempDir()

	if _, _, err := EnsureIgnoreFiles(dir, ".env.local"); err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}

	aiFiles := []string{".cursorignore", ".clineignore", ".codeiumignore"}
	for _, name := range aiFiles {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		content := string(data)
		if !strings.Contains(content, ".env.local") {
			t.Fatalf("expected .env.local in %s", name)
		}
		if !strings.Contains(content, ".env*") {
			t.Fatalf("expected .env* in %s", name)
		}
	}
}

func TestEnsureIgnoreFiles_AbsoluteFilePath(t *testing.T) {
	dir := t.TempDir()
	absPath := filepath.Join(dir, ".env.local")

	written, _, err := EnsureIgnoreFiles(dir, absPath)
	if err != nil {
		t.Fatalf("EnsureIgnoreFiles: %v", err)
	}
	if len(written) == 0 {
		t.Fatal("expected files written")
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(data), ".env.local") {
		t.Fatal("expected .env.local in .gitignore")
	}
}

func TestEnsureIgnoreFiles_PathOutsideProject(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	outsidePath := filepath.Join(other, ".env.local")

	_, _, err := EnsureIgnoreFiles(dir, outsidePath)
	if err == nil {
		t.Fatal("expected error for path outside project")
	}
}

func TestNormalizeIgnoreEntry_EmptyFilename(t *testing.T) {
	dir := t.TempDir()
	entry, err := normalizeIgnoreEntry(dir, "")
	if err != nil {
		t.Fatalf("normalizeIgnoreEntry: %v", err)
	}
	if entry != ".env.local" {
		t.Fatalf("expected .env.local, got %q", entry)
	}
}

func TestNormalizeIgnoreEntry_ForwardSlashes(t *testing.T) {
	dir := t.TempDir()
	entry, err := normalizeIgnoreEntry(dir, "sub/dir/.env")
	if err != nil {
		t.Fatalf("normalizeIgnoreEntry: %v", err)
	}
	// Should use forward slashes
	if strings.Contains(entry, "\\") {
		t.Fatalf("expected forward slashes, got %q", entry)
	}
}

func TestUniqueIgnorePatterns(t *testing.T) {
	patterns := uniqueIgnorePatterns(".env.local")
	if len(patterns) != 2 {
		t.Fatalf("expected 2 patterns, got %d", len(patterns))
	}
	if patterns[0] != ".env.local" || patterns[1] != ".env*" {
		t.Fatalf("unexpected patterns: %v", patterns)
	}
}

func TestUniqueIgnorePatterns_EnvStar(t *testing.T) {
	// When entry is ".env*", should not duplicate
	patterns := uniqueIgnorePatterns(".env*")
	if len(patterns) != 1 {
		t.Fatalf("expected 1 pattern (deduplicated), got %d: %v", len(patterns), patterns)
	}
}

func TestEnsureIgnoreFile_ExistingContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".gitignore")

	// Create with existing content (no trailing newline)
	if err := os.WriteFile(path, []byte("node_modules"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	updated, err := ensureIgnoreFile(path, []string{".env.local"})
	if err != nil {
		t.Fatalf("ensureIgnoreFile: %v", err)
	}
	if !updated {
		t.Fatal("expected file to be updated")
	}

	data, _ := os.ReadFile(path)
	content := string(data)
	if !strings.Contains(content, "node_modules") {
		t.Fatal("existing content should be preserved")
	}
	if !strings.Contains(content, ".env.local") {
		t.Fatal("new entry should be added")
	}
	if !strings.Contains(content, "# Added by vibevault") {
		t.Fatal("expected vibevault comment")
	}
}
