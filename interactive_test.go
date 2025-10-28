package main

import (
	"testing"
)

func TestObscurePassword(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"a", "*"},
		{"ab", "**"},
		{"abc", "***"},
		{"abcd", "****"},
		{"abcde", "ab*de"},
		{"password", "pa****rd"},
		{"verylongpassword123", "ve***************23"}, // 19 chars total: ve + 15 stars + 23
	}

	for _, tt := range tests {
		got := obscurePassword(tt.input)
		if got != tt.want {
			t.Errorf("obscurePassword(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestApplyDecision_Keep(t *testing.T) {
	baseCred := Credential{
		URL:      "https://example.com",
		Username: "user",
		Password: "basepass",
	}

	exportCred := baseCred
	exportCred.Password = "exportpass"

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{baseCred},
		},
	}

	conflict := Change{
		Credential: &exportCred,
		OldLogin:   &baseCred,
	}

	// Capture output (we're not testing the print statements, just that it doesn't crash)
	applyDecision(result, conflict, "keep")

	// Base password should remain
	if result.Merged.Credentials[0].Password != "basepass" {
		t.Error("Keep decision should preserve base password")
	}
}

func TestApplyDecision_Use(t *testing.T) {
	baseCred := Credential{
		URL:              "https://example.com",
		Username:         "user",
		Password:         "basepass",
		FormActionOrigin: "https://example.com",
	}

	exportCred := baseCred
	exportCred.Password = "exportpass"

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{baseCred},
		},
	}

	conflict := Change{
		Credential: &exportCred,
		OldLogin:   &baseCred,
	}

	applyDecision(result, conflict, "use")

	// Should replace with export password
	if result.Merged.Credentials[0].Password != "exportpass" {
		t.Error("Use decision should replace with export password")
	}
}

func TestApplyDecision_Add(t *testing.T) {
	newCred := Credential{
		URL:      "https://newsite.com",
		Username: "user",
		Password: "newpass",
	}

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{},
		},
	}

	conflict := Change{
		Credential: &newCred,
		OldLogin:   nil, // New addition
	}

	applyDecision(result, conflict, "add")

	// Should be added
	if len(result.Merged.Credentials) != 1 {
		t.Error("Add decision should append credential")
	}
	if result.Merged.Credentials[0].Password != "newpass" {
		t.Error("Added credential should have correct password")
	}
}

func TestApplyDecision_Skip(t *testing.T) {
	baseCred := Credential{
		URL:      "https://example.com",
		Username: "user",
		Password: "basepass",
	}

	exportCred := baseCred
	exportCred.Password = "exportpass"

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{baseCred},
		},
	}

	conflict := Change{
		Credential: &exportCred,
		OldLogin:   &baseCred,
	}

	initialLen := len(result.Merged.Credentials)
	applyDecision(result, conflict, "skip")

	// Should keep base (no change)
	if len(result.Merged.Credentials) != initialLen {
		t.Error("Skip decision should not change credential count")
	}
}

func TestApplyDecision_SkipAddition(t *testing.T) {
	newCred := Credential{
		URL:      "https://newsite.com",
		Username: "user",
		Password: "newpass",
	}

	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{},
		},
	}

	conflict := Change{
		Credential: &newCred,
		OldLogin:   nil, // New addition being skipped
	}

	applyDecision(result, conflict, "skip")

	// Should not be added
	if len(result.Merged.Credentials) != 0 {
		t.Error("Skip decision for addition should not add credential")
	}
}
