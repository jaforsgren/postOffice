package ui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/lipgloss"
)

const (
	workflowsListTitle        = "WORKFLOWS"
	noWorkflowsMessage        = "No workflows found."
	createWorkflowHintMessage = "Create one with: :wf new <id>"
	noStepsMessage            = "No steps defined."
	workflowPreviewStepsTitle = "STEPS"
)

var (
	workflowMetaStyle    = MutedStyle
	workflowHeadingStyle = lipgloss.NewStyle().Bold(true).Foreground(ColorWarning)
)

// renderWorkflowsListWithPreview shows the workflows tree on the left and
// the selected row's side pane on the right.
func (m Model) renderWorkflowsListWithPreview() string {
	layout := m.calculateRequestSplitLayout()
	paneHeight := paneInnerHeight(layout.listHeight)

	list := renderSplitPane(
		strings.Join(m.buildWorkflowTreeLines(paneInnerWidth(layout.listWidth), paneHeight), "\n"),
		layout.listWidth, layout.listHeight, ColorWindow,
	)
	preview := renderSplitPane(
		scrolledContent(m.buildWorkflowSidePaneLines(paneInnerWidth(layout.rightWidth)), m.workflowPreviewScroll, paneHeight),
		layout.rightWidth, layout.listHeight, m.stepPanelBorderColor(),
	)

	return lipgloss.JoinHorizontal(lipgloss.Top, list, preview)
}

// lastRunStatus is the status of wf's latest run, or pending when it has not run.
func (m Model) lastRunStatus(wf *workflow.Workflow) string {
	if run, ok := m.latestWorkflowRun(wf); ok && run.Status != "" {
		return run.Status
	}
	return workflow.StatusPending
}

// buildWorkflowSidePaneLines is the selected step's run output, or on a
// workflow's own row the workflow's preview.
func (m Model) buildWorkflowSidePaneLines(width int) []string {
	if _, onStep := m.selectedWorkflowRow(); onStep {
		return m.buildStepPanelLines(width)
	}
	return m.buildWorkflowPreviewLines(width)
}

// buildWorkflowPreviewLines lays out the selected workflow: its header (name,
// description, step count, last run summary) and every step with its request,
// scripts and status in the last run, wrapped to width.
func (m Model) buildWorkflowPreviewLines(width int) []string {
	wf, ok := m.selectedListWorkflow()
	if !ok {
		return []string{noItemSelectedMessage}
	}

	lines := append(m.workflowHeaderLines(wf), "", workflowHeadingStyle.Render(workflowPreviewStepsTitle))
	if len(wf.Steps) == 0 {
		lines = append(lines, MutedStyle.Render(noStepsMessage))
	}
	for i, step := range wf.Steps {
		lines = append(lines, m.workflowPreviewStepLine(wf, i, step))
	}
	return wrapLines(lines, width)
}

func (m Model) workflowPreviewStepLine(wf *workflow.Workflow, index int, step workflow.Step) string {
	status := workflow.StatusPending
	elapsed := ""
	if ss := m.workflowRunStepState(wf, step.ID); ss != nil {
		status = ss.Status
		elapsed = stepElapsedLabel(ss)
	}

	line := workflowMetaStyle.Render(fmt.Sprintf("[%d]", index+1)) + " " +
		workflowStatusStyle(status).Render(workflow.StatusIcon(status)) + " " +
		step.ID + "  " + MutedStyle.Render(stepTargetLabel(step))
	if annotations := stepScriptAnnotations(step); annotations != "" {
		line += " " + workflowMetaStyle.Render(annotations)
	}
	return line + workflowMetaStyle.Render(elapsed)
}

// workflowHeaderLines is the title (with run indicator), description, step
// count and version, and the summary of wf's finished run.
func (m Model) workflowHeaderLines(wf *workflow.Workflow) []string {
	lines := []string{styledRunStyler.title(wf.Name) + m.workflowRunIndicator(wf)}
	if wf.Description != "" {
		lines = append(lines, MutedStyle.Render(wf.Description))
	}
	meta := fmt.Sprintf("Steps: %d", len(wf.Steps))
	if wf.Version > 0 {
		meta += fmt.Sprintf("  v%d", wf.Version)
	}
	lines = append(lines, workflowMetaStyle.Render(meta))
	if run, ok := m.latestWorkflowRun(wf); ok && isRunFinished(run.Status) {
		lines = append(lines, workflowMetaStyle.Render(runSummaryLine(run)))
		if iterations := iterationSummaryLine(run); iterations != "" {
			lines = append(lines, workflowMetaStyle.Render(iterations))
		}
	}
	return lines
}

// stepScriptAnnotations marks the scripts a step runs, e.g. "[pre] [post]".
func stepScriptAnnotations(step workflow.Step) string {
	var annotations []string
	if step.PreScript != "" {
		annotations = append(annotations, "[pre]")
	}
	if step.PostScript != "" {
		annotations = append(annotations, "[post]")
	}
	return strings.Join(annotations, " ")
}

// selectedListWorkflow is the workflow of the workflows tree row under the
// cursor: the workflow itself or the one a selected step belongs to.
func (m Model) selectedListWorkflow() (*workflow.Workflow, bool) {
	row, ok := m.selectedWorkflowTreeRow()
	return row.workflow, ok
}
