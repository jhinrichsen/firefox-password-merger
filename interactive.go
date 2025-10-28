package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// HandleAmbiguous prompts user for ambiguous conflicts
func HandleAmbiguous(result *MergeResult) error {
	if len(result.Ambiguous) == 0 {
		return nil
	}

	fmt.Println()
	fmt.Println(WarningStyle.Render("=== CONFLICT RESOLUTION ==="))
	fmt.Println()
	fmt.Println("The following conflicts need your decision:")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	for i, conflict := range result.Ambiguous {
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("Conflict %d of %d\n\n", i+1, len(result.Ambiguous))

		decision, err := promptConflict(conflict, reader)
		if err != nil {
			return err
		}

		// Apply decision
		applyDecision(result, conflict, decision)
	}

	return nil
}

// promptConflict prompts user for a single conflict
func promptConflict(conflict Change, reader *bufio.Reader) (string, error) {
	login := conflict.Credential
	hostname := login.URL
	username := getUsername(login)

	fmt.Println(WarningStyle.Render("⚠️  CONFLICT"))
	fmt.Println()
	fmt.Printf("Credential: %s @ %s\n", username, hostname)
	fmt.Printf("URL:        %s\n", hostname)
	fmt.Println()
	fmt.Printf("Reason: %s\n", conflict.Reason)
	fmt.Println()

	if conflict.OldLogin != nil {
		// Password conflict
		fmt.Println("┌─ Base (passwords.csv)")
		fmt.Printf("│  Password:  %s\n", obscurePassword(conflict.OldLogin.Password))
		fmt.Printf("│  Changed:   %s\n", FormatTime(conflict.OldLogin.TimePasswordChanged))
		fmt.Printf("│  Last used: %s\n", FormatTime(conflict.OldLogin.TimeLastUsed))
		fmt.Println("└─")
		fmt.Println()
		fmt.Println("┌─ Export (export.csv)")
		fmt.Printf("│  Password:  %s\n", obscurePassword(conflict.Credential.Password))
		fmt.Printf("│  Changed:   %s\n", FormatTime(conflict.Credential.TimePasswordChanged))
		fmt.Printf("│  Last used: %s\n", FormatTime(conflict.Credential.TimeLastUsed))
		fmt.Println("└─")
		fmt.Println()

		fmt.Print("[K]eep base  [U]se export  [S]kip  [Q]uit? ")
	} else {
		// Addition conflict (old password)
		fmt.Println("┌─ Export (export.csv)")
		fmt.Printf("│  Created:   %s\n", FormatTime(login.TimeCreated))
		fmt.Printf("│  Last used: %s\n", FormatTime(login.TimeLastUsed))
		fmt.Println("└─")
		fmt.Println()

		fmt.Print("[A]dd to base  [S]kip  [Q]uit? ")
	}

	return promptChoice(conflict, reader)
}

// obscurePassword shows first 2 and last 2 chars, obscures the rest
func obscurePassword(pw string) string {
	if len(pw) <= 4 {
		return strings.Repeat("*", len(pw))
	}
	return pw[:2] + strings.Repeat("*", len(pw)-4) + pw[len(pw)-2:]
}

// promptChoice handles the interactive prompt loop
func promptChoice(conflict Change, reader *bufio.Reader) (string, error) {

	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}

		choice := strings.ToLower(strings.TrimSpace(input))

		if conflict.OldLogin != nil {
			// Password conflict options
			switch choice {
			case "k", "keep":
				return "keep", nil
			case "u", "use":
				return "use", nil
			case "s", "skip":
				return "skip", nil
			case "q", "quit":
				fmt.Println("Aborted by user")
				os.Exit(0)
			default:
				fmt.Print("Invalid choice. [K]eep base  [U]se export  [S]kip  [Q]uit? ")
			}
		} else {
			// Addition conflict options
			switch choice {
			case "a", "add":
				return "add", nil
			case "s", "skip":
				return "skip", nil
			case "q", "quit":
				fmt.Println("Aborted by user")
				os.Exit(0)
			default:
				fmt.Print("Invalid choice. [A]dd to base  [S]kip  [Q]uit? ")
			}
		}
	}
}

// applyDecision applies the user's decision to the result
func applyDecision(result *MergeResult, conflict Change, decision string) {
	// Find and update the login in merged result
	key := conflict.Credential.Key()

	switch decision {
	case "keep":
		// Already kept by default, nothing to do
		fmt.Println(SuccessStyle.Render("✓ Keeping base version"))

	case "use":
		// Replace with export version
		for i := range result.Merged.Credentials {
			if result.Merged.Credentials[i].Key() == key {
				result.Merged.Credentials[i] = *conflict.Credential
				break
			}
		}
		fmt.Println(SuccessStyle.Render("✓ Using export version"))

	case "add":
		// Add to merged
		result.Merged.Credentials = append(result.Merged.Credentials, *conflict.Credential)
		fmt.Println(SuccessStyle.Render("✓ Added to base"))

	case "skip":
		// Remove from merged if it's there (for additions)
		if conflict.OldLogin == nil {
			// It's an addition, don't add it
			fmt.Println(QuietStyle.Render("⊗ Skipped"))
		} else {
			// It's a conflict, keep base (already done)
			fmt.Println(QuietStyle.Render("⊗ Skipped (kept base)"))
		}
	}

	fmt.Println()
}
