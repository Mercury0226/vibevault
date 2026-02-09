package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const ConfigFileName = "vibekey.toml"

// Config represents the project-level vibekey.toml file.
// This file is safe to commit -- it never contains secret values.
type Config struct {
	VibeKey      VibeKeySection    `toml:"vibekey"`
	EnvOverrides map[string]string `toml:"env_overrides,omitempty"`
	ExtraSecrets map[string]string `toml:"extra_secrets,omitempty"`
}

// VibeKeySection holds the core project config.
type VibeKeySection struct {
	Profiles []string `toml:"profiles"`
}

// FindConfig searches for vibekey.toml starting from dir and walking up.
func FindConfig(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, ConfigFileName)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s not found (searched up from current directory)\n\nRun 'vibekey link --profiles <names>' to create one", ConfigFileName)
}

// LoadConfig loads and parses a vibekey.toml file.
func LoadConfig(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &cfg, nil
}

// LoadConfigFromDir finds and loads vibekey.toml from the given directory (or parent).
func LoadConfigFromDir(dir string) (*Config, string, error) {
	path, err := FindConfig(dir)
	if err != nil {
		return nil, "", err
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		return nil, "", err
	}
	return cfg, path, nil
}

// WriteConfig writes a vibekey.toml to the given directory.
func WriteConfig(dir string, cfg *Config) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("config directory is required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("config directory not found: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("config directory must be a directory")
	}
	if cfg == nil {
		return "", fmt.Errorf("config is required")
	}
	path := filepath.Join(dir, ConfigFileName)
	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()

	// Write a helpful header comment
	fmt.Fprintln(f, "# VibeKey project configuration")
	fmt.Fprintln(f, "# This file is safe to commit -- it contains NO secret values.")
	fmt.Fprintln(f, "# See: https://github.com/Mercury0226/vibekey")
	fmt.Fprintln(f)

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return "", fmt.Errorf("encode %s: %w", path, err)
	}

	return path, nil
}

// EnsureGitignore adds the given entry to .gitignore if not already present.
func EnsureGitignore(dir, entry string) error {
	if entry == "" {
		entry = ".env.local"
	}
	gitignorePath := filepath.Join(dir, ".gitignore")
	_, err := ensureIgnoreFile(gitignorePath, []string{entry})
	if err != nil {
		return fmt.Errorf("update .gitignore: %w", err)
	}
	return nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
