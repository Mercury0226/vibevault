//go:build windows

package secure

import (
	"fmt"
	"os/exec"
	"os/user"
	"strings"
)

// SetRestrictiveFilePermissions attempts to restrict access to the current user.
func SetRestrictiveFilePermissions(path string) error {
	u, err := user.Current()
	if err != nil {
		return fmt.Errorf("get current user: %w", err)
	}

	if err := runIcacls(path, "/inheritance:r"); err != nil {
		return err
	}
	if err := runIcacls(path, "/grant:r", fmt.Sprintf("%s:(F)", u.Username)); err != nil {
		return err
	}
	return nil
}

func runIcacls(path string, args ...string) error {
	cmd := exec.Command("icacls", append([]string{path}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("icacls %s: %w (%s)", strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("icacls %s: %w", strings.Join(args, " "), err)
	}
	return nil
}
