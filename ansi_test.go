package main

import (
	"os"
	"strings"
	"testing"
)

func TestHexToRGB(t *testing.T) {
	tests := []struct {
		name  string
		hex   string
		want  string
		valid bool
	}{
		{"valid with hash", "#FF0000", "255;0;0", true},
		{"valid without hash", "00FF00", "0;255;0", true},
		{"valid blue", "#0000FF", "0;0;255", true},
		{"valid gray", "#888888", "136;136;136", true},
		{"lowercase", "#ff00ff", "255;0;255", true},
		{"invalid too short", "#FFF", "", false},
		{"invalid too long", "#FF00FF00", "", false},
		{"invalid chars", "#GGGGGG", "", false},
		{"empty", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hexToRGB(tt.hex)
			if tt.valid && got == "" {
				t.Errorf("hexToRGB(%q) = %q, expected valid RGB", tt.hex, got)
			}
			if !tt.valid && got != "" {
				t.Errorf("hexToRGB(%q) = %q, expected empty for invalid input", tt.hex, got)
			}
			if tt.valid && got != tt.want {
				t.Errorf("hexToRGB(%q) = %q, want %q", tt.hex, got, tt.want)
			}
		})
	}
}

func TestColorize(t *testing.T) {
	tests := []struct {
		name string
		text string
		fg   string
		bg   string
		bold bool
		want string
	}{
		{
			name: "foreground only",
			text: "test",
			fg:   "#FF0000",
			want: "\033[38;2;255;0;0mtest\033[0m",
		},
		{
			name: "bold only",
			text: "test",
			bold: true,
			want: "\033[1mtest\033[0m",
		},
		{
			name: "bold + foreground",
			text: "test",
			fg:   "#00FF00",
			bold: true,
			want: "\033[1;38;2;0;255;0mtest\033[0m",
		},
		{
			name: "foreground + background",
			text: "test",
			fg:   "#FF0000",
			bg:   "#0000FF",
			want: "\033[38;2;255;0;0;48;2;0;0;255mtest\033[0m",
		},
		{
			name: "empty text",
			text: "",
			fg:   "#FF0000",
			want: "",
		},
		{
			name: "no styles",
			text: "test",
			want: "test",
		},
		{
			name: "invalid color ignored",
			text: "test",
			fg:   "not-a-color",
			want: "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := colorize(tt.text, tt.fg, tt.bg, tt.bold)
			if got != tt.want {
				t.Errorf("colorize() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStyleRender(t *testing.T) {
	// Save original stdout stat for restoration
	defer func() {
		// Reset any env vars we set
		os.Unsetenv("NO_COLOR")
		os.Unsetenv("TERM")
	}()

	t.Run("basic foreground", func(t *testing.T) {
		style := NewStyle().Foreground("#FF0000")
		got := style.Render("test")
		// Should contain color code when we have a TTY
		// In tests without TTY, it may not apply colors
		if !strings.Contains(got, "test") {
			t.Errorf("Render() should contain the text")
		}
	})

	t.Run("padding left", func(t *testing.T) {
		style := NewStyle().PaddingLeft(2)
		got := style.Render("test")
		if !strings.HasPrefix(strings.TrimPrefix(got, "\033"), "  test") &&
			!strings.HasPrefix(got, "  test") {
			t.Errorf("Render() = %q, should have 2 spaces padding", got)
		}
	})

	t.Run("padding horizontal", func(t *testing.T) {
		style := NewStyle().Padding(0, 2)
		got := style.Render("test")
		// Strip ANSI codes for checking structure
		plain := stripANSI(got)
		if !strings.Contains(plain, "  test  ") {
			t.Errorf("Render() = %q (plain: %q), should have 2 spaces on each side", got, plain)
		}
	})

	t.Run("margin left", func(t *testing.T) {
		style := NewStyle().MarginLeft(3)
		got := style.Render("test")
		plain := stripANSI(got)
		if !strings.HasPrefix(plain, "   ") {
			t.Errorf("Render() = %q (plain: %q), should have 3 space margin", got, plain)
		}
	})

	t.Run("margin bottom", func(t *testing.T) {
		style := NewStyle().MarginBottom(2)
		got := style.Render("test")
		lines := strings.Split(got, "\n")
		if len(lines) < 3 {
			t.Errorf("Render() should have 2 blank lines at bottom, got %d lines", len(lines))
		}
	})

	t.Run("left border", func(t *testing.T) {
		style := NewStyle().BorderLeft(true)
		got := style.Render("test")
		plain := stripANSI(got)
		if !strings.Contains(plain, "│") {
			t.Errorf("Render() = %q (plain: %q), should have left border", got, plain)
		}
	})

	t.Run("multiline with border", func(t *testing.T) {
		style := NewStyle().BorderLeft(true).PaddingLeft(1)
		got := style.Render("line1\nline2")
		lines := strings.Split(got, "\n")
		if len(lines) != 2 {
			t.Errorf("Render() should preserve 2 lines, got %d", len(lines))
		}
		for i, line := range lines {
			plain := stripANSI(line)
			if !strings.Contains(plain, "│") {
				t.Errorf("Line %d = %q (plain: %q), should have border", i, line, plain)
			}
		}
	})
}

func TestShouldUseColor_NO_COLOR(t *testing.T) {
	// Save and restore environment
	oldNO_COLOR := os.Getenv("NO_COLOR")
	defer func() {
		if oldNO_COLOR == "" {
			os.Unsetenv("NO_COLOR")
		} else {
			os.Setenv("NO_COLOR", oldNO_COLOR)
		}
	}()

	os.Setenv("NO_COLOR", "1")
	if shouldUseColor() {
		t.Error("shouldUseColor() should return false when NO_COLOR is set")
	}

	os.Setenv("NO_COLOR", "")
	// Don't check result here as it depends on whether we're in a TTY
}

func TestShouldUseColor_TERM_dumb(t *testing.T) {
	oldTERM := os.Getenv("TERM")
	defer func() {
		if oldTERM == "" {
			os.Unsetenv("TERM")
		} else {
			os.Setenv("TERM", oldTERM)
		}
	}()

	os.Setenv("TERM", "dumb")
	if shouldUseColor() {
		t.Error("shouldUseColor() should return false when TERM=dumb")
	}
}

func TestStyleChaining(t *testing.T) {
	// Verify fluent API works
	style := NewStyle().
		Bold(true).
		Foreground("#FF0000").
		Background("#0000FF").
		Padding(1, 2).
		PaddingLeft(3).
		MarginLeft(1).
		MarginBottom(2).
		BorderLeft(true).
		BorderForeground("#888888")

	if !style.bold {
		t.Error("Bold should be set")
	}
	if style.fg != "#FF0000" {
		t.Errorf("Foreground = %q, want #FF0000", style.fg)
	}
	if style.bg != "#0000FF" {
		t.Errorf("Background = %q, want #0000FF", style.bg)
	}
	if style.padLeft != 3 {
		t.Errorf("PaddingLeft = %d, want 3", style.padLeft)
	}
	if style.padRight != 2 {
		t.Errorf("PaddingRight = %d, want 2", style.padRight)
	}
	if style.marginLeft != 1 {
		t.Errorf("MarginLeft = %d, want 1", style.marginLeft)
	}
	if style.marginBottom != 2 {
		t.Errorf("MarginBottom = %d, want 2", style.marginBottom)
	}
	if !style.borderLeft {
		t.Error("BorderLeft should be set")
	}
	if style.borderFg != "#888888" {
		t.Errorf("BorderForeground = %q, want #888888", style.borderFg)
	}
}

func TestRenderWithNO_COLOR(t *testing.T) {
	oldNO_COLOR := os.Getenv("NO_COLOR")
	defer func() {
		if oldNO_COLOR == "" {
			os.Unsetenv("NO_COLOR")
		} else {
			os.Setenv("NO_COLOR", oldNO_COLOR)
		}
	}()

	os.Setenv("NO_COLOR", "1")

	style := NewStyle().Bold(true).Foreground("#FF0000")
	got := style.Render("test")

	// Should not contain ANSI codes when NO_COLOR is set
	if strings.Contains(got, "\033[") {
		t.Errorf("Render() = %q, should not contain ANSI codes when NO_COLOR is set", got)
	}
	if got != "test" {
		t.Errorf("Render() = %q, want plain text when NO_COLOR is set", got)
	}
}

// stripANSI removes ANSI escape codes for testing
func stripANSI(s string) string {
	result := strings.Builder{}
	inEscape := false

	for i := 0; i < len(s); i++ {
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			inEscape = true
			i++ // skip '['
			continue
		}
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		result.WriteByte(s[i])
	}

	return result.String()
}

func TestStripANSI(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"\033[1mtest\033[0m", "test"},
		{"\033[38;2;255;0;0mred\033[0m", "red"},
		{"plain text", "plain text"},
		{"", ""},
		{"\033[1;38;2;255;0;0mbold red\033[0m", "bold red"},
	}

	for _, tt := range tests {
		got := stripANSI(tt.input)
		if got != tt.want {
			t.Errorf("stripANSI(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
