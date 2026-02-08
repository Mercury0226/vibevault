//go:build !windows

package secure

import "os"

// SetRestrictiveFilePermissions sets owner-only permissions for sensitive files.
func SetRestrictiveFilePermissions(path string) error {
	return os.Chmod(path, 0600)
}
