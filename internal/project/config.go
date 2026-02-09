package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	// ConfigFileName is the preferred project config file name.
	ConfigFileName = "vibevault.toml"
	// LegacyConfigFileName is the old name, still supported for backward compat.
	LegacyConfigFileName = "vibekey.toml"
)

// Config represents the project-level vibevault.toml (or vibekey.toml) file.
// This file is safe to commit -- it never contains secret values.
type Config struct {
	// VibevaultSection is the new canonical section.
	VibevaultSection VibeKeySection `toml:"vibevault"`
	// VibeKey is the legacy section kept for backward compatibility.
	VibeKey      VibeKeySection    `toml:"vibekey"`
	EnvOverrides map[string]string `toml:"env_overrides,omitempty"`
	ExtraSecrets map[string]string `toml:"extra_secrets,omitempty"`
}

// VibeKeySection holds the core project config.
type VibeKeySection struct {
	Profiles []string `toml:"profiles"`
}

// EffectiveProfiles returns profiles from the new [vibevault] section if present,
// otherwise falls back to the legacy [vibekey] section.
func (c *Config) EffectiveProfiles() []string {
	if len(c.VibevaultSection.Profiles) > 0 {
		return c.VibevaultSection.Profiles
	}
	return c.VibeKey.Profiles
}

// Normalize populates the canonical VibevaultSection from legacy if needed,
// so callers can always read VibevaultSection. It also back-fills VibeKey
// so existing code referencing cfg.VibeKey.Profiles still works.
func (c *Config) Normalize() {
	profiles := c.EffectiveProfiles()
	c.VibevaultSection.Profiles = profiles
	c.VibeKey.Profiles = profiles
}

// FindConfig searches for vibevault.toml (preferred) or vibekey.toml starting from dir and walking up.
func FindConfig(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {
		// Prefer the new name.
		candidate := filepath.Join(dir, ConfigFileName)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		// Fallback to the legacy name.
		legacy := filepath.Join(dir, LegacyConfigFileName)
		if _, err := os.Stat(legacy); err == nil {
			return legacy, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s not found (searched up from current directory)\n\nRun 'vibevault link --profiles <names>' to create one", ConfigFileName)
}

// LoadConfig loads and parses a vibevault.toml (or vibekey.toml) file.
func LoadConfig(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.Normalize()
	return &cfg, nil
}

// LoadConfigFromDir finds and loads config from the given directory (or parent).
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

// WriteConfig writes a vibevault.toml to the given directory.
func WriteConfig(dir string, cfg *Config) (path string, err error) {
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
	// Always ensure the canonical section is populated.
	cfg.Normalize()

	path = filepath.Join(dir, ConfigFileName)
	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create %s: %w", path, err)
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

	// Write a helpful header comment
	if err := writeLn("# VibeVault project configuration"); err != nil {
		return "", err
	}
	if err := writeLn("# This file is safe to commit -- it contains NO secret values."); err != nil {
		return "", err
	}
	if err := writeLn("# See: https://github.com/Mercury0226/vibevault"); err != nil {
		return "", err
	}
	if err := writeLn(); err != nil {
		return "", err
	}

	// Write only the [vibevault] section (not the legacy [vibekey] one).
	type writeConfig struct {
		Vibevault    VibeKeySection    `toml:"vibevault"`
		EnvOverrides map[string]string `toml:"env_overrides,omitempty"`
		ExtraSecrets map[string]string `toml:"extra_secrets,omitempty"`
	}
	wc := writeConfig{
		Vibevault:    cfg.VibevaultSection,
		EnvOverrides: cfg.EnvOverrides,
		ExtraSecrets: cfg.ExtraSecrets,
	}

	enc := toml.NewEncoder(f)
	if err := enc.Encode(wc); err != nil {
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
