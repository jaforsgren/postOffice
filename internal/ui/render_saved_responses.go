package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderSavedResponsesView() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	helpStyle := lipgloss.NewStyle().Foreground(ColorDim)
	selectedStyle := InfoStyle.Bold(true)
	okStyle := SuccessStyle
	errStyle := lipgloss.NewStyle().Foreground(ColorErrorDim)

	title := titleStyle.Render(fmt.Sprintf("Saved Responses: %s", m.savedResponseItemID))
	help := helpStyle.Render("(enter: view | d: delete | esc: back)")
	header := title + " " + help + "\n\n"

	var lines []string
	if len(m.savedResponses) == 0 {
		lines = append(lines, helpStyle.Render("No saved responses for this request."))
	} else {
		for i, sr := range m.savedResponses {
			statusStyle := okStyle
			if sr.StatusCode < 200 || sr.StatusCode >= 300 {
				statusStyle = errStyle
			}
			ts := sr.SavedAt.Format(timestampLayout)
			status := statusStyle.Render(sr.Status)
			duration := helpStyle.Render(fmt.Sprintf("(%dms)", sr.DurationMS))
			line := fmt.Sprintf("  %s  %s  %s", ts, status, duration)
			if i == m.savedResponseCursor {
				line = selectedStyle.Render("▶ ") + line
			} else {
				line = "  " + line
			}
			lines = append(lines, line)
		}
	}

	content := header + strings.Join(lines, "\n")
	m.savedResponseViewport.SetContent(content)

	return m.renderInMainWindow(m.savedResponseViewport.View())
}
