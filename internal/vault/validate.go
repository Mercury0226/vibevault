package vault

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	minTTL = time.Minute
	maxTTL = 24 * time.Hour
)

var (
	secretNameRegex  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9][A-Za-z0-9_-]*)+$`)
	profileNameRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	envVarRegex      = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
)

// ValidateSecretName ensures secret names follow dot notation (service.key_name).
func ValidateSecretName(name string) error {
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	if !secretNameRegex.MatchString(name) {
		return fmt.Errorf("invalid secret name %q (expected dot notation like service.key_name)", name)
	}
	return nil
}

// ValidateProfileName ensures profile names are simple identifiers.
func ValidateProfileName(name string) error {
	if name == "" {
		return fmt.Errorf("profile name is required")
	}
	if !profileNameRegex.MatchString(name) {
		return fmt.Errorf("invalid profile name %q (allowed: letters, numbers, underscore, dash)", name)
	}
	return nil
}

// ValidateEnvVarName ensures environment variable names are uppercase with underscores.
func ValidateEnvVarName(name string) error {
	if name == "" {
		return fmt.Errorf("env var name is required")
	}
	if !envVarRegex.MatchString(name) {
		return fmt.Errorf("invalid env var name %q (expected [A-Z_][A-Z0-9_]*)", name)
	}
	return nil
}

// EnvVarToSecretName converts an env var name to dot-notation secret name.
// Example: OPENAI_API_KEY -> openai.api_key, SUPABASE_URL -> supabase.url
// It splits on the first underscore group as a heuristic for service.key separation.
func EnvVarToSecretName(envVar string) string {
	lower := strings.ToLower(envVar)
	// Try to split into service.key at the first underscore
	idx := strings.Index(lower, "_")
	if idx > 0 && idx < len(lower)-1 {
		return lower[:idx] + "." + lower[idx+1:]
	}
	// Fallback: use as-is with a generic prefix
	return "env." + lower
}

// SecretNameToEnvVar converts a dot-notation secret name to an env var name.
// Example: openai.api_key -> OPENAI_API_KEY
func SecretNameToEnvVar(name string) string {
	result := strings.ToUpper(name)
	result = strings.ReplaceAll(result, ".", "_")
	return result
}

// ValidateTTL ensures unlock TTL is within acceptable bounds.
func ValidateTTL(d time.Duration) error {
	if d <= 0 {
		return fmt.Errorf("ttl must be positive")
	}
	if d < minTTL || d > maxTTL {
		return fmt.Errorf("ttl must be between %s and %s", minTTL, maxTTL)
	}
	return nil
}
