package cli

import "github.com/charmbracelet/lipgloss"

// The text report's outcome colours, the same ANSI colours the TUI uses for success, error and
// warning.
const (
	passedColor  = lipgloss.Color("10")
	failedColor  = lipgloss.Color("9")
	skippedColor = lipgloss.Color("11")
)
