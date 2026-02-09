package vault

import (
	"fmt"
	"sort"

	"github.com/Mercury0226/vibevault/internal/project"
)

// EnvDiffResult holds the result of comparing project needs vs vault contents.
type EnvDiffResult struct {
	Matched []EnvDiffEntry `json:"matched"` // secrets that exist in vault
	Missing []EnvDiffEntry `json:"missing"` // secrets needed but not in vault
	Extra   []string       `json:"extra"`   // secrets in vault not needed by project
}

// EnvDiffEntry represents a single env var -> secret mapping.
type EnvDiffEntry struct {
	EnvVar     string `json:"env"`
	SecretName string `json:"secret"`
}

// DiffProjectEnv compares what a project needs vs what's in the vault.
// Does not decrypt any values.
func (s *Store) DiffProjectEnv(cfg *project.Config) (*EnvDiffResult, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	result := &EnvDiffResult{}

	// Collect all needed env vars from profiles
	needed := make(map[string]string) // envVar -> secretName
	for _, profileName := range cfg.VibeKey.Profiles {
		envMap, err := s.ResolveProfiles([]string{profileName})
		if err != nil {
			// Profile may not exist
			continue
		}
		for envVar, secretName := range envMap {
			needed[envVar] = secretName
		}
	}

	// Apply overrides
	for secretName, newEnvVar := range cfg.EnvOverrides {
		for oldEnv, sn := range needed {
			if sn == secretName {
				delete(needed, oldEnv)
				needed[newEnvVar] = secretName
				break
			}
		}
	}

	// Add extra secrets
	for secretName, envVar := range cfg.ExtraSecrets {
		needed[envVar] = secretName
	}

	// Check which needed secrets exist
	neededSecrets := make(map[string]bool)
	for envVar, secretName := range needed {
		neededSecrets[secretName] = true
		exists, _ := s.SecretExists(secretName)
		entry := EnvDiffEntry{EnvVar: envVar, SecretName: secretName}
		if exists {
			result.Matched = append(result.Matched, entry)
		} else {
			result.Missing = append(result.Missing, entry)
		}
	}

	// Find extra secrets not needed by the project
	allSecrets, err := s.ListSecrets()
	if err == nil {
		for _, sec := range allSecrets {
			if !neededSecrets[sec.Name] {
				result.Extra = append(result.Extra, sec.Name)
			}
		}
	}

	// Sort for deterministic output
	sort.Slice(result.Matched, func(i, j int) bool { return result.Matched[i].EnvVar < result.Matched[j].EnvVar })
	sort.Slice(result.Missing, func(i, j int) bool { return result.Missing[i].EnvVar < result.Missing[j].EnvVar })
	sort.Strings(result.Extra)

	return result, nil
}

// ResolveProjectEnv resolves a project config into env var -> value mappings.
func (s *Store) ResolveProjectEnv(cfg *project.Config) (map[string]string, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}
	if len(cfg.VibeKey.Profiles) == 0 {
		return nil, fmt.Errorf("no profiles linked (run 'vibevault link --profiles <names>')")
	}

	envValues, err := s.ResolveEnvValues(cfg.VibeKey.Profiles)
	if err != nil {
		return nil, err
	}

	if len(cfg.EnvOverrides) > 0 {
		envMap, err := s.ResolveProfiles(cfg.VibeKey.Profiles)
		if err != nil {
			return nil, err
		}
		secretToEnv := make(map[string]string, len(envMap))
		for envVar, secretName := range envMap {
			secretToEnv[secretName] = envVar
		}
		for secretName, newEnvVar := range cfg.EnvOverrides {
			if err := ValidateSecretName(secretName); err != nil {
				return nil, err
			}
			if err := ValidateEnvVarName(newEnvVar); err != nil {
				return nil, err
			}
			oldEnvVar, ok := secretToEnv[secretName]
			if !ok {
				return nil, fmt.Errorf("override references unknown secret %q", secretName)
			}
			if val, ok := envValues[oldEnvVar]; ok {
				delete(envValues, oldEnvVar)
				envValues[newEnvVar] = val
			}
		}
	}

	if len(cfg.ExtraSecrets) > 0 {
		for secretName, envVar := range cfg.ExtraSecrets {
			if err := ValidateSecretName(secretName); err != nil {
				return nil, err
			}
			if err := ValidateEnvVarName(envVar); err != nil {
				return nil, err
			}
			val, err := s.GetSecretValue(secretName)
			if err != nil {
				return nil, fmt.Errorf("extra secret %s: %w", secretName, err)
			}
			envValues[envVar] = val
		}
	}

	return envValues, nil
}
