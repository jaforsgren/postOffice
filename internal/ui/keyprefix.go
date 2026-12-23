package ui

import tea "github.com/charmbracelet/bubbletea"

// handlePrefixKey completes the two-key sequence the pending prefix starts (yank, gg); the prefix
// is dropped either way.
func (m Model) handlePrefixKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	prefix := m.pendingPrefix
	m.pendingPrefix = ""
	key := msg.String()
	switch prefix {
	case keyYank:
		if key == keyEsc {
			m.statusMessage = ""
			return m, nil
		}
		return m.yank(key), nil
	case keyTop:
		if key == keyTop {
			return handleGoTopKey(m)
		}
	}
	return m.handleKeyMsg(msg)
}
