package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestLoadCredentialFile_ValidCSV(t *testing.T) {
	// Create test CSV with Firefox format (CRLF, quoted fields, empty httpRealm)
	csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
		"\"https://example.com\",\"user@example.com\",\"testpass123\",,\"https://example.com/login\",\"{11111111-1111-1111-1111-111111111111}\",\"1338544168000\",\"1729540123000\",\"1725132000000\"\r\n"

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(csvContent)); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	db, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	if len(db.Credentials) != 1 {
		t.Errorf("Expected 1 credential, got %d", len(db.Credentials))
	}

	cred := db.Credentials[0]
	if cred.URL != "https://example.com" {
		t.Errorf("URL mismatch: got %s", cred.URL)
	}
	if cred.Username != "user@example.com" {
		t.Errorf("Username mismatch: got %s", cred.Username)
	}
	if cred.Password != "testpass123" {
		t.Errorf("Password mismatch: got %s", cred.Password)
	}
	if cred.HTTPRealm != "" {
		t.Errorf("HTTPRealm should be empty, got %s", cred.HTTPRealm)
	}
	if cred.TimeCreated != 1338544168000 {
		t.Errorf("TimeCreated mismatch: got %d", cred.TimeCreated)
	}
}

func TestLoadCredentialFile_WithQuotedRealm(t *testing.T) {
	// Test with httpRealm that has a value (should be quoted)
	csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
		"\"https://api.example.com\",\"admin\",\"pass123\",\"Protected Area\",\"https://api.example.com\",\"{22222222-2222-2222-2222-222222222222}\",\"1400000000000\",\"1730000000000\",\"1728000000000\"\r\n"

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte(csvContent))
	tmpfile.Close()

	db, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	if db.Credentials[0].HTTPRealm != "Protected Area" {
		t.Errorf("HTTPRealm mismatch: got %s", db.Credentials[0].HTTPRealm)
	}
}

func TestSaveCredentialFile_FirefoxFormat(t *testing.T) {
	// Create test credential with empty httpRealm
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user@example.com",
				Password:            "testpass123",
				HTTPRealm:           "", // Empty should not be quoted
				FormActionOrigin:    "https://example.com/login",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1338544168000,
				TimeLastUsed:        1729540123000,
				TimePasswordChanged: 1725132000000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	defer os.Remove(tmpfile.Name() + ".bak.*") // Backup cleanup
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	// Read back and verify format
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Check CRLF line endings
	if !bytes.Contains(content, []byte("\r\n")) {
		t.Error("Output should use CRLF line endings")
	}

	// Check that httpRealm is not quoted when empty (should see ,,)
	if !bytes.Contains(content, []byte(",,\"https://example.com/login\"")) {
		t.Error("Empty httpRealm should not be quoted (should be ,,)")
	}

	// Verify we can read it back
	db2, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to read back saved file: %v", err)
	}

	if len(db2.Credentials) != 1 {
		t.Errorf("Expected 1 credential after round-trip, got %d", len(db2.Credentials))
	}

	if db2.Credentials[0].URL != db.Credentials[0].URL {
		t.Error("URL mismatch after round-trip")
	}
}

func TestSaveCredentialFile_WithQuotedRealm(t *testing.T) {
	// Test that httpRealm IS quoted when non-empty
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://api.example.com",
				Username:            "admin",
				Password:            "pass123",
				HTTPRealm:           "Protected Area",
				FormActionOrigin:    "https://api.example.com",
				GUID:                "{22222222-2222-2222-2222-222222222222}",
				TimeCreated:         1400000000000,
				TimeLastUsed:        1730000000000,
				TimePasswordChanged: 1728000000000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Non-empty httpRealm should be quoted
	if !bytes.Contains(content, []byte("\"Protected Area\"")) {
		t.Error("Non-empty httpRealm should be quoted")
	}
}

func TestCredentialKey(t *testing.T) {
	cred := Credential{
		URL:              "https://example.com",
		Username:         "user",
		FormActionOrigin: "https://example.com/login",
	}

	key := cred.Key()
	expected := "https://example.com|user|https://example.com/login"
	if key != expected {
		t.Errorf("Key mismatch: got %s, want %s", key, expected)
	}
}

func TestCredentialCoreEquals(t *testing.T) {
	c1 := Credential{
		URL:              "https://example.com",
		Username:         "user",
		Password:         "pass123",
		FormActionOrigin: "https://example.com/login",
	}

	c2 := c1
	if !c1.CoreEquals(&c2) {
		t.Error("Identical credentials should be CoreEquals")
	}

	c2.Password = "different"
	if c1.CoreEquals(&c2) {
		t.Error("Different passwords should not be CoreEquals")
	}

	c2.Password = c1.Password
	c2.Username = "different"
	if c1.CoreEquals(&c2) {
		t.Error("Different usernames should not be CoreEquals")
	}
}

