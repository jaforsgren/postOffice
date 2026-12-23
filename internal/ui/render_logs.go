package ui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/logger"

	"github.com/charmbracelet/lipgloss"
)

// logsHeaderLines is the title line plus the blank line above the log viewport.
const logsHeaderLines = 2

const logTimestampLayout = "2006/01/02 15:04:05"

func (m Model) renderLogsView() string {
	logs := logger.GetLogs()

	var content string
	if len(logs) == 0 {
		content = "No logs available for this session."
	} else {
		lines := make([]string, len(logs))
		for i, entry := range logs {
			lines[i] = formatLogEntry(entry)
		}
		content = strings.Join(lines, "\n")
	}

	m.logsViewport.SetContent(content)

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	title := titleStyle.Render("Session Logs")
	help := helpStyle.Render("(j/k to scroll, esc to close)")

	header := title + " " + help

	viewportContent := m.logsViewport.View()

	fullContent := header + "\n\n" + viewportContent

	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("33")).
		Height(m.calculateLayout().contentHeight).
		Width(m.width-4).
		Padding(1, 2).
		Render(fullContent)
}

// formatLogEntry renders one :logs line, coloured by its level.
func formatLogEntry(entry logger.LogEntry) string {
	line := fmt.Sprintf("%s %-5s %s", entry.Timestamp.Format(logTimestampLayout), entry.Level, entry.Message)
	if entry.Level == logger.LevelError {
		return errorMessageStyle.Render(line)
	}
	return line
}
