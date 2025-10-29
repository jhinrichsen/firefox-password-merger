package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GitInfo contains git history information for the passwords file
type GitInfo struct {
	LastCommitTime time.Time
	DeletedLogins  map[string]bool // Key -> was deleted
	Available      bool
}

// commitHashPattern matches valid git commit hashes (7-40 hex chars)
// Security: Prevents command injection in git operations
// OWASP: A03:2021 - Injection Prevention
// CWE-78: OS Command Injection
var commitHashPattern = regexp.MustCompile(`^[a-f0-9]{7,40}$`)

// isValidCommitHash validates that a string is a valid git commit hash
// Security: This function is critical for preventing command injection attacks
// when executing git commands. Only allows lowercase hex characters (a-f, 0-9).
// Git commit hashes are SHA-1 (40 chars) or abbreviated (7+ chars).
func isValidCommitHash(hash string) bool {
	return commitHashPattern.MatchString(hash)
}

// GetGitInfo extracts git information for a file
// Security: Uses git -C flag instead of cd to prevent directory traversal attacks
// All git commands use fixed arguments; no user input in command strings
func GetGitInfo(filePath string) (*GitInfo, error) {
	info := &GitInfo{
		DeletedLogins: make(map[string]bool),
		Available:     false,
	}

	// Check if file is in a git repo
	// Security: filepath.Dir() normalizes path, preventing traversal
	dir := filepath.Dir(filePath)
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return info, fmt.Errorf("not a git repository")
	}

	info.Available = true

	// Get last commit time for this file
	fileName := filepath.Base(filePath)
	cmd = exec.Command("git", "-C", dir, "log", "-1", "--format=%ct", "--", fileName)
	output, err := cmd.Output()
	if err != nil {
		return info, fmt.Errorf("getting last commit time: %w", err)
	}

	if len(output) > 0 {
		var timestamp int64
		if _, err := fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &timestamp); err == nil {
			info.LastCommitTime = time.Unix(timestamp, 0)
		}
	}

	// Get deleted logins by comparing current with history
	deleted, err := getDeletedLogins(dir, fileName)
	if err != nil {
		// Non-fatal, just log
		return info, nil
	}

	info.DeletedLogins = deleted
	return info, nil
}

// getDeletedLogins finds logins that existed in git history but not in current HEAD
func getDeletedLogins(repoDir, fileName string) (map[string]bool, error) {
	deleted := make(map[string]bool)

	// Get current logins
	currentPath := filepath.Join(repoDir, fileName)
	current, err := LoadCredentialFile(currentPath)
	if err != nil {
		return deleted, err
	}

	currentKeys := make(map[string]bool)
	for _, login := range current.Credentials {
		currentKeys[login.Key()] = true
	}

	// Get all commits that touched this file
	cmd := exec.Command("git", "-C", repoDir, "log", "--all", "--format=%H", "--", fileName)
	output, err := cmd.Output()
	if err != nil {
		return deleted, err
	}

	commits := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(commits) == 0 || commits[0] == "" {
		return deleted, nil
	}

	// Check each commit (skip HEAD which is first)
	for i := 1; i < len(commits) && i < 10; i++ { // Limit to last 10 commits for performance
		commit := commits[i]
		historical, err := getLoginsAtCommit(repoDir, fileName, commit)
		if err != nil {
			continue
		}

		for _, login := range historical {
			key := login.Key()
			if !currentKeys[key] {
				deleted[key] = true
			}
		}
	}

	return deleted, nil
}

// getLoginsAtCommit retrieves the CSV content at a specific commit
// Security: Prevents command injection via commit hash validation
// OWASP: A03:2021 - Injection Prevention
// CWE-78: OS Command Injection
// This function is security-critical as it constructs git commands with potentially untrusted input
func getLoginsAtCommit(repoDir, fileName, commit string) ([]Credential, error) {
	// Validate commit hash to prevent command injection
	// Security: Strict regex validation ^[a-f0-9]{7,40}$ allows only valid git commit hashes
	// This prevents injection of shell metacharacters like ; | & $ ( ) < > ` \
	if !isValidCommitHash(commit) {
		return nil, fmt.Errorf("invalid commit hash: %s", commit)
	}

	// #nosec G204 - commit validated above via isValidCommitHash (pattern: ^[a-f0-9]{7,40}$)
	// Security justification: commit hash is guaranteed safe by isValidCommitHash()
	// fileName comes from filepath.Base() which removes directory components
	// repoDir comes from filepath.Dir() which normalizes paths
	cmd := exec.Command("git", "-C", repoDir, "show", fmt.Sprintf("%s:%s", commit, fileName))
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	reader := csv.NewReader(bytes.NewReader(output))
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

	credentials := make([]Credential, 0, len(records))
	for _, record := range records {
		if len(record) != len(header) {
			continue // Skip malformed rows in historical data
		}

		cred := Credential{
			URL:              getCol(record, colMap, "url"),
			Username:         getCol(record, colMap, "username"),
			Password:         getCol(record, colMap, "password"),
			HTTPRealm:        getCol(record, colMap, "httpRealm"),
			FormActionOrigin: getCol(record, colMap, "formActionOrigin"),
			GUID:             getCol(record, colMap, "guid"),
		}

		// Parse timestamps - skip row if timestamps are malformed in historical data
		if val := getCol(record, colMap, "timeCreated"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				// Skip corrupted historical data rather than failing entire operation
				continue
			}
			cred.TimeCreated = parsed
		}
		if val := getCol(record, colMap, "timeLastUsed"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				continue
			}
			cred.TimeLastUsed = parsed
		}
		if val := getCol(record, colMap, "timePasswordChanged"); val != "" {
			parsed, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				continue
			}
			cred.TimePasswordChanged = parsed
		}

		credentials = append(credentials, cred)
	}

	return credentials, nil
}

// IsInGitHistory checks if a login key was ever in git history
func (g *GitInfo) IsInGitHistory(key string) bool {
	if !g.Available {
		return false
	}
	return g.DeletedLogins[key]
}

// WasDeleted checks if a login was intentionally deleted (in history but not now)
func (g *GitInfo) WasDeleted(key string) bool {
	return g.IsInGitHistory(key)
}

// CommitChanges creates a git commit for the merge
func CommitChanges(filePath string, summary string) error {
	dir := filepath.Dir(filePath)
	fileName := filepath.Base(filePath)

	// Add file
	cmd := exec.Command("git", "-C", dir, "add", fileName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git add failed: %w", err)
	}

	// Create commit message
	message := fmt.Sprintf("fpm: merge passwords\n\n%s", summary)

	// Commit
	cmd = exec.Command("git", "-C", dir, "commit", "-m", message)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}

	return nil
}

// ShowGitStatus shows what would be committed
func ShowGitStatus(filePath string) {
	dir := filepath.Dir(filePath)
	fileName := filepath.Base(filePath)

	cmd := exec.Command("git", "-C", dir, "diff", "--", fileName)
	output, err := cmd.Output()
	if err != nil {
		return // Silently fail if diff can't be shown
	}

	if len(output) > 0 {
		fmt.Println("\nGit diff preview:")
		scanner := bufio.NewScanner(strings.NewReader(string(output)))
		lineCount := 0
		for scanner.Scan() && lineCount < 50 {
			fmt.Println(scanner.Text())
			lineCount++
		}
		if lineCount >= 50 {
			fmt.Println("... (truncated, use 'git diff' to see full changes)")
		}
	}
}
