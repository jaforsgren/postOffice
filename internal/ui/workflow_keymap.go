package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Workflows tree keys. The run variants avoid u/r, which mean undo and
// refresh in the lists.
const (
	runUpToStepKey         = "<"
	runFromStepKey         = ">"
	runStepOnlyKey         = "x"
	workflowPreviewKey     = keyToggleSidePane
	workflowPreviewDownKey = keySidePaneDown
	workflowPreviewUpKey   = keySidePaneUp
	refreshWorkflowsKey    = "r"
)

// handleRefreshWorkflowsKey rereads the workflow files, picking up edits
// made outside the TUI, and keeps the open workflow open.
func handleRefreshWorkflowsKey(m Model) (Model, tea.Cmd) {
	m, err := m.listWorkflows()
	if err != nil {
		m.setError("Failed to reload workflows", err)
		return m, nil
	}
	if m.activeWorkflow != nil {
		if reloaded, ok := m.findListedWorkflow(m.activeWorkflowCollection, m.activeWorkflow.ID); ok {
			m.activeWorkflow = reloaded
		}
	}
	m.setStatus(fmt.Sprintf("Reloaded %d workflow(s)", len(m.workflows)))
	return m, nil
}
