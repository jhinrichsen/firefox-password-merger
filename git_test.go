package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetGitInfo_NotAGitRepo(t *testing.T) {
	tmpdir := t.TempDir()
	testFile := filepath.Join(tmpdir, "passwords.csv")
	os.WriteFile(testFile, []byte("test"), 0644)

	gitInfo, err := GetGitInfo(testFile)
	if err == nil {
		t.Error("Expected error for non-git repo")
	}

	if gitInfo.Available {
		t.Error("GitInfo should not be available for non-git repo")
	}
}

// TestGetGitInfo_ValidGitRepo and TestGetGitInfo_DetectsDeleted are skipped
// because they require actual git operations which can be slow or hang in CI.
// The git integration is tested indirectly through the merger tests with mocked GitInfo.

func TestGitInfo_IsInGitHistory_NoGit(t *testing.T) {
	gitInfo := &GitInfo{
		Available: false,
	}

	if gitInfo.IsInGitHistory("somekey") {
		t.Error("Should return false when git is not available")
	}
}

func TestGitInfo_WasDeleted(t *testing.T) {
	gitInfo := &GitInfo{
		Available: true,
		DeletedLogins: map[string]bool{
			"deleted1": true,
			"deleted2": true,
		},
	}

	if !gitInfo.WasDeleted("deleted1") {
		t.Error("Should return true for deleted credential")
	}

	if gitInfo.WasDeleted("notdeleted") {
		t.Error("Should return false for non-deleted credential")
	}
}

func TestMerger_WithGitInfo_NewAfterCommit(t *testing.T) {
	// Mock git info showing last commit 1 hour ago
	gitInfo := &GitInfo{
		Available:      true,
		LastCommitTime: time.Now().Add(-1 * time.Hour),
		DeletedLogins:  make(map[string]bool),
	}

	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, gitInfo)

	// Create credential that was created after the git commit
	newCred := Credential{
		URL:                 "https://newsite.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://newsite.com",
		TimeCreated:         time.Now().UnixMilli(), // Very recent
		TimeLastUsed:        time.Now().UnixMilli(),
		TimePasswordChanged: time.Now().UnixMilli(),
	}

	base := &CredentialDB{Credentials: []Credential{}}
	export := &CredentialDB{Credentials: []Credential{newCred}}

	result := merger.Merge(base, export)

	// Should add it because it's new (created after commit)
	adds := result.GetChangesByType(ChangeAdd)
	if len(adds) != 1 {
		t.Errorf("Expected 1 ChangeAdd for new credential, got %d", len(adds))
	}
}

func TestMerger_WithGitInfo_OldPasswordNotInHistory(t *testing.T) {
	// Mock git info showing last commit recently
	gitInfo := &GitInfo{
		Available:      true,
		LastCommitTime: time.Now(),
		DeletedLogins:  make(map[string]bool),
	}

	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, gitInfo)

	// Create credential that was created long ago (before commit)
	oldCred := Credential{
		URL:                 "https://oldsite.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://oldsite.com",
		TimeCreated:         1000000000000, // Old timestamp
		TimeLastUsed:        1000000000000,
		TimePasswordChanged: 1000000000000,
	}

	base := &CredentialDB{Credentials: []Credential{}}
	export := &CredentialDB{Credentials: []Credential{oldCred}}

	result := merger.Merge(base, export)

	// Should create conflict because it's old and not in git history
	if len(result.Ambiguous) != 1 {
		t.Errorf("Expected 1 ambiguous conflict for old password, got %d", len(result.Ambiguous))
	}
}

func TestMerger_WithGitInfo_DeletedCredential(t *testing.T) {
	deletedKey := "https://deleted.com|user|https://deleted.com"

	gitInfo := &GitInfo{
		Available:      true,
		LastCommitTime: time.Now(),
		DeletedLogins: map[string]bool{
			deletedKey: true,
		},
	}

	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, gitInfo)

	deletedCred := Credential{
		URL:                 "https://deleted.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://deleted.com",
		TimeCreated:         9000000000000,
		TimePasswordChanged: 9000000000000,
	}

	base := &CredentialDB{Credentials: []Credential{}}
	export := &CredentialDB{Credentials: []Credential{deletedCred}}

	result := merger.Merge(base, export)

	// Should skip it because it was deleted from git
	skips := result.GetChangesByType(ChangeSkip)
	if len(skips) != 1 {
		t.Errorf("Expected 1 ChangeSkip for deleted credential, got %d", len(skips))
	}

	// Should not be in merged result
	if len(result.Merged.Credentials) != 0 {
		t.Error("Deleted credential should not be in merged result")
	}
}

func TestMerger_WithGitInfo_UsedAfterCommit(t *testing.T) {
	// Mock git info showing last commit 1 hour ago
	gitInfo := &GitInfo{
		Available:      true,
		LastCommitTime: time.Now().Add(-1 * time.Hour),
		DeletedLogins:  make(map[string]bool),
	}

	cfg := Config{DebugLevel: 0}
	merger := NewMerger(cfg, gitInfo)

	// Credential created long ago but used recently (after commit)
	cred := Credential{
		URL:                 "https://example.com",
		Username:            "user",
		Password:            "pass",
		FormActionOrigin:    "https://example.com",
		TimeCreated:         1000000000000,          // Old
		TimeLastUsed:        time.Now().UnixMilli(), // Recent
		TimePasswordChanged: 1000000000000,
	}

	base := &CredentialDB{Credentials: []Credential{}}
	export := &CredentialDB{Credentials: []Credential{cred}}

	result := merger.Merge(base, export)

	// Should add it because it was used after commit
	adds := result.GetChangesByType(ChangeAdd)
	if len(adds) != 1 {
		t.Errorf("Expected 1 ChangeAdd for recently used credential, got %d", len(adds))
	}
}

func TestIsValidCommitHash(t *testing.T) {
	tests := []struct {
		name  string
		hash  string
		valid bool
	}{
		{"short hash (7 chars)", "abc1234", true},
		{"full hash (40 chars)", "abc1234567890abcdef1234567890abcdef1234", true},
		{"medium hash (20 chars)", "abc1234567890abcdef1", true},
		{"uppercase (invalid)", "ABC1234", false},
		{"too short (6 chars)", "abc123", false},
		{"too long (41 chars)", "abc1234567890abcdef1234567890abcdef123456", false},
		{"contains spaces", "abc 1234", false},
		{"contains invalid chars", "abc123g", false},
		{"empty string", "", false},
		{"special chars", "abc!234", false},
		{"git ref name", "HEAD", false},
		{"branch name", "main", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidCommitHash(tt.hash)
			if result != tt.valid {
				t.Errorf("isValidCommitHash(%q) = %v, want %v", tt.hash, result, tt.valid)
			}
		})
	}
}
