package ui

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/postman"
)

// configEditFinishedMsg is sent when the editor opened by :config exits.
type configEditFinishedMsg struct {
	path string
	err  error
}

// handleConfigCommand opens the main config (the loaded collections and environments) in the
// editor; the state is reloaded when it exits.
func handleConfigCommand(m Model, args []string) (Model, tea.Cmd) {
	path, err := postman.StateFilePath()
	if err != nil {
		m.statusMessage = fmt.Sprintf("Cannot locate the config: %v", err)
		m.statusIsError = true
		return m, nil
	}
	return m, tea.ExecProcess(exec.Command(editorBin(), path), func(err error) tea.Msg {
		return configEditFinishedMsg{path: path, err: err}
	})
}

func (m Model) applyConfigEdit(msg configEditFinishedMsg) Model {
	if msg.err != nil {
		m.statusMessage = fmt.Sprintf("Editor error: %v", msg.err)
		m.statusIsError = true
		return m
	}
	if err := m.parser.LoadState(); err != nil {
		m.statusMessage = fmt.Sprintf("Failed to reload %s: %v", msg.path, err)
		m.statusIsError = true
		return m
	}
	m.environment = m.parser.MergedEnvironment()
	m.mergedEnvironmentActive = m.environment != nil
	switch m.mode {
	case ViewCollections:
		m = m.loadCollectionsList()
	case ViewEnvironments:
		m = m.loadEnvironmentsList()
	}
	m.statusMessage = "Reloaded " + msg.path
	return m
}