func TestCredentialMetadataEquals(t *testing.T) {
	c1 := Credential{
		TimeCreated:         1000,
		TimeLastUsed:        2000,
		TimePasswordChanged: 3000,
	}

	c2 := c1
	if !c1.MetadataEquals(&c2) {
		t.Error("Identical metadata should be equal")
	}

	c2.TimeLastUsed = 9999
	if c1.MetadataEquals(&c2) {
		t.Error("Different TimeLastUsed should not be equal")
	}
}

func TestCredentialMergeMetadata(t *testing.T) {
	c1 := Credential{
		TimeCreated:         2000,
		TimeLastUsed:        3000,
		TimePasswordChanged: 4000,
	}

	c2 := Credential{
		TimeCreated:         1000, // Earlier
		TimeLastUsed:        5000, // Later
		TimePasswordChanged: 6000, // Later
	}

	c1.MergeMetadata(&c2)

	if c1.TimeCreated != 1000 {
		t.Errorf("Should keep earliest TimeCreated, got %d", c1.TimeCreated)
	}
	if c1.TimeLastUsed != 5000 {
		t.Errorf("Should keep latest TimeLastUsed, got %d", c1.TimeLastUsed)
	}
	if c1.TimePasswordChanged != 6000 {
		t.Errorf("Should keep latest TimePasswordChanged, got %d", c1.TimePasswordChanged)
	}
}

func TestFormatTime(t *testing.T) {
	tests := []struct {
		ms   int64
		want string
	}{
		{0, "never"},
		{1338544168000, "2012-06-01"},
		{1729540123000, "2024-10-21"},
	}

	for _, tt := range tests {
		got := FormatTime(tt.ms)
		if got != tt.want {
			t.Errorf("FormatTime(%d) = %s, want %s", tt.ms, got, tt.want)
		}
	}
}

func TestLoadCredentialFile_PasswordWithQuotes(t *testing.T) {
	// Test password containing quotes (should be escaped as "")
	csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
		"\"https://example.com\",\"user\",\"pass\"\"with\"\"quotes\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"1000\",\"2000\",\"3000\"\r\n"

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte(csvContent))
	tmpfile.Close()

	db, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	if db.Credentials[0].Password != "pass\"with\"quotes" {
		t.Errorf("Password with quotes not parsed correctly: got %s", db.Credentials[0].Password)
	}
}

