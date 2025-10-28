package main

import (
	"fmt"
)

// ChangeType represents the type of change
type ChangeType int

const (
	ChangeKeep ChangeType = iota
	ChangeAdd
	ChangeUpdate
	ChangeUpdateMetadata
	ChangeDelete
	ChangeConflict
	ChangeSkip
)

func (ct ChangeType) String() string {
	switch ct {
	case ChangeKeep:
		return "keep"
	case ChangeAdd:
		return "add"
	case ChangeUpdate:
		return "update"
	case ChangeUpdateMetadata:
		return "update-metadata"
	case ChangeDelete:
		return "delete"
	case ChangeConflict:
		return "conflict"
	case ChangeSkip:
		return "skip"
	default:
		return "unknown"
	}
}

// Priority returns display priority (higher = more important)
func (ct ChangeType) Priority() int {
	switch ct {
	case ChangeDelete:
		return 4 // Critical
	case ChangeUpdate:
		return 3 // High
	case ChangeAdd:
		return 2 // Medium
	case ChangeUpdateMetadata:
		return 1 // Low
	default:
		return 0
	}
}

// Change represents a single merge decision
type Change struct {
	Type       ChangeType
	Credential *Credential
	OldLogin   *Credential // For updates/conflicts
	Reason     string
}

// MergeResult contains the outcome of a merge operation
type MergeResult struct {
	Merged    *CredentialDB
	Changes   []Change
	Ambiguous []Change // Conflicts that need user decision
}

// Merger performs the merge logic
type Merger struct {
	cfg     Config
	gitInfo *GitInfo
}

// NewMerger creates a new merger
func NewMerger(cfg Config, gitInfo *GitInfo) *Merger {
	return &Merger{
		cfg:     cfg,
		gitInfo: gitInfo,
	}
}

// Merge performs the merge between base (passwords.csv) and export
func (m *Merger) Merge(base, export *CredentialDB) (*MergeResult, error) {
	result := &MergeResult{
		Merged: &CredentialDB{
			Credentials: []Credential{},
		},
		Changes:   []Change{},
		Ambiguous: []Change{},
	}

	// Build lookup maps
	baseMap := make(map[string]*Credential)
	for i := range base.Credentials {
		login := &base.Credentials[i]
		baseMap[login.Key()] = login
	}

	exportMap := make(map[string]*Credential)
	for i := range export.Credentials {
		login := &export.Credentials[i]
		exportMap[login.Key()] = login
	}

	// Process all unique keys
	allKeys := make(map[string]bool)
	for k := range baseMap {
		allKeys[k] = true
	}
	for k := range exportMap {
		allKeys[k] = true
	}

	for key := range allKeys {
		baseLogin := baseMap[key]
		exportLogin := exportMap[key]

		change := m.decideChange(key, baseLogin, exportLogin)

		if change.Type == ChangeConflict {
			result.Ambiguous = append(result.Ambiguous, change)
			// Default behavior for conflicts
			if baseLogin != nil {
				// Conflict with existing credential: keep base version
				result.Merged.Credentials = append(result.Merged.Credentials, *baseLogin)
			}
			// If baseLogin is nil (addition conflict), don't add it by default
		} else {
			result.Changes = append(result.Changes, change)

			switch change.Type {
			case ChangeKeep:
				result.Merged.Credentials = append(result.Merged.Credentials, *baseLogin)
			case ChangeAdd:
				result.Merged.Credentials = append(result.Merged.Credentials, *exportLogin)
			case ChangeUpdate:
				result.Merged.Credentials = append(result.Merged.Credentials, *exportLogin)
			case ChangeUpdateMetadata:
				merged := *baseLogin
				merged.MergeMetadata(exportLogin)
				result.Merged.Credentials = append(result.Merged.Credentials, merged)
			case ChangeDelete:
				// Don't add to merged
			case ChangeSkip:
				// Keep base if it exists
				if baseLogin != nil {
					result.Merged.Credentials = append(result.Merged.Credentials, *baseLogin)
				}
			}
		}
	}

	return result, nil
}

