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

// sessionLogLines are the session log's entries as the log view shows them, errors marked.
func sessionLogLines() []kit.LogLine {
	entries := logger.GetLogs()
	lines := make([]kit.LogLine, len(entries))
	for i, entry := range entries {
		lines[i] = kit.LogLine{
			Timestamp: entry.Timestamp,
			Message:   entry.Message,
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

// renderLogsView pads the log view to the content area: the view is only as tall as its lines
// when there are few of them.
func (m Model) renderLogsView() string {
	return lipgloss.NewStyle().Height(m.contentHeight()).Render(m.logView.View())
}
