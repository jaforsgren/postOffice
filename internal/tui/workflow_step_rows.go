package tui

import (
	"errors"
	"slices"

	"github.com/jaforsgren/postOffice/internal/workflow"
)

var errNoWorkflowStepSelected = errors.New("no step selected")

var errNestedWorkflowStep = errors.New("a sub-workflow's step belongs to its folder's workflow: run it alone with x, or change it in that folder's workflow")

// selectedWorkflowRow is the step under the workflows tree cursor; false on a workflow's own row.
func (m Model) selectedWorkflowRow() (workflowTreeRow, bool) {
	row, ok := m.selectedWorkflowTreeRow()
	return row, ok && !row.isWorkflow()
}

// selectedTopLevelStepIndex is the selected step's index among its
// workflow's own steps, for actions that change or partly run them.
func (m Model) selectedTopLevelStepIndex() (int, error) {
	row, ok := m.selectedWorkflowRow()
	if !ok {
		return 0, errNoWorkflowStepSelected
	}
	if row.depth() > 1 {
		return 0, errNestedWorkflowStep
	}
	return slices.IndexFunc(row.workflow.Steps, func(step workflow.Step) bool { return step.ID == row.step.ID }), nil
}

// selectedRunStepState is the selected step's state in its workflow's latest run.
func (m Model) selectedRunStepState() *workflow.StepState {
	row, ok := m.selectedWorkflowRow()
	if !ok {
		return nil
	}
	return m.workflowRunStepState(row.workflow, row.runID)
}

// ranSubSteps are the steps the latest iteration of state listed directly
// inside the folder step runID.
func ranSubSteps(state workflow.ExecutionState, runID string) []workflow.Step {
	var steps []workflow.Step
	for _, ss := range state.Steps {
		if ss.Iteration != state.Iteration || len(ss.Groups) == 0 || ss.Groups[len(ss.Groups)-1] != runID {
			continue
		}
		steps = append(steps, workflow.Step{ID: workflow.LocalStepID(ss.ID), Request: ss.Request, Folder: ss.Folder})
	}
	return steps
}