func TestLoadCredentialFile_MalformedTimestamp(t *testing.T) {
	tests := []struct {
		name      string
		timeValue string
		wantErr   string
	}{
		{
			name:      "non-numeric timeCreated",
			timeValue: "\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"not-a-number\",\"2000\",\"3000\"\r\n",
			wantErr:   "invalid timeCreated value",
		},
		{
			name:      "non-numeric timeLastUsed",
			timeValue: "\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"1000\",\"invalid\",\"3000\"\r\n",
			wantErr:   "invalid timeLastUsed value",
		},
		{
			name:      "non-numeric timePasswordChanged",
			timeValue: "\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"1000\",\"2000\",\"bad\"\r\n",
			wantErr:   "invalid timePasswordChanged value",
		},
		{
			name:      "float value for timestamp",
			timeValue: "\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"123.456\",\"2000\",\"3000\"\r\n",
			wantErr:   "invalid timeCreated value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" + tt.timeValue

			tmpfile, err := os.CreateTemp("", "test_*.csv")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(tmpfile.Name())

			tmpfile.Write([]byte(csvContent))
			tmpfile.Close()

			_, err = LoadCredentialFile(tmpfile.Name())
			if err == nil {
				t.Errorf("Expected error for malformed timestamp, got nil")
			} else if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

func TestLoadCredentialFile_EmptyTimestampsOK(t *testing.T) {
	// Empty timestamps should be allowed (set to 0)
	csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
		"\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"\",\"\",\"\"\r\n"

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte(csvContent))
	tmpfile.Close()

	db, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("Empty timestamps should be allowed, got error: %v", err)
	}

	cred := db.Credentials[0]
	if cred.TimeCreated != 0 || cred.TimeLastUsed != 0 || cred.TimePasswordChanged != 0 {
		t.Errorf("Expected all timestamps to be 0 for empty values, got: created=%d, used=%d, changed=%d",
			cred.TimeCreated, cred.TimeLastUsed, cred.TimePasswordChanged)
	}
}

// ============================================================================
// Firefox CSV Format Quirks Tests
// ============================================================================
// These tests explicitly verify Firefox's non-standard CSV format quirks

func TestFirefoxCSVQuirks_CRLF_LineEndings(t *testing.T) {
	// Firefox uses CRLF (\r\n) line endings regardless of platform
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user",
				Password:            "pass",
				HTTPRealm:           "",
				FormActionOrigin:    "https://example.com",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Verify CRLF line endings
	if !bytes.Contains(content, []byte("\r\n")) {
		t.Error("Firefox CSV must use CRLF (\\r\\n) line endings")
	}

	// Verify no LF-only line endings
	lines := bytes.Split(content, []byte("\n"))
	for i, line := range lines[:len(lines)-1] { // Skip last empty line after final \n
		if !bytes.HasSuffix(line, []byte("\r")) {
			t.Errorf("Line %d should end with CR before LF: %q", i, line)
		}
	}
}

func TestFirefoxCSVQuirks_EmptyHttpRealm_Unquoted(t *testing.T) {
	// Empty httpRealm field should NOT be quoted (just ,,)
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user",
				Password:            "pass",
				HTTPRealm:           "", // Empty
				FormActionOrigin:    "https://example.com",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Empty httpRealm should appear as ,, (not ,"",)
	if !bytes.Contains(content, []byte("\"pass\",,\"https://example.com\"")) {
		t.Error("Empty httpRealm should be unquoted: expected ,,")
		t.Logf("Content: %s", content)
	}

	// Should NOT contain quoted empty string for httpRealm
	if bytes.Contains(content, []byte("\"\",\"https://example.com\"")) {
		t.Error("Empty httpRealm should NOT be quoted as \"\"")
	}
}

func TestFirefoxCSVQuirks_NonEmptyHttpRealm_Quoted(t *testing.T) {
	// Non-empty httpRealm field SHOULD be quoted
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://api.example.com",
				Username:            "admin",
				Password:            "pass",
				HTTPRealm:           "Protected Area", // Non-empty
				FormActionOrigin:    "https://api.example.com",
				GUID:                "{22222222-2222-2222-2222-222222222222}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Non-empty httpRealm should be quoted
	if !bytes.Contains(content, []byte("\"Protected Area\"")) {
		t.Error("Non-empty httpRealm should be quoted")
		t.Logf("Content: %s", content)
	}
}

func TestFirefoxCSVQuirks_LazyQuotes_Parsing(t *testing.T) {
	// Firefox CSV can have non-standard quoting that requires LazyQuotes
	// This test verifies we can parse files with inconsistent quoting
	csvContent := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
		"\"https://example.com\",\"user\",\"pass\",,\"https://example.com\",\"{11111111-1111-1111-1111-111111111111}\",\"1000\",\"2000\",\"3000\"\r\n"

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(csvContent)); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	// Should parse successfully with LazyQuotes
	db, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile with LazyQuotes should succeed: %v", err)
	}

	if len(db.Credentials) != 1 {
		t.Errorf("Expected 1 credential, got %d", len(db.Credentials))
	}

	if db.Credentials[0].HTTPRealm != "" {
		t.Errorf("Empty httpRealm should parse as empty string, got %q", db.Credentials[0].HTTPRealm)
	}
}

func TestFirefoxCSVQuirks_QuoteEscaping(t *testing.T) {
	// Quotes within fields should be escaped as ""
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user",
				Password:            "pass\"with\"quotes", // Contains quotes
				HTTPRealm:           "Realm \"Special\"",
				FormActionOrigin:    "https://example.com",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Internal quotes should be escaped as ""
	if !bytes.Contains(content, []byte("\"pass\"\"with\"\"quotes\"")) {
		t.Error("Quotes in password should be escaped as double quotes")
		t.Logf("Content: %s", content)
	}

	if !bytes.Contains(content, []byte("\"Realm \"\"Special\"\"\"")) {
		t.Error("Quotes in httpRealm should be escaped as double quotes")
		t.Logf("Content: %s", content)
	}

	// Verify round-trip
	db2, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	if db2.Credentials[0].Password != "pass\"with\"quotes" {
		t.Errorf("Password quotes not preserved: got %q", db2.Credentials[0].Password)
	}

	if db2.Credentials[0].HTTPRealm != "Realm \"Special\"" {
		t.Errorf("HTTPRealm quotes not preserved: got %q", db2.Credentials[0].HTTPRealm)
	}
}

