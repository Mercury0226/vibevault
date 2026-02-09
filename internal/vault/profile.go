package vault

import (
	"database/sql"
	"fmt"
	"time"
)

// Profile represents a named collection of secrets with env var mappings.
type Profile struct {
	Name      string         `json:"name"`
	Entries   []ProfileEntry `json:"entries,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// ProfileEntry maps a secret to an environment variable name within a profile.
type ProfileEntry struct {
	SecretName string `json:"secret_name"`
	EnvVar     string `json:"env_var"`
}

// CreateProfile creates a new profile.
func (s *Store) CreateProfile(name string) error {
	_, err := s.db.Exec(`INSERT INTO profiles (name) VALUES (?)`, name)
	if err != nil {
		return fmt.Errorf("create profile %q: %w", name, err)
	}
	return nil
}

// AddProfileEntry adds a secret-to-env-var mapping to a profile.
func (s *Store) AddProfileEntry(profileName, secretName, envVar string) error {
	// Verify profile exists
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM profiles WHERE name = ?`, profileName).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("profile %q not found", profileName)
	}

	// Verify secret exists
	err = s.db.QueryRow(`SELECT COUNT(*) FROM secrets WHERE name = ?`, secretName).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("secret %q not found", secretName)
	}

	_, err = s.db.Exec(`
		INSERT INTO profile_entries (profile_name, secret_name, env_var)
		VALUES (?, ?, ?)
		ON CONFLICT(profile_name, secret_name) DO UPDATE SET env_var = excluded.env_var
	`, profileName, secretName, envVar)
	if err != nil {
		return fmt.Errorf("add entry to profile: %w", err)
	}
	return nil
}

// RemoveProfileEntry removes a secret mapping from a profile.
func (s *Store) RemoveProfileEntry(profileName, secretName string) error {
	res, err := s.db.Exec(`DELETE FROM profile_entries WHERE profile_name = ? AND secret_name = ?`, profileName, secretName)
	if err != nil {
		return fmt.Errorf("remove profile entry: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("remove profile entry rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("entry %q not found in profile %q", secretName, profileName)
	}
	return nil
}

// GetProfile returns a profile with all its entries.
func (s *Store) GetProfile(name string) (*Profile, error) {
	var p Profile
	err := s.db.QueryRow(`SELECT name, created_at FROM profiles WHERE name = ?`, name).
		Scan(&p.Name, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("profile %q not found", name)
	}
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}

	rows, err := s.db.Query(`SELECT secret_name, env_var FROM profile_entries WHERE profile_name = ? ORDER BY secret_name`, name)
	if err != nil {
		return nil, fmt.Errorf("get profile entries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var e ProfileEntry
		if err := rows.Scan(&e.SecretName, &e.EnvVar); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		p.Entries = append(p.Entries, e)
	}
	return &p, rows.Err()
}

// ListProfiles returns all profile names.
func (s *Store) ListProfiles() ([]Profile, error) {
	rows, err := s.db.Query(`SELECT name, created_at FROM profiles ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	defer rows.Close()

	var profiles []Profile
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.Name, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan profile: %w", err)
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

// DeleteProfile deletes a profile and its entries.
func (s *Store) DeleteProfile(name string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM profile_entries WHERE profile_name = ?`, name); err != nil {
		return fmt.Errorf("delete profile entries: %w", err)
	}

	res, err := tx.Exec(`DELETE FROM profiles WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete profile rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("profile %q not found", name)
	}

	return tx.Commit()
}

// FindProfilesUsingSecret returns the names of profiles that reference the given secret.
func (s *Store) FindProfilesUsingSecret(secretName string) ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT profile_name FROM profile_entries WHERE secret_name = ? ORDER BY profile_name`, secretName)
	if err != nil {
		return nil, fmt.Errorf("find profiles using secret: %w", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan profile name: %w", err)
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// ResolveProfiles resolves a list of profile names into a flat env var -> secret name map.
func (s *Store) ResolveProfiles(profileNames []string) (map[string]string, error) {
	if len(profileNames) == 0 {
		return nil, fmt.Errorf("no profiles provided")
	}
	seen := map[string]struct{}{}
	envMap := make(map[string]string) // env_var -> secret_name
	for _, pName := range profileNames {
		if err := ValidateProfileName(pName); err != nil {
			return nil, err
		}
		if _, ok := seen[pName]; ok {
			return nil, fmt.Errorf("duplicate profile name %q", pName)
		}
		seen[pName] = struct{}{}
		p, err := s.GetProfile(pName)
		if err != nil {
			return nil, err
		}
		for _, e := range p.Entries {
			envMap[e.EnvVar] = e.SecretName
		}
	}
	return envMap, nil
}

// ResolveEnvValues resolves profile names to env var -> decrypted value map.
func (s *Store) ResolveEnvValues(profileNames []string) (map[string]string, error) {
	envMap, err := s.ResolveProfiles(profileNames)
	if err != nil {
		return nil, err
	}

	if err := s.RequireUnlocked(); err != nil {
		return nil, err
	}

	result := make(map[string]string, len(envMap))
	for envVar, secretName := range envMap {
		val, err := s.GetSecretValue(secretName)
		if err != nil {
			return nil, fmt.Errorf("resolve %s (%s): %w", envVar, secretName, err)
		}
		result[envVar] = val
	}
	return result, nil
}
