package main

import (
	"testing"
)

func TestChangeTypeString(t *testing.T) {
	tests := []struct {
		ct   ChangeType
		want string
	}{
		{ChangeKeep, "keep"},
		{ChangeAdd, "add"},
		{ChangeUpdate, "update"},
		{ChangeUpdateMetadata, "update-metadata"},
		{ChangeDelete, "delete"},
		{ChangeConflict, "conflict"},
		{ChangeSkip, "skip"},
	}

	for _, tt := range tests {
		got := tt.ct.String()
		if got != tt.want {
			t.Errorf("ChangeType(%d).String() = %s, want %s", tt.ct, got, tt.want)
		}
	}
}

func TestChangeTypePriority(t *testing.T) {
	if ChangeDelete.Priority() <= ChangeUpdate.Priority() {
		t.Error("Delete should have higher priority than Update")
	}
	if ChangeUpdate.Priority() <= ChangeAdd.Priority() {
		t.Error("Update should have higher priority than Add")
	}
	if ChangeAdd.Priority() <= ChangeUpdateMetadata.Priority() {
		t.Error("Add should have higher priority than UpdateMetadata")
	}
}

func TestMerger_BothIdentical(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass123",
		FormActionOrigin:    "https://example.com/login",
		TimeCreated:         1000,
		TimeLastUsed:        2000,
		TimePasswordChanged: 3000,
	}

	base := &CredentialDB{Credentials: []Credential{cred}}
	export := &CredentialDB{Credentials: []Credential{cred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if len(result.Merged.Credentials) != 1 {
		t.Errorf("Expected 1 merged credential, got %d", len(result.Merged.Credentials))
	}

	changes := result.GetChangesByType(ChangeKeep)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeKeep, got %d", len(changes))
	}
}

func TestMerger_OnlyInBase(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass123",
		FormActionOrigin:    "https://example.com/login",
		TimePasswordChanged: 1000,
	}

	base := &CredentialDB{Credentials: []Credential{cred}}
	export := &CredentialDB{Credentials: []Credential{}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if len(result.Merged.Credentials) != 1 {
		t.Errorf("Expected 1 merged credential, got %d", len(result.Merged.Credentials))
	}

	changes := result.GetChangesByType(ChangeKeep)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeKeep, got %d", len(changes))
	}
}

func TestMerger_OnlyInExport_NoGit(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil) // No git info

	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass123",
		FormActionOrigin:    "https://example.com/login",
		TimeCreated:         9000000000000, // Very recent
		TimePasswordChanged: 9000000000000,
	}

	base := &CredentialDB{Credentials: []Credential{}}
	export := &CredentialDB{Credentials: []Credential{cred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if len(result.Merged.Credentials) != 1 {
		t.Errorf("Expected 1 merged credential, got %d", len(result.Merged.Credentials))
	}

	changes := result.GetChangesByType(ChangeAdd)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeAdd, got %d", len(changes))
	}
}

func TestMerger_PasswordUpdate_ExportNewer(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	baseCred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "oldpass",
		FormActionOrigin:    "https://example.com/login",
		TimePasswordChanged: 1000,
	}

	exportCred := baseCred
	exportCred.Password = "newpass"
	exportCred.TimePasswordChanged = 2000 // Newer

	base := &CredentialDB{Credentials: []Credential{baseCred}}
	export := &CredentialDB{Credentials: []Credential{exportCred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if len(result.Merged.Credentials) != 1 {
		t.Fatalf("Expected 1 merged credential, got %d", len(result.Merged.Credentials))
	}

	if result.Merged.Credentials[0].Password != "newpass" {
		t.Error("Should use newer password from export")
	}

	changes := result.GetChangesByType(ChangeUpdate)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeUpdate, got %d", len(changes))
	}
}

func TestMerger_PasswordUpdate_BaseNewer(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	baseCred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "newpass",
		FormActionOrigin:    "https://example.com/login",
		TimePasswordChanged: 2000, // Newer
	}

	exportCred := baseCred
	exportCred.Password = "oldpass"
	exportCred.TimePasswordChanged = 1000

	base := &CredentialDB{Credentials: []Credential{baseCred}}
	export := &CredentialDB{Credentials: []Credential{exportCred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if result.Merged.Credentials[0].Password != "newpass" {
		t.Error("Should keep newer password from base")
	}

	changes := result.GetChangesByType(ChangeKeep)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeKeep, got %d", len(changes))
	}
}

