package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GitInfo contains git history information for the passwords file
type GitInfo struct {
	LastCommitTime time.Time
	DeletedLogins  map[string]bool // Key -> was deleted
	Available      bool
}

// GetGitInfo extracts git information for a file
func GetGitInfo(filePath string) (*GitInfo, error) {
	info := &GitInfo{
		DeletedLogins: make(map[string]bool),
		Available:     false,
	}

	// Check if file is in a git repo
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
		fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &timestamp)
		info.LastCommitTime = time.Unix(timestamp, 0)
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
	current, err := LoadLoginFile(currentPath)
	if err != nil {
		return deleted, err
	}

	currentKeys := make(map[string]bool)
	for _, login := range current.Logins {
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

// getLoginsAtCommit retrieves the logins.json content at a specific commit
func getLoginsAtCommit(repoDir, fileName, commit string) ([]Login, error) {
	cmd := exec.Command("git", "-C", repoDir, "show", fmt.Sprintf("%s:%s", commit, fileName))
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var db LoginDB
	if err := json.Unmarshal(output, &db); err != nil {
		return nil, err
	}

	return db.Logins, nil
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
	output, _ := cmd.Output()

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
