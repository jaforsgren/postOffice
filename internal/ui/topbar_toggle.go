package ui

import tea "github.com/charmbracelet/bubbletea"

func handleToggleTopBarKey(m Model) (Model, tea.Cmd) {
	m.topBarHidden = !m.topBarHidden
	if m.topBarHidden {
		m.setStatus("Top bar hidden (" + keyToggleTopBar + " to show)")
	} else {
		m.setStatus("Top bar shown")
	}
	return m.resizeViewports(), nil
}

// visibleTopBarHeight is 0 while the top bar is hidden with T.
func (m Model) visibleTopBarHeight() int {
	if m.topBarHidden {
		return 0
	}
	return m.topBarHeight()
}
