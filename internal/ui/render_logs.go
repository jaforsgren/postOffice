package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/postOffice/internal/logger"
	"github.com/jaforsgren/postOffice/internal/ui/kit"
)

func newLogView() *kit.LogView {
	return kit.NewLogView(kit.LogViewStyles{
		Box:   lipgloss.NewStyle().BorderForeground(ColorShortcut),
		Title: AccentStyle.Bold(true),
		Empty: MutedStyle,
		Line:  lipgloss.NewStyle(),
		Error: ErrorStyle,
		Help:  lipgloss.NewStyle().Foreground(ColorDim),
	})
}

// logLineChromeCols is what the kit's log view adds around a message on each row: its box inset
// and padding (8) and the "[15:04:05.000] " timestamp (15). The view wraps longer lines, which
// would push it past the content area.
const logLineChromeCols = 23

// sessionLogLines are the session log's entries as the log view shows them, errors marked and
// messages cut to fit a view width columns wide.
func sessionLogLines(width int) []kit.LogLine {
	entries := logger.GetLogs()
	lines := make([]kit.LogLine, len(entries))
	for i, entry := range entries {
		lines[i] = kit.LogLine{
			Timestamp: entry.Timestamp,
			Message:   kit.TruncateEnd(entry.Message, width-logLineChromeCols),
			Error:     entry.Level == logger.LevelError,
		}
	}
	return lines
}

// handleLogViewKey scrolls the log view; the keys that leave it or open command mode go to the
// key bindings.
func (m Model) handleLogViewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc, keyBack, keyLeft, keyBackspace, keyQuit, keyCommandMode, keyHelp, keyToggleTopBar:
		return m.handleNormalMode(msg)
	}
	return m, m.logView.Update(msg)
}

// renderLogsView fits the log view to the content area exactly, as LGTMFaster frames its
// overlays: the view is only as tall as its lines, and can come out taller than its size.
func (m Model) renderLogsView() string {
	return lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.contentHeight()).
		Height(m.contentHeight()).
		Render(m.logView.View())
}
