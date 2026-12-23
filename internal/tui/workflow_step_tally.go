package tui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/workflow"
)

// stepTally counts how a workflow's or folder step's own steps fared in its
// latest run.
type stepTally struct {
	total  int
	passed int
	failed int
	// position is the 1-based position of the step running now; 0 when none is.
	position int
}

// tallySteps counts the steps with the given run IDs by their state in run.
func tallySteps(runIDs []string, run workflow.ExecutionState) stepTally {
	tally := stepTally{total: len(runIDs)}
	for i, runID := range runIDs {
		switch status := stepStatus(run.StepIndex[runID]); {
		case stepFilterPassed.matches(status):
			tally.passed++
		case stepFilterFailed.matches(status):
			tally.failed++
		case status == workflow.StatusRunning && tally.position == 0:
			tally.position = i + 1
		}
	}
	return tally
}

// childRunIDs are the run IDs of steps inside the folder step parentRunID,
// or of a workflow's own steps when parentRunID is empty.
func childRunIDs(parentRunID string, steps []workflow.Step) []string {
	ids := make([]string, len(steps))
	for i, step := range steps {
		ids[i] = workflow.QualifiedStepID(parentRunID, step.ID)
	}
	return ids
}

// tallyLabel is the step the tally's run is on and how many steps passed
// and failed, e.g. "  ▶ 3/10  ✓ 2 passed  ✗ 1 failed"; empty before any ran.
func tallyLabel(tally stepTally, paint rowPainter) string {
	var label strings.Builder
	if tally.position > 0 {
		label.WriteString(paint.subtle("  ") + paint.status(workflow.StatusRunning,
			fmt.Sprintf("%s %d/%d", workflow.StatusIcon(workflow.StatusRunning), tally.position, tally.total)))
	}
	if tally.passed > 0 {
		label.WriteString(paint.subtle("  ") + paint.status(workflow.StatusSuccess,
			fmt.Sprintf("%s %d passed", workflow.StatusIcon(workflow.StatusSuccess), tally.passed)))
	}
	if tally.failed > 0 {
		label.WriteString(paint.subtle("  ") + paint.status(workflow.StatusFailed,
			fmt.Sprintf("%s %d failed", workflow.StatusIcon(workflow.StatusFailed), tally.failed)))
	}
	return label.String()
}
