//go:build windows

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
}
