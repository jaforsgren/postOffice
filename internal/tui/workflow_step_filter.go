package tui

import (
	"fmt"
	"slices"

	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
)

// stepFilterKey cycles the step status filter of the workflows tree.
const stepFilterKey = "f"

// stepStatusFilter hides the workflow steps whose status in their
// workflow's latest run it does not admit.
type stepStatusFilter int

const (
	stepFilterAll stepStatusFilter = iota
	stepFilterFailed
	stepFilterPassed
	stepFilterPending
	stepFilterRunning
	stepFilterCount
)

var stepFilterLabels = [stepFilterCount]string{
	stepFilterAll:     "all",
	stepFilterFailed:  "failed",
	stepFilterPassed:  "passed",
	stepFilterPending: "pending",
	stepFilterRunning: "running",
}

func (f stepStatusFilter) String() string { return stepFilterLabels[f] }

func (f stepStatusFilter) next() stepStatusFilter { return (f + 1) % stepFilterCount }

// matches reports whether a step with status passes f. Stopped steps count
// as failed and skipped ones as pending, since neither passed.
func (f stepStatusFilter) matches(status string) bool {
	switch f {
	case stepFilterFailed:
		return status == workflow.StatusFailed || status == workflow.StatusStopped
	case stepFilterPassed:
		return status == workflow.StatusSuccess
	case stepFilterPending:
		return status == workflow.StatusPending || status == workflow.StatusSkipped
	case stepFilterRunning:
		return status == workflow.StatusRunning
	default:
		return true
	}
}

// admits reports whether the step runID of run is shown: its own status
// passes, or, for a folder step, a step of its sub-workflow's does, so the
// way to a matching sub-step stays visible.
func (f stepStatusFilter) admits(run workflow.ExecutionState, runID string) bool {
	if f == stepFilterAll || f.matches(stepStatus(run.StepIndex[runID])) {
		return true
	}
	return slices.ContainsFunc(run.Steps, func(ss *workflow.StepState) bool {
		return ss.Iteration == run.Iteration && slices.Contains(ss.Groups, runID) && f.matches(ss.Status)
	})
}

// stepStatus is ss's status, pending when the step has not run.
func stepStatus(ss *workflow.StepState) string {
	if ss == nil || ss.Status == "" {
		return workflow.StatusPending
	}
	return ss.Status
}

// handleStepFilterKey shows the next set of steps: all, failed, passed,
// pending, running, then all again.
func handleStepFilterKey(m Model) (Model, tea.Cmd) {
	m.workflowStepFilter = m.workflowStepFilter.next()
	m.workflowCursor = min(m.workflowCursor, max(len(m.workflowTreeRows())-1, 0))
	m.workflowPreviewScroll = 0
	m.statusMessage = fmt.Sprintf("Steps: %s  (%s for next)", m.workflowStepFilter, stepFilterKey)
	return m, nil
}

// stepFilterLabel marks a list heading with the filter in effect, or is
// empty when every step is shown.
func (m Model) stepFilterLabel() string {
	if m.workflowStepFilter == stepFilterAll {
		return ""
	}
	return " · " + m.workflowStepFilter.String()
}
