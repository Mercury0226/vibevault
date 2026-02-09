//go:build !windows

package secure

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetRestrictiveFilePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(path, []byte("secret"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := SetRestrictiveFilePermissions(path); err != nil {
		t.Fatalf("SetRestrictiveFilePermissions: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("expected 0600 permissions, got %v", info.Mode().Perm())
	}
}

func TestSetRestrictiveFilePermissionsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(target, []byte("secret"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if err := SetRestrictiveFilePermissions(link); err == nil {
		t.Fatal("expected error for symlink permissions")
	}
}