// decideChange implements the merge decision logic
func (m *Merger) decideChange(key string, base, export *Credential) Change {
	// Case 1: Only in base (passwords.csv)
	if export == nil {
		return Change{
			Type:       ChangeKeep,
			Credential: base,
			Reason:     "not in export",
		}
	}

	// Case 2: Only in export
	if base == nil {
		return m.handleAddition(key, export)
	}

	// Case 3: In both files
	return m.handleBoth(key, base, export)
}

// handleAddition decides what to do with a login only in export
func (m *Merger) handleAddition(key string, export *Credential) Change {
	// Check if it was deleted from git history
	if m.gitInfo != nil && m.gitInfo.WasDeleted(key) {
		return Change{
			Type:       ChangeSkip,
			Credential: export,
			Reason:     "previously deleted from base",
		}
	}

	// Check if it's genuinely new
	if m.gitInfo != nil && m.gitInfo.Available {
		exportCreated := export.TimeCreated / 1000 // Convert to seconds
		gitCommit := m.gitInfo.LastCommitTime.Unix()

		if exportCreated > gitCommit {
			return Change{
				Type:       ChangeAdd,
				Credential: export,
				Reason:     "new (created after last commit)",
			}
		}

		// Check if it was used recently
		exportUsed := export.TimeLastUsed / 1000
		if exportUsed > gitCommit {
			return Change{
				Type:       ChangeAdd,
				Credential: export,
				Reason:     "used after last commit",
			}
		}

		// Old password, unclear origin
		return Change{
			Type:       ChangeConflict,
			Credential: export,
			Reason:     "old password, not in base or git history",
		}
	}

	// No git info, add it to be safe
	return Change{
		Type:       ChangeAdd,
		Credential: export,
		Reason:     "not in base (no git history)",
	}
}

// handleBoth decides what to do when login exists in both files
func (m *Merger) handleBoth(key string, base, export *Credential) Change {
	// Check if core credentials are identical
	if base.CoreEquals(export) {
		// Same password, check metadata
		if base.MetadataEquals(export) {
			return Change{
				Type:       ChangeKeep,
				Credential: base,
				Reason:     "identical",
			}
		}

		// Metadata differs, merge it
		return Change{
			Type:       ChangeUpdateMetadata,
			Credential: export,
			OldLogin:   base,
			Reason:     "metadata updated",
		}
	}

	// Different passwords - resolve by timePasswordChanged
	if export.TimePasswordChanged > base.TimePasswordChanged {
		return Change{
			Type:       ChangeUpdate,
			Credential: export,
			OldLogin:   base,
			Reason: fmt.Sprintf("password changed (export newer: %s vs base: %s)",
				FormatTime(export.TimePasswordChanged),
				FormatTime(base.TimePasswordChanged)),
		}
	}

	if base.TimePasswordChanged > export.TimePasswordChanged {
		return Change{
			Type:       ChangeKeep,
			Credential: base,
			Reason: fmt.Sprintf("base password is newer (%s vs export: %s)",
				FormatTime(base.TimePasswordChanged),
				FormatTime(export.TimePasswordChanged)),
		}
	}

	// Same timePasswordChanged but different passwords - ambiguous!
	return Change{
		Type:       ChangeConflict,
		Credential: export,
		OldLogin:   base,
		Reason:     "different passwords with same change timestamp",
	}
}

// GetChangesByType returns changes grouped by type
func (r *MergeResult) GetChangesByType(ct ChangeType) []Change {
	var changes []Change
	for _, c := range r.Changes {
		if c.Type == ct {
			changes = append(changes, c)
		}
	}
	return changes
}

// Summary returns count of each change type
func (r *MergeResult) Summary() map[ChangeType]int {
	counts := make(map[ChangeType]int)
	for _, c := range r.Changes {
		counts[c.Type]++
	}
	return counts
}
