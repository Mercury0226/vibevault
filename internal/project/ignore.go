package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnsureIgnoreFiles updates git and AI tool ignore files for a secret output file.
func EnsureIgnoreFiles(dir, filename string) ([]string, []string, error) {
	entry, err := normalizeIgnoreEntry(dir, filename)
	if err != nil {
		return nil, nil, err
	}

	var written []string
	var warnings []string

	if updated, err := ensureIgnoreFile(filepath.Join(dir, ".gitignore"), []string{entry}); err != nil {
		warnings = append(warnings, fmt.Sprintf(".gitignore: %v", err))
	} else if updated {
		written = append(written, ".gitignore")
	}

	aiPatterns := uniqueIgnorePatterns(entry)
	aiFiles := []string{".cursorignore", ".clineignore", ".codeiumignore"}
	for _, name := range aiFiles {
		if updated, err := ensureIgnoreFile(filepath.Join(dir, name), aiPatterns); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", name, err))
		} else if updated {
			written = append(written, name)
		}
	}

	gitInfo := filepath.Join(dir, ".git", "info")
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		if mkErr := os.MkdirAll(gitInfo, 0755); mkErr != nil {
			warnings = append(warnings, fmt.Sprintf(".git/info/exclude: %v", mkErr))
		} else if updated, err := ensureIgnoreFile(filepath.Join(gitInfo, "exclude"), []string{entry}); err != nil {
			warnings = append(warnings, fmt.Sprintf(".git/info/exclude: %v", err))
		} else if updated {
			written = append(written, filepath.Join(".git", "info", "exclude"))
		}
	} else if !os.IsNotExist(err) {
		warnings = append(warnings, fmt.Sprintf(".git/info/exclude: %v", err))
	}

	return written, warnings, nil
}

func normalizeIgnoreEntry(dir, filename string) (string, error) {
	if filename == "" {
		filename = ".env.local"
	}
	entry := filename
	if filepath.IsAbs(entry) {
		rel, err := filepath.Rel(dir, entry)
		if err != nil {
			return "", fmt.Errorf("normalize ignore entry: %w", err)
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("ignore entry must be within project directory")
		}
		entry = rel
	}
	entry = filepath.Clean(entry)
	entry = filepath.ToSlash(entry)
	return entry, nil
}

func uniqueIgnorePatterns(entry string) []string {
	patterns := []string{entry, ".env*"}
	seen := map[string]struct{}{}
	var out []string
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

func ensureIgnoreFile(path string, entries []string) (updated bool, err error) {
	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}

	lines := splitLines(string(content))
	existing := map[string]struct{}{}
	for _, line := range lines {
		existing[line] = struct{}{}
	}

	var missing []string
	for _, entry := range entries {
		if _, ok := existing[entry]; !ok {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 {
		return false, nil
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return false, err
	}
	defer func() {
		if cerr := f.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("close %s: %w", path, cerr)
		}
	}()

	writeLn := func(args ...any) error {
		if _, werr := fmt.Fprintln(f, args...); werr != nil {
			return fmt.Errorf("write %s: %w", path, werr)
		}
		return nil
	}

	if len(content) > 0 && content[len(content)-1] != '\n' {
		if err := writeLn(); err != nil {
			return false, err
		}
	}
	if err := writeLn("# Added by vibevault"); err != nil {
		return false, err
	}
	for _, entry := range missing {
		if err := writeLn(entry); err != nil {
			return false, err
		}
	}
	return true, nil
}