func TestMerger_MetadataUpdate(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	baseCred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass123",
		FormActionOrigin:    "https://example.com/login",
		TimeCreated:         1000,
		TimeLastUsed:        2000,
		TimePasswordChanged: 3000,
	}

	exportCred := baseCred
	exportCred.TimeLastUsed = 5000 // Updated usage time

	base := &CredentialDB{Credentials: []Credential{baseCred}}
	export := &CredentialDB{Credentials: []Credential{exportCred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if result.Merged.Credentials[0].TimeLastUsed != 5000 {
		t.Error("Should merge metadata with newer TimeLastUsed")
	}

	changes := result.GetChangesByType(ChangeUpdateMetadata)
	if len(changes) != 1 {
		t.Errorf("Expected 1 ChangeUpdateMetadata, got %d", len(changes))
	}
}

func TestMerger_Conflict_SameTimestamp(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	baseCred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "password1",
		FormActionOrigin:    "https://example.com/login",
		TimePasswordChanged: 3000,
	}

	exportCred := baseCred
	exportCred.Password = "password2" // Different password
	// Same TimePasswordChanged = 3000

	base := &CredentialDB{Credentials: []Credential{baseCred}}
	export := &CredentialDB{Credentials: []Credential{exportCred}}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	if len(result.Ambiguous) != 1 {
		t.Errorf("Expected 1 ambiguous conflict, got %d", len(result.Ambiguous))
	}

	// Should default to keeping base
	if result.Merged.Credentials[0].Password != "password1" {
		t.Error("Should default to base password for ambiguous conflict")
	}
}

func TestMergeResult_GetChangesByType(t *testing.T) {
	result := &MergeResult{
		Changes: []Change{
			{Type: ChangeAdd},
			{Type: ChangeUpdate},
			{Type: ChangeAdd},
			{Type: ChangeKeep},
		},
	}

	adds := result.GetChangesByType(ChangeAdd)
	if len(adds) != 2 {
		t.Errorf("Expected 2 ChangeAdd, got %d", len(adds))
	}

	updates := result.GetChangesByType(ChangeUpdate)
	if len(updates) != 1 {
		t.Errorf("Expected 1 ChangeUpdate, got %d", len(updates))
	}

	deletes := result.GetChangesByType(ChangeDelete)
	if len(deletes) != 0 {
		t.Errorf("Expected 0 ChangeDelete, got %d", len(deletes))
	}
}

func TestMergeResult_Summary(t *testing.T) {
	result := &MergeResult{
		Changes: []Change{
			{Type: ChangeAdd},
			{Type: ChangeAdd},
			{Type: ChangeUpdate},
			{Type: ChangeKeep},
			{Type: ChangeUpdateMetadata},
		},
	}

	summary := result.Summary()
	if summary[ChangeAdd] != 2 {
		t.Errorf("Expected 2 adds, got %d", summary[ChangeAdd])
	}
	if summary[ChangeUpdate] != 1 {
		t.Errorf("Expected 1 update, got %d", summary[ChangeUpdate])
	}
	if summary[ChangeKeep] != 1 {
		t.Errorf("Expected 1 keep, got %d", summary[ChangeKeep])
	}
	if summary[ChangeUpdateMetadata] != 1 {
		t.Errorf("Expected 1 metadata update, got %d", summary[ChangeUpdateMetadata])
	}
}

func TestMerger_MultipleCredentials(t *testing.T) {
	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, nil)

	base := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user1",
				Password:            "pass1",
				FormActionOrigin:    "https://example.com",
				TimePasswordChanged: 1000,
			},
			{
				URL:                 "https://github.com",
				Username:            "user2",
				Password:            "pass2",
				FormActionOrigin:    "https://github.com",
				TimePasswordChanged: 2000,
			},
		},
	}

	export := &CredentialDB{
		Credentials: []Credential{
			{
				URL:                 "https://example.com",
				Username:            "user1",
				Password:            "newpass1",
				FormActionOrigin:    "https://example.com",
				TimePasswordChanged: 3000, // Updated
			},
			{
				URL:                 "https://newsite.com",
				Username:            "user3",
				Password:            "pass3",
				FormActionOrigin:    "https://newsite.com",
				TimeCreated:         9000000000000, // New
				TimePasswordChanged: 9000000000000,
			},
		},
	}

	result, err := merger.Merge(base, export)
	if err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	// Should have: 1 updated, 1 kept from base, 1 added from export = 3 total
	if len(result.Merged.Credentials) != 3 {
		t.Errorf("Expected 3 merged credentials, got %d", len(result.Merged.Credentials))
	}

	updates := result.GetChangesByType(ChangeUpdate)
	if len(updates) != 1 {
		t.Errorf("Expected 1 update, got %d", len(updates))
	}

	adds := result.GetChangesByType(ChangeAdd)
	if len(adds) != 1 {
		t.Errorf("Expected 1 add, got %d", len(adds))
	}

	keeps := result.GetChangesByType(ChangeKeep)
	if len(keeps) != 1 {
		t.Errorf("Expected 1 keep, got %d", len(keeps))
	}
}
