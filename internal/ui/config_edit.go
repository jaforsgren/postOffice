package ui

import (
	"github.com/jaforsgren/postOffice/internal/ui/kit"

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
		m.setError("Cannot locate the config", err)
		return m, nil
	}
	return m, kit.OpenInEditor(path, func(err error) tea.Msg {
		return configEditFinishedMsg{path: path, err: err}
	})
}

func (m Model) applyConfigEdit(msg configEditFinishedMsg) Model {
	if msg.err != nil {
		m.setError("Editor error", msg.err)
		return m
	}
	if err := m.parser.LoadState(); err != nil {
		m.setError("Failed to reload "+msg.path, err)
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
	m.setStatus("Reloaded " + msg.path)
	return m
}
