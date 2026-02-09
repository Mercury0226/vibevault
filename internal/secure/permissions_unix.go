//go:build !windows

package secure

import (
	"fmt"
	"os"
)

// SetRestrictiveFilePermissions sets owner-only permissions for sensitive files.
func SetRestrictiveFilePermissions(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refuse to chmod symlink: %s", path)
	}
	return os.Chmod(path, 0o600)
}
