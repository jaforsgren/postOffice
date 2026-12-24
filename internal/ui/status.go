package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/logger"
)

// statusClearDelay is how long a status message stays before it clears itself.
const statusClearDelay = 4 * time.Second

// statusClearMsg clears the status message it was scheduled for, unless a newer one replaced it.
type statusClearMsg struct {
	generation int
}

// setStatus shows an info message. Update schedules its clearing (see Update), so callers may
// drop the returned command.
func (m *Model) setStatus(msg string) tea.Cmd {
	m.statusMessage = msg
	m.statusIsError = false
	m.statusGeneration++
	return scheduleStatusClear(m.statusGeneration)
}

// setError logs err as a failure of op and shows it as an error message.
func (m *Model) setError(op string, err error) tea.Cmd {
	logger.LogError(op, "", err)
	cmd := m.setStatus(fmt.Sprintf("%s: %v", op, err))
	m.statusIsError = true
	return cmd
}

// scheduleStatusClear is a variable so tests that run the returned commands can leave the
// clearing tick out.
var scheduleStatusClear = clearStatusAfter

func clearStatusAfter(generation int) tea.Cmd {
	return tea.Tick(statusClearDelay, func(time.Time) tea.Msg {
		return statusClearMsg{generation: generation}
	})
}

func (m Model) clearStatus(msg statusClearMsg) Model {
	if msg.generation == m.statusGeneration {
		m.statusMessage = ""
		m.statusIsError = false
	}
	return m
}
