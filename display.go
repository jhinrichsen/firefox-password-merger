package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	// Priority styles
	CriticalStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF0000"))
	HighStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFA500"))
	MediumStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF"))
	LowStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
	QuietStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))

	// UI styles
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#874BFD")).
			Padding(0, 2).
			MarginBottom(1)

	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#874BFD")).
			Padding(0, 1)

	DetailStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("#666666")).
			PaddingLeft(1).
			MarginLeft(2)

	SuccessStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF00"))

	WarningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFAA00"))
)

// DisplayResult shows the merge result based on debug level
func DisplayResult(result *MergeResult, cfg Config) {
	if cfg.DebugLevel == 0 {
		return // Quiet mode
	}

	fmt.Println()
	fmt.Println(TitleStyle.Render("FIREFOX PASSWORD MERGE SUMMARY"))
	fmt.Println()

	// Get changes by type
	deleted := result.GetChangesByType(ChangeDelete)
	updated := result.GetChangesByType(ChangeUpdate)
	added := result.GetChangesByType(ChangeAdd)
	metadataUpdated := result.GetChangesByType(ChangeUpdateMetadata)
	kept := result.GetChangesByType(ChangeKeep)
	skipped := result.GetChangesByType(ChangeSkip)

	// Critical: Deletions
	if len(deleted) > 0 {
		displaySection("🔴 CRITICAL - Deletions", CriticalStyle, deleted, cfg.DebugLevel, true)
	}

	// High: Password changes
	if len(updated) > 0 {
		displaySection("🟠 HIGH - Password Changes", HighStyle, updated, cfg.DebugLevel, true)
	}

	// Medium: Additions
	if len(added) > 0 {
		displaySection("🟡 MEDIUM - Additions", MediumStyle, added, cfg.DebugLevel, true)
	}

	// Low: Metadata updates
	if len(metadataUpdated) > 0 {
		showDetail := cfg.DebugLevel >= 2
		displaySection("🟢 LOW - Metadata Updates", LowStyle, metadataUpdated, cfg.DebugLevel, showDetail)
	}

	// Skipped
	if len(skipped) > 0 {
		displaySection("⊗ Skipped", QuietStyle, skipped, cfg.DebugLevel, cfg.DebugLevel >= 2)
	}

	// Ambiguous conflicts
	if len(result.Ambiguous) > 0 {
		displayAmbiguous(result.Ambiguous, cfg.DebugLevel)
	}

	// Kept (only show count)
	if len(kept) > 0 && cfg.DebugLevel >= 1 {
		fmt.Println(QuietStyle.Render(fmt.Sprintf("⚪ Unchanged: %d", len(kept))))
	}

	// Summary line
	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
	totalCount := len(result.Merged.Logins) + len(result.Ambiguous)
	statusMsg := "[DRY-RUN]"
	if cfg.Apply {
		statusMsg = "[APPLYING]"
	}
	fmt.Printf("Total: %d credentials | %s\n", totalCount, QuietStyle.Render(statusMsg))
}

// displaySection shows a section of changes
func displaySection(title string, style lipgloss.Style, changes []Change, debugLevel int, showDetails bool) {
	fmt.Println(style.Render(fmt.Sprintf("%s: %d", title, len(changes))))

	if !showDetails || debugLevel < 1 {
		return
	}

	// Show first few in summary mode, all in verbose
	limit := 3
	if debugLevel >= 2 {
		limit = len(changes)
	}

	for i, change := range changes {
		if i >= limit {
			remaining := len(changes) - limit
			fmt.Println(QuietStyle.Render(fmt.Sprintf("   ... and %d more", remaining)))
			break
		}

		displayChange(change, debugLevel)
	}

	fmt.Println()
}

// displayChange shows details of a single change
func displayChange(change Change, debugLevel int) {
	login := change.Login
	hostname := truncate(login.Hostname, 40)
	username := truncate(getUsername(login), 30)

	// Compact format for debug level 1
	if debugLevel == 1 {
		switch change.Type {
		case ChangeDelete:
			fmt.Printf("   %s @ %s\n", username, hostname)
		case ChangeUpdate:
			fmt.Printf("   %s @ %s (%s)\n", username, hostname,
				FormatTime(change.Login.TimePasswordChanged))
		case ChangeAdd:
			fmt.Printf("   %s @ %s (created: %s)\n", username, hostname,
				FormatTime(login.TimeCreated))
		case ChangeUpdateMetadata:
			fmt.Printf("   %s @ %s\n", username, hostname)
		case ChangeSkip:
			fmt.Printf("   %s @ %s (%s)\n", username, hostname, change.Reason)
		}
		return
	}

	// Detailed format for debug level 2+
	details := []string{
		fmt.Sprintf("%s @ %s", username, hostname),
		fmt.Sprintf("URL: %s", login.Hostname),
	}

	switch change.Type {
	case ChangeUpdate:
		if change.OldLogin != nil {
			details = append(details,
				fmt.Sprintf("Base:   changed %s", FormatTime(change.OldLogin.TimePasswordChanged)),
				fmt.Sprintf("Export: changed %s ← NEWER", FormatTime(change.Login.TimePasswordChanged)))
		}
	case ChangeUpdateMetadata:
		if change.OldLogin != nil {
			details = append(details,
				fmt.Sprintf("lastUsed:  %s → %s",
					FormatTime(change.OldLogin.TimeLastUsed),
					FormatTime(change.Login.TimeLastUsed)),
				fmt.Sprintf("timesUsed: %d → %d",
					change.OldLogin.TimesUsed,
					change.Login.TimesUsed))
		}
	case ChangeAdd:
		details = append(details,
			fmt.Sprintf("Created: %s", FormatTime(login.TimeCreated)),
			fmt.Sprintf("Used: %d times", login.TimesUsed))
	case ChangeDelete, ChangeSkip:
		details = append(details,
			fmt.Sprintf("Reason: %s", change.Reason),
			fmt.Sprintf("Last used: %s", FormatTime(login.TimeLastUsed)))
	}

	fmt.Println(DetailStyle.Render(strings.Join(details, "\n")))
	fmt.Println()
}

// displayAmbiguous shows conflicts that need resolution
func displayAmbiguous(conflicts []Change, debugLevel int) {
	fmt.Println(WarningStyle.Render(fmt.Sprintf("⚠️  AMBIGUOUS: %d conflicts need resolution", len(conflicts))))
	fmt.Println()

	for i, conflict := range conflicts {
		username := getUsername(conflict.Login)
		hostname := truncate(conflict.Login.Hostname, 40)

		fmt.Printf("   %d. %s @ %s\n", i+1, username, hostname)

		if debugLevel >= 2 {
			details := []string{
				fmt.Sprintf("Reason: %s", conflict.Reason),
			}

			if conflict.OldLogin != nil {
				details = append(details,
					fmt.Sprintf("Base:   changed %s, used %s",
						FormatTime(conflict.OldLogin.TimePasswordChanged),
						FormatTime(conflict.OldLogin.TimeLastUsed)),
					fmt.Sprintf("Export: changed %s, used %s",
						FormatTime(conflict.Login.TimePasswordChanged),
						FormatTime(conflict.Login.TimeLastUsed)))
			}

			fmt.Println(DetailStyle.Render(strings.Join(details, "\n")))
		}
	}

	fmt.Println()
}

// getUsername extracts username from login
func getUsername(login *Login) string {
	if login.UsernameValue != "" {
		return login.UsernameValue
	}
	if login.EncryptedUsername != "" {
		return "[encrypted]"
	}
	return "[no username]"
}

// truncate truncates a string to max length
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
