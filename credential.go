package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Credential represents a single Firefox password entry from CSV export
type Credential struct {
	URL                 string // url column
	Username            string // username column
	Password            string // password column (plaintext in CSV)
	HTTPRealm           string // httpRealm column
	FormActionOrigin    string // formActionOrigin column
	GUID                string // guid column
	TimeCreated         int64  // timeCreated column (ms since epoch)
	TimeLastUsed        int64  // timeLastUsed column (ms since epoch)
	TimePasswordChanged int64  // timePasswordChanged column (ms since epoch)
}

// CredentialDB represents a collection of credentials from CSV
type CredentialDB struct {
	Credentials []Credential
}

// Key returns a unique identifier for this credential
// Format: url|username|formActionOrigin
func (c *Credential) Key() string {
	return fmt.Sprintf("%s|%s|%s", c.URL, c.Username, c.FormActionOrigin)
}

// CoreEquals checks if two credentials have the same core data
// (url, username, password)
func (c *Credential) CoreEquals(other *Credential) bool {
	return c.URL == other.URL &&
		c.Username == other.Username &&
		c.Password == other.Password &&
		c.FormActionOrigin == other.FormActionOrigin
}

// MetadataEquals checks if metadata is identical
func (c *Credential) MetadataEquals(other *Credential) bool {
	return c.TimeCreated == other.TimeCreated &&
		c.TimeLastUsed == other.TimeLastUsed &&
		c.TimePasswordChanged == other.TimePasswordChanged
}

// PasswordEquals checks if just the password matches
func (c *Credential) PasswordEquals(other *Credential) bool {
	return c.Password == other.Password
}

// MergeMetadata merges metadata from another credential, taking the most recent values
func (c *Credential) MergeMetadata(other *Credential) {
	// Keep earliest creation time
	if other.TimeCreated < c.TimeCreated && other.TimeCreated > 0 {
		c.TimeCreated = other.TimeCreated
	}

	// Keep latest last used time
	if other.TimeLastUsed > c.TimeLastUsed {
		c.TimeLastUsed = other.TimeLastUsed
	}

	// Keep latest password change time
	if other.TimePasswordChanged > c.TimePasswordChanged {
		c.TimePasswordChanged = other.TimePasswordChanged
	}
}

// FormatTime formats a Firefox timestamp (ms since epoch) to a human-readable string
func FormatTime(ms int64) string {
	if ms == 0 {
		return "never"
	}
	t := time.Unix(ms/1000, 0)
	return t.Format("2006-01-02")
}

// LoadCredentialFile loads and parses a Firefox CSV export file
func LoadCredentialFile(path string) (*CredentialDB, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Firefox CSV uses non-standard quoting, LazyQuotes allows parsing it
	reader.LazyQuotes = true

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}

	// Map header to column indices
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	// Read all records
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading CSV: %w", err)
	}

	db := &CredentialDB{
		Credentials: make([]Credential, 0, len(records)),
	}

	for i, record := range records {
		if len(record) != len(header) {
			return nil, fmt.Errorf("line %d: column count mismatch", i+2)
		}

		cred := Credential{
			URL:              getCol(record, colMap, "url"),
			Username:         getCol(record, colMap, "username"),
			Password:         getCol(record, colMap, "password"),
			HTTPRealm:        getCol(record, colMap, "httpRealm"),
			FormActionOrigin: getCol(record, colMap, "formActionOrigin"),
			GUID:             getCol(record, colMap, "guid"),
		}

		// Parse timestamps - return error if non-empty value can't be parsed
		if val := getCol(record, colMap, "timeCreated"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid timeCreated value %q: %w", i+2, val, err)
			}
			cred.TimeCreated = parsed
		}
		if val := getCol(record, colMap, "timeLastUsed"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid timeLastUsed value %q: %w", i+2, val, err)
			}
			cred.TimeLastUsed = parsed
		}
		if val := getCol(record, colMap, "timePasswordChanged"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid timePasswordChanged value %q: %w", i+2, val, err)
			}
			cred.TimePasswordChanged = parsed
		}

		db.Credentials = append(db.Credentials, cred)
	}

	return db, nil
}

// getCol safely gets a column value by name
func getCol(record []string, colMap map[string]int, name string) string {
	if idx, ok := colMap[name]; ok && idx < len(record) {
		return record[idx]
	}
	return ""
}

// SaveCredentialFile saves a CredentialDB to a CSV file in Firefox format
func SaveCredentialFile(path string, db *CredentialDB, cfg Config) error {
	// Sort if requested
	if cfg.Sort {
		sort.Slice(db.Credentials, func(i, j int) bool {
			// Sort by URL first
			if db.Credentials[i].URL != db.Credentials[j].URL {
				return db.Credentials[i].URL < db.Credentials[j].URL
			}
			// Then by username
			return db.Credentials[i].Username < db.Credentials[j].Username
		})
	}

	// Create backup
	backupPath := path + ".bak." + time.Now().Format("20060102-150405")
	if err := copyFile(path, backupPath); err != nil {
		return fmt.Errorf("creating backup: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return writeFirefoxCSV(file, db.Credentials)
}

// writeFirefoxCSV writes credentials in Firefox's exact CSV format
// Firefox quirks:
// - CRLF line endings (\r\n)
// - All fields quoted EXCEPT httpRealm when empty (just ,,)
// - Header fields are quoted
func writeFirefoxCSV(w *os.File, credentials []Credential) error {
	const (
		newline = "\r\n"
		sep     = ","
	)

	// Write fixed Firefox header
	header := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"" + newline
	if _, err := w.Write([]byte(header)); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	// Write credentials
	for _, cred := range credentials {
		fields := []string{
			cred.URL,
			cred.Username,
			cred.Password,
			cred.HTTPRealm,
			cred.FormActionOrigin,
			cred.GUID,
			fmt.Sprintf("%d", cred.TimeCreated),
			fmt.Sprintf("%d", cred.TimeLastUsed),
			fmt.Sprintf("%d", cred.TimePasswordChanged),
		}

		for i, field := range fields {
			if i > 0 {
				if _, err := w.Write([]byte(sep)); err != nil {
					return fmt.Errorf("writing separator: %w", err)
				}
			}

			// httpRealm (field 3, i==3) is NOT quoted when empty
			if i == 3 && field == "" {
				continue // just write ,,
			}

			// All other fields are quoted, escape internal quotes with ""
			quoted := "\"" + strings.ReplaceAll(field, "\"", "\"\"") + "\""
			if _, err := w.Write([]byte(quoted)); err != nil {
				return fmt.Errorf("writing field: %w", err)
			}
		}

		// Always use CRLF
		if _, err := w.Write([]byte(newline)); err != nil {
			return fmt.Errorf("writing newline: %w", err)
		}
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
