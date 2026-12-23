package ui

import tea "github.com/charmbracelet/bubbletea"

func handleToggleTopBarKey(m Model) (Model, tea.Cmd) {
	m.topBarHidden = !m.topBarHidden
	if m.topBarHidden {
		m.statusMessage = "Top bar hidden (" + keyToggleTopBar + " to show)"
	} else {
		m.statusMessage = "Top bar shown"
	}
	return m.resizeViewports(), nil
}

// renderedTopBarHeight is the height the top bar takes, none while it is hidden.
func (m Model) renderedTopBarHeight() int {
	if m.topBarHidden {
		return 0
	}
	return topBarHeight
}