func TestFirefoxCSVQuirks_AllFieldsQuoted(t *testing.T) {
	// All fields except empty httpRealm should be quoted
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user",
				Password:            "pass",
				HTTPRealm:           "",
				FormActionOrigin:    "https://example.com",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	contentStr := string(content)
	lines := strings.Split(contentStr, "\r\n")

	if len(lines) < 2 {
		t.Fatal("Expected at least header and data line")
	}

	// Check header is fully quoted
	header := lines[0]
	expectedHeader := "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\""
	if header != expectedHeader {
		t.Errorf("Header not properly quoted:\nGot:  %s\nWant: %s", header, expectedHeader)
	}

	// Check data line has all fields quoted except empty httpRealm
	dataLine := lines[1]
	expectedFields := []string{
		"\"https://example.com\"",
		"\"user\"",
		"\"pass\"",
		"", // Empty httpRealm - not quoted
		"\"https://example.com\"",
		"\"{11111111-1111-1111-1111-111111111111}\"",
		"\"1000\"",
		"\"2000\"",
		"\"3000\"",
	}

	expectedData := strings.Join(expectedFields, ",")
	if dataLine != expectedData {
		t.Errorf("Data line not properly quoted:\nGot:  %s\nWant: %s", dataLine, expectedData)
	}
}

// ============================================================================
// End Firefox CSV Format Quirks Tests
// ============================================================================

func TestSaveAndLoadRoundTrip(t *testing.T) {
	// Test complete round-trip with various edge cases
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user1",
				Password:            "simple",
				HTTPRealm:           "",
				FormActionOrigin:    "https://example.com/login",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
			{
				URL:                 "https://api.example.com",
				Username:            "admin",
				Password:            "pass\"with\"quotes",
				HTTPRealm:           "Protected Area",
				FormActionOrigin:    "https://api.example.com",
				GUID:                "{22222222-2222-2222-2222-222222222222}",
				TimeCreated:         4000,
				TimeLastUsed:        5000,
				TimePasswordChanged: 6000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	// Save
	if err := SaveCredentialFile(tmpfile.Name(), db, Config{}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	// Load back
	db2, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	// Verify
	if len(db2.Credentials) != len(db.Credentials) {
		t.Fatalf("Credential count mismatch: got %d, want %d", len(db2.Credentials), len(db.Credentials))
	}

	for i := range db.Credentials {
		orig := &db.Credentials[i]
		loaded := &db2.Credentials[i]

		if !orig.CoreEquals(loaded) {
			t.Errorf("Credential %d: CoreEquals failed", i)
		}
		if !orig.MetadataEquals(loaded) {
			t.Errorf("Credential %d: MetadataEquals failed", i)
		}
	}
}

func TestSaveCredentialFile_Sorting(t *testing.T) {
	// Create unsorted credentials
	db := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://www.zzz.com",
				Username:            "user1",
				Password:            "pass1",
				FormActionOrigin:    "https://www.zzz.com",
				GUID:                "{11111111-1111-1111-1111-111111111111}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
			{
				URL:                 "https://www.aaa.com",
				Username:            "zuser",
				Password:            "pass2",
				FormActionOrigin:    "https://www.aaa.com",
				GUID:                "{22222222-2222-2222-2222-222222222222}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
			{
				URL:                 "https://www.aaa.com",
				Username:            "auser",
				Password:            "pass3",
				FormActionOrigin:    "https://www.aaa.com",
				GUID:                "{33333333-3333-3333-3333-333333333333}",
				TimeCreated:         1000,
				TimeLastUsed:        2000,
				TimePasswordChanged: 3000,
			},
		},
	}

	tmpfile, err := os.CreateTemp("", "test_sort_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	// Save with sorting enabled
	if err := SaveCredentialFile(tmpfile.Name(), db, Config{Sort: true}); err != nil {
		t.Fatalf("SaveCredentialFile failed: %v", err)
	}

	// Load back
	loaded, err := LoadCredentialFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadCredentialFile failed: %v", err)
	}

	// Verify sorting: should be sorted by URL, then username
	expected := []struct {
		URL      string
		Username string
	}{
		{"https://www.aaa.com", "auser"},
		{"https://www.aaa.com", "zuser"},
		{"https://www.zzz.com", "user1"},
	}

	if len(loaded.Credentials) != len(expected) {
		t.Fatalf("Credential count mismatch: got %d, want %d", len(loaded.Credentials), len(expected))
	}

	for i, exp := range expected {
		if loaded.Credentials[i].URL != exp.URL {
			t.Errorf("Credential %d: URL = %q, want %q", i, loaded.Credentials[i].URL, exp.URL)
		}
		if loaded.Credentials[i].Username != exp.Username {
			t.Errorf("Credential %d: Username = %q, want %q", i, loaded.Credentials[i].Username, exp.Username)
		}
	}
}
