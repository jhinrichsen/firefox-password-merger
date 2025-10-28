package main

import (
	"testing"
)

func TestGetUsername(t *testing.T) {
	tests := []struct {
		cred Credential
		want string
	}{
		{
			Credential{Username: "user@example.com"},
			"user@example.com",
		},
		{
			Credential{Username: ""},
			"[no username]",
		},
	}

	for _, tt := range tests {
		got := getUsername(&tt.cred)
		if got != tt.want {
			t.Errorf("getUsername(%v) = %s, want %s", tt.cred.Username, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input string
		max   int
		want  string
	}{
		{"short", 10, "short"},
		{"exactly10c", 10, "exactly10c"},
		{"this is a very long string", 10, "this is..."},
		{"", 5, ""},
		{"12345", 5, "12345"},
		{"123456", 5, "12..."},
	}

	for _, tt := range tests {
		got := truncate(tt.input, tt.max)
		if got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.max, got, tt.want)
		}
	}
}

func TestDisplayResult_QuietMode(t *testing.T) {
	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{},
		},
		Changes:   []Change{},
		Ambiguous: []Change{},
	}

	cfg := Config{DebugLevel: 0} // Quiet mode

	// Should not panic, just return early
	DisplayResult(result, cfg)
}

func TestDisplayResult_WithChanges(t *testing.T) {
	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://example.com",
		TimeCreated:         1000,
		TimeLastUsed:        2000,
		TimePasswordChanged: 3000,
	}

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{cred},
		},
		Changes: []Change{
			{Type: ChangeAdd, Credential: &cred, Reason: "new"},
			{Type: ChangeUpdate, Credential: &cred, OldLogin: &cred, Reason: "updated"},
			{Type: ChangeUpdateMetadata, Credential: &cred, OldLogin: &cred, Reason: "metadata"},
			{Type: ChangeSkip, Credential: &cred, Reason: "skipped"},
			{Type: ChangeKeep, Credential: &cred, Reason: "kept"},
		},
		Ambiguous: []Change{
			{Type: ChangeConflict, Credential: &cred, OldLogin: &cred, Reason: "conflict"},
		},
	}

	cfg := Config{DebugLevel: 1, Apply: false}

	// Should not panic
	DisplayResult(result, cfg)
}

func TestDisplayResult_VerboseMode(t *testing.T) {
	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://example.com",
		TimeCreated:         1000,
		TimeLastUsed:        2000,
		TimePasswordChanged: 3000,
	}

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{cred},
		},
		Changes: []Change{
			{Type: ChangeAdd, Credential: &cred, Reason: "new"},
		},
		Ambiguous: []Change{},
	}

	cfg := Config{DebugLevel: 2, Apply: false} // Verbose mode

	// Should not panic
	DisplayResult(result, cfg)
}

func TestDisplayResult_ApplyMode(t *testing.T) {
	cred := Credential{
		URL:      "https://example.com",
		Username: "user",
	}

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{cred},
		},
		Changes:   []Change{},
		Ambiguous: []Change{},
	}

	cfg := Config{DebugLevel: 1, Apply: true}

	// Should not panic
	DisplayResult(result, cfg)
}
