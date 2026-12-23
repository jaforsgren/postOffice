package ui

import "github.com/charmbracelet/lipgloss"

// Semantic colours, named the same in postOffice, cmdban and LGTMFaster. postOffice uses ANSI
// numbers so it follows the terminal's theme.
const (
	ColorAccent   = lipgloss.Color("214")
	ColorFocus    = lipgloss.Color("11")
	ColorWindow   = lipgloss.Color("81")
	ColorPopup    = lipgloss.Color("5")
	ColorSuccess  = lipgloss.Color("10")
	ColorWarning  = lipgloss.Color("11")
	ColorError    = lipgloss.Color("9")
	ColorInfo     = lipgloss.Color("12")
	ColorMuted    = lipgloss.Color("8")
	ColorBorder   = lipgloss.Color("238")
	ColorSelected = lipgloss.Color("1")
	ColorText     = lipgloss.Color("7")
)

// postOffice's own colours.
const (
	ColorErrorDim    = lipgloss.Color("1")
	ColorSuccessDim  = lipgloss.Color("2")
	ColorWarningDim  = lipgloss.Color("3")
	ColorFolder      = lipgloss.Color("4")
	ColorTitle       = lipgloss.Color("6")
	ColorStatusText  = lipgloss.Color("0")
	ColorHighlight   = lipgloss.Color("14")
	ColorBright      = lipgloss.Color("15")
	ColorSpecial     = lipgloss.Color("13")
	ColorShortcut    = lipgloss.Color("33")
	ColorDim         = lipgloss.Color("240")
	ColorSubtle      = lipgloss.Color("246")
	ColorSoft        = lipgloss.Color("250")
	ColorHelpText    = lipgloss.Color("252")
	ColorTreeAccent  = lipgloss.Color("24")
	ColorRunTitle    = lipgloss.Color("205")
	ColorBackground  = lipgloss.Color("#000000")
	ColorErrorBorder = ColorErrorDim
)

var (
	ErrorStyle      = lipgloss.NewStyle().Foreground(ColorError).Bold(true)
	SuccessStyle    = lipgloss.NewStyle().Foreground(ColorSuccess)
	WarningStyle    = lipgloss.NewStyle().Foreground(ColorWarning)
	InfoStyle       = lipgloss.NewStyle().Foreground(ColorInfo)
	MutedStyle      = lipgloss.NewStyle().Foreground(ColorMuted)
	AccentStyle     = lipgloss.NewStyle().Foreground(ColorAccent)
	DiffAddStyle    = lipgloss.NewStyle().Foreground(ColorSuccess)
	DiffDeleteStyle = lipgloss.NewStyle().Foreground(ColorErrorDim)
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(ColorTitle).
			Background(ColorBackground).
			Padding(1, 1)

	commandBarStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Background(ColorBackground).
			Padding(0, 2)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorSelected).
				Background(ColorBackground).
				Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	folderStyle = lipgloss.NewStyle().
			Foreground(ColorFolder)

	requestStyle = lipgloss.NewStyle().
			Foreground(ColorSuccessDim)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(ColorStatusText).
			Background(ColorBackground).
			Padding(0, 1)

	mainWindowStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(ColorWindow).
			Padding(paneVerticalPadding, paneHorizontalPadding)

	// watchingStyle marks a PEEK request a listener is watching.
	watchingStyle = lipgloss.NewStyle().Foreground(ColorSpecial)
)
