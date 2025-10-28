package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ANSI escape codes
const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
)

// Style provides ANSI terminal styling
type Style struct {
	fg             string // hex color like "#FF0000"
	bg             string // hex color
	bold           bool
	padTop         int
	padBottom      int
	padLeft        int
	padRight       int
	marginLeft     int
	marginBottom   int
	borderLeft     bool
	borderLeftChar string
	borderFg       string
}

// NewStyle creates a new style
func NewStyle() Style {
	return Style{
		borderLeftChar: "│",
	}
}

// Foreground sets foreground color (hex like "#FF0000")
func (s Style) Foreground(color string) Style {
	s.fg = color
	return s
}

// Background sets background color (hex like "#FF0000")
func (s Style) Background(color string) Style {
	s.bg = color
	return s
}

// Bold enables bold text
func (s Style) Bold(b bool) Style {
	s.bold = b
	return s
}

// Padding sets padding (top, right, bottom, left)
func (s Style) Padding(vertical, horizontal int) Style {
	s.padTop = vertical
	s.padBottom = vertical
	s.padLeft = horizontal
	s.padRight = horizontal
	return s
}

// PaddingLeft sets left padding
func (s Style) PaddingLeft(n int) Style {
	s.padLeft = n
	return s
}

// MarginBottom sets bottom margin
func (s Style) MarginBottom(n int) Style {
	s.marginBottom = n
	return s
}

// MarginLeft sets left margin
func (s Style) MarginLeft(n int) Style {
	s.marginLeft = n
	return s
}

// BorderLeft sets left border
func (s Style) BorderLeft(enabled bool) Style {
	s.borderLeft = enabled
	return s
}

// BorderForeground sets border color
func (s Style) BorderForeground(color string) Style {
	s.borderFg = color
	return s
}

// Render applies the style to text
func (s Style) Render(text string) string {
	useColor := shouldUseColor()

	lines := strings.Split(text, "\n")
	result := make([]string, 0, len(lines)+s.padTop+s.padBottom+s.marginBottom)

	// Top padding
	for i := 0; i < s.padTop; i++ {
		result = append(result, "")
	}

	// Process each line
	for _, line := range lines {
		styled := line

		// Apply horizontal padding
		if s.padLeft > 0 {
			styled = strings.Repeat(" ", s.padLeft) + styled
		}
		if s.padRight > 0 {
			styled = styled + strings.Repeat(" ", s.padRight)
		}

		// Apply left margin
		if s.marginLeft > 0 {
			styled = strings.Repeat(" ", s.marginLeft) + styled
		}

		// Apply left border
		if s.borderLeft {
			if useColor {
				borderColor := s.borderFg
				if borderColor == "" {
					borderColor = s.fg
				}
				if borderColor != "" {
					styled = colorize(s.borderLeftChar+" ", borderColor, "", false) + styled
				} else {
					styled = s.borderLeftChar + " " + styled
				}
			} else {
				styled = s.borderLeftChar + " " + styled
			}
		}

		// Apply colors and bold (only if colors enabled)
		if useColor {
			styled = colorize(styled, s.fg, s.bg, s.bold)
		}

		result = append(result, styled)
	}

	// Bottom padding
	for i := 0; i < s.padBottom; i++ {
		result = append(result, "")
	}

	// Bottom margin
	for i := 0; i < s.marginBottom; i++ {
		result = append(result, "")
	}

	return strings.Join(result, "\n")
}

// colorize applies ANSI color codes to text
func colorize(text, fg, bg string, bold bool) string {
	if text == "" {
		return text
	}

	var codes []string

	if bold {
		codes = append(codes, "1")
	}

	if fg != "" {
		if rgb := hexToRGB(fg); rgb != "" {
			codes = append(codes, "38;2;"+rgb)
		}
	}

	if bg != "" {
		if rgb := hexToRGB(bg); rgb != "" {
			codes = append(codes, "48;2;"+rgb)
		}
	}

	if len(codes) == 0 {
		return text
	}

	return fmt.Sprintf("\033[%sm%s%s", strings.Join(codes, ";"), text, ansiReset)
}

// hexToRGB converts hex color "#RRGGBB" to "R;G;B" for ANSI 24-bit color
func hexToRGB(hex string) string {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return ""
	}

	r, err1 := strconv.ParseInt(hex[0:2], 16, 64)
	g, err2 := strconv.ParseInt(hex[2:4], 16, 64)
	b, err3 := strconv.ParseInt(hex[4:6], 16, 64)

	if err1 != nil || err2 != nil || err3 != nil {
		return ""
	}

	return fmt.Sprintf("%d;%d;%d", r, g, b)
}

// shouldUseColor determines if ANSI colors should be used
func shouldUseColor() bool {
	// Respect NO_COLOR environment variable (https://no-color.org/)
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	// Respect TERM=dumb
	if os.Getenv("TERM") == "dumb" {
		return false
	}

	// Check if stdout is a terminal (not piped/redirected)
	if fileInfo, err := os.Stdout.Stat(); err == nil {
		// If it's a character device, it's probably a terminal
		return (fileInfo.Mode() & os.ModeCharDevice) != 0
	}

	// Default to color if we can't determine
	return true
}
