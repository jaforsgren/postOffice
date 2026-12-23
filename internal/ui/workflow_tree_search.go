package ui

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/workflow"
)

// matchesWorkflowTreeQuery reports whether row itself matches the search: a
// workflow by ID or name, a step by ID or the request or folder it runs.
func (m Model) matchesWorkflowTreeQuery(row workflowTreeRow) bool {
	fields := []string{row.workflow.ID, row.workflow.Name}
	if !row.isWorkflow() {
		fields = []string{row.step.ID, row.step.Target()}
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), m.workflowTreeQuery) {
			return true
		}
	}
	return false
}

// showsWorkflowTreeRow reports whether the search keeps row: with no search
// every row, else rows that match and those on the way to one.
func (m Model) showsWorkflowTreeRow(row workflowTreeRow, run workflow.ExecutionState) bool {
	if m.workflowTreeQuery == "" || m.matchesWorkflowTreeQuery(row) {
		return true
	}
	for _, child := range m.workflowTreeChildRows(row, run) {
		if m.showsWorkflowTreeRow(child, run) {
			return true
		}
	}
	return false
}

// workflowTreeChildRows are the rows beneath row the step filter admits.
func (m Model) workflowTreeChildRows(row workflowTreeRow, run workflow.ExecutionState) []workflowTreeRow {
	var children []workflowTreeRow
	for _, step := range m.workflowTreeChildSteps(row) {
		if child := row.childRow(step); m.workflowStepFilter.admits(run, child.runID) {
			children = append(children, child)
		}
	}
	return children
}

// showsWorkflowTreeChildren reports whether row's steps are listed: when it
// is expanded, and during a search, which opens the way to every match.
func (m Model) showsWorkflowTreeChildren(row workflowTreeRow) bool {
	return row.canExpand() && (m.workflowTreeQuery != "" || m.isWorkflowTreeRowExpanded(row))
}

// searchWorkflowTree filters the tree to query, first reading every folder
// step's sub-workflow so matches inside folders never opened are found.
func (m Model) searchWorkflowTree(query string) Model {
	m.workflowTreeQuery = strings.ToLower(query)
	if m.workflowTreeQuery != "" {
		for _, wf := range m.workflows {
			m = m.loadWorkflowTreeFoldersBeneath(workflowTreeRow{workflow: wf})
		}
	}
	m.workflowCursor = 0
	if first := m.firstWorkflowTreeMatch(); first >= 0 {
		m.workflowCursor = first
	}
	m.workflowPreviewScroll = 0
	return m
}

func (m Model) loadWorkflowTreeFoldersBeneath(row workflowTreeRow) Model {
	for _, step := range m.workflowTreeChildSteps(row) {
		if !step.IsFolder() {
			continue
		}
		child := row.childRow(step)
		m = m.loadWorkflowTreeFolder(child)
		m = m.loadWorkflowTreeFoldersBeneath(child)
	}
	return m
}

func (m Model) firstWorkflowTreeMatch() int {
	if matches := m.workflowTreeMatches(); len(matches) > 0 {
		return matches[0]
	}
	return -1
}

// workflowTreeMatchCount is how many rows match the search.
func (m Model) workflowTreeMatchCount() int {
	return len(m.workflowTreeMatches())
}

// workflowTreeMatches are the indexes of the rows that match the search, none without one.
func (m Model) workflowTreeMatches() []int {
	if m.workflowTreeQuery == "" {
		return nil
	}
	var matches []int
	for i, row := range m.workflowTreeRows() {
		if m.matchesWorkflowTreeQuery(row) {
			matches = append(matches, i)
		}
	}
	return matches
}

func (m Model) hasWorkflowTreeQuery() bool { return m.workflowTreeQuery != "" }

// jumpToWorkflowTreeMatch moves the cursor to the next (or previous) match, wrapping around.
func (m Model) jumpToWorkflowTreeMatch(forward bool) Model {
	matches := m.workflowTreeMatches()
	if len(matches) == 0 {
		return m
	}
	target := matches[0]
	if forward {
		if next := slices.IndexFunc(matches, func(row int) bool { return row > m.workflowCursor }); next >= 0 {
			target = matches[next]
		}
	} else {
		target = matches[len(matches)-1]
		for _, row := range slices.Backward(matches) {
			if row < m.workflowCursor {
				target = row
				break
			}
		}
	}
	m.workflowCursor = target
	m.workflowPreviewScroll = 0
	return m
}

func handleNextMatchKey(m Model) (Model, tea.Cmd) {
	return m.jumpToWorkflowTreeMatch(true), nil
}

func handlePrevMatchKey(m Model) (Model, tea.Cmd) {
	return m.jumpToWorkflowTreeMatch(false), nil
}
