package ui

import (
	"fmt"

	"github.com/jaforsgren/postOffice/internal/ui/kit"

	tea "github.com/charmbracelet/bubbletea"
)

// keyOpenLocation reveals the selected collection or environment file.
const keyOpenLocation = "O"

func handleOpenCollectionLocationKey(m Model) (Model, tea.Cmd) {
	if m.cursor >= len(m.items) {
		m.setStatus("No collection selected")
		return m, nil
	}
	name := m.items[m.cursor]
	path, exists := m.parser.GetCollectionPath(name)
	if !exists {
		m.setStatus(fmt.Sprintf("Path not found for collection: %s", name))
		return m, nil
	}
	if err := kit.RevealPath(path); err != nil {
		m.setStatus(fmt.Sprintf("Failed to open location: %v", err))
		return m, nil
	}
	m.setStatus(fmt.Sprintf("Opened location: %s", path))
	return m, nil
}

func handleOpenEnvironmentLocationKey(m Model) (Model, tea.Cmd) {
	if m.cursor >= len(m.items) {
		m.setStatus("No environment selected")
		return m, nil
	}
	name := m.items[m.cursor]
	path, exists := m.parser.GetEnvironmentPath(name)
	if !exists {
		m.setStatus(fmt.Sprintf("Path not found for environment: %s", name))
		return m, nil
	}
	if err := kit.RevealPath(path); err != nil {
		m.setStatus(fmt.Sprintf("Failed to open location: %v", err))
		return m, nil
	}
	m.setStatus(fmt.Sprintf("Opened location: %s", path))
	return m, nil
}
