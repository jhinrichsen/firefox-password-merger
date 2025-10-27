package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Login represents a single Firefox password entry
type Login struct {
	ID                    int    `json:"id"`
	Hostname              string `json:"hostname"`
	HTTPRealm             string `json:"httpRealm"`
	FormSubmitURL         string `json:"formSubmitURL"`
	UsernameField         string `json:"usernameField"`
	PasswordField         string `json:"passwordField"`
	EncryptedUsername     string `json:"encryptedUsername"`
	EncryptedPassword     string `json:"encryptedPassword"`
	GUID                  string `json:"guid"`
	EncType               int    `json:"encType"`
	TimeCreated           int64  `json:"timeCreated"`
	TimeLastUsed          int64  `json:"timeLastUsed"`
	TimePasswordChanged   int64  `json:"timePasswordChanged"`
	TimesUsed             int    `json:"timesUsed"`
	UsernameValue         string `json:"username,omitempty"` // For exports
	PasswordValue         string `json:"password,omitempty"` // For exports
}

// LoginDB represents the Firefox logins.json structure
type LoginDB struct {
	NextID             int     `json:"nextId"`
	Logins             []Login `json:"logins"`
	PotentiallyVulnerable []struct{} `json:"potentiallyVulnerablePasswords,omitempty"`
	DismissedBreachAlerts struct{} `json:"dismissedBreachAlertsByLoginGUID,omitempty"`
	Version            int     `json:"version"`
}

// Key returns a unique identifier for this login
// Format: hostname|username|formSubmitURL
func (l *Login) Key() string {
	username := l.UsernameValue
	if username == "" {
		username = l.EncryptedUsername
	}
	return fmt.Sprintf("%s|%s|%s", l.Hostname, username, l.FormSubmitURL)
}

// CoreEquals checks if two logins have the same core credentials
// (hostname, username, password)
func (l *Login) CoreEquals(other *Login) bool {
	return l.Hostname == other.Hostname &&
		l.EncryptedUsername == other.EncryptedUsername &&
		l.EncryptedPassword == other.EncryptedPassword &&
		l.FormSubmitURL == other.FormSubmitURL
}

// MetadataEquals checks if metadata is identical
func (l *Login) MetadataEquals(other *Login) bool {
	return l.TimeCreated == other.TimeCreated &&
		l.TimeLastUsed == other.TimeLastUsed &&
		l.TimePasswordChanged == other.TimePasswordChanged &&
		l.TimesUsed == other.TimesUsed
}

// PasswordEquals checks if just the password matches
func (l *Login) PasswordEquals(other *Login) bool {
	return l.EncryptedPassword == other.EncryptedPassword
}

// MergeMetadata merges metadata from another login, taking the most recent values
func (l *Login) MergeMetadata(other *Login) {
	// Keep earliest creation time
	if other.TimeCreated < l.TimeCreated && other.TimeCreated > 0 {
		l.TimeCreated = other.TimeCreated
	}

	// Keep latest last used time
	if other.TimeLastUsed > l.TimeLastUsed {
		l.TimeLastUsed = other.TimeLastUsed
	}

	// Keep latest password change time
	if other.TimePasswordChanged > l.TimePasswordChanged {
		l.TimePasswordChanged = other.TimePasswordChanged
	}

	// Sum usage counts
	l.TimesUsed += other.TimesUsed
}

// FormatTime formats a Firefox timestamp (ms since epoch) to a human-readable string
func FormatTime(ms int64) string {
	if ms == 0 {
		return "never"
	}
	t := time.Unix(ms/1000, 0)
	return t.Format("2006-01-02")
}

// LoadLoginFile loads and parses a Firefox logins.json file
func LoadLoginFile(path string) (*LoginDB, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var db LoginDB
	if err := json.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}

	return &db, nil
}

// SaveLoginFile saves a LoginDB to a file
func SaveLoginFile(path string, db *LoginDB) error {
	// Create backup
	backupPath := path + ".bak." + time.Now().Format("20060102-150405")
	if err := copyFile(path, backupPath); err != nil {
		return fmt.Errorf("creating backup: %w", err)
	}

	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}

	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0600)
}
