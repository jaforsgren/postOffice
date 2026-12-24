package ui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/lipgloss"
)

const (
	stepPanelNotRunMessage     = "Not run yet — press " + runKey + " to run the workflow"
	stepPanelNoLogsMessage     = "(no logs)"
	stepPanelNoResponseMessage = "No request was sent for this step in this run"
)

// buildStepPanelLines lays out the selected step's run: header, its logs, then
// the request sent and response received. Lines are wrapped to width so long
// tokens and test failures stay readable instead of being cut off.
func (m Model) buildStepPanelLines(width int) []string {
	step, ok := m.selectedWorkflowStep()
	if !ok {
		return []string{noItemSelectedMessage}
	}

	ss := m.selectedRunStepState()
	if ss == nil {
		return wrapLines([]string{
			styledRunStyler.title(step.ID),
			MutedStyle.Render(stepTargetLabel(step)),
			"",
			MutedStyle.Render(stepPanelNotRunMessage),
		}, width)
	}

	lines := []string{
		styledRunStyler.title(ss.ID) + " " + styledRunStyler.status(ss.Status, "["+ss.Status+"]") + MutedStyle.Render(stepElapsedLabel(ss)),
		MutedStyle.Render(ss.Target()),
	}
	if ss.Total > 1 {
		lines = append(lines, MutedStyle.Render(fmt.Sprintf("attempt %d/%d", ss.Progress, ss.Total)))
	}
	// StepIndex holds the latest iteration's state, so the panel shows that iteration.
	if m.workflowState.IsMultiIteration() {
		lines = append(lines, MutedStyle.Render(fmt.Sprintf("iteration %d/%d", ss.Iteration, m.workflowState.Iterations)))
	}

	lines = append(lines, "")
	lines = append(lines, m.stepLogLines(ss)...)
	lines = append(lines, "")
	lines = append(lines, stepExchangeLines(m, ss)...)

	return wrapLines(lines, width)
}

// stepExchangeLines is the request a step run sent and the response it got,
// or a placeholder when it got none.
func stepExchangeLines(m Model, ss *workflow.StepState) []string {
	if ss.LastResponse == nil {
		return []string{MutedStyle.Render(stepPanelNoResponseMessage)}
	}
	return m.exchangeLines(ss.LastResponse)
}

// exchangeLines is the request response records as sent, then response itself.
func (m Model) exchangeLines(response *http.Response) []string {
	m.lastResponse = response
	lines := m.buildRequestSection()
	lines = append(lines, "")
	return append(lines, m.buildResponseSection()...)
}

func (m Model) stepPanelBorderColor() lipgloss.Color {
	if ss := m.selectedRunStepState(); ss != nil && ss.LastResponse != nil {
		return responseBorderColor(ss.LastResponse)
	}
	return ColorPopup
}

// stepLogLines is the LOGS section of one step run: its log messages (script
// console output, test results, errors), or a placeholder when it has none.
func (m Model) stepLogLines(ss *workflow.StepState) []string {
	lines := []string{lipgloss.NewStyle().Bold(true).Foreground(ColorWarning).Render("LOGS")}
	logs := m.stepRunLogs(ss)
	if len(logs) == 0 {
		return append(lines, MutedStyle.Render(stepPanelNoLogsMessage))
	}
	for _, msg := range logs {
		lines = append(lines, styleLogMessage(msg, styledRunStyler))
	}
	return lines
}

// stepRunLogs is the unstyled log messages of one step run, in order.
func (m Model) stepRunLogs(ss *workflow.StepState) []string {
	stepLogs, _ := groupLogsByStep(m.workflowState)
	return stepLogs[stepRunKeyOf(ss)]
}

func (m Model) selectedWorkflowStep() (workflow.Step, bool) {
	row, ok := m.selectedWorkflowRow()
	return row.step, ok
}

// selectedStepResponse is the selected step's latest response, preferring the
// current run's so a step that did not send this run shows nothing rather
// than an older response, and its execution when that response was recorded.
func (m Model) selectedStepResponse() (*http.Response, *RequestExecution) {
	step, ok := m.selectedWorkflowStep()
	if !ok || m.collection == nil {
		return nil, nil
	}
	execution, executed := m.requestExecutions[m.workflowStepItemID(step.Request)]

	if ss := m.selectedRunStepState(); ss != nil {
		if executed && execution.Response == ss.LastResponse {
			return ss.LastResponse, execution
		}
		return ss.LastResponse, nil
	}
	if executed && execution.Response != nil {
		return execution.Response, execution
	}
	return nil, nil
}

// workflowRunStepState is the state of stepID in wf's latest run, or nil when
// wf has not run.
func (m Model) workflowRunStepState(wf *workflow.Workflow, stepID string) *workflow.StepState {
	run, ok := m.latestWorkflowRun(wf)
	if !ok || run.StepIndex == nil {
		return nil
	}
	return run.StepIndex[stepID]
}

func wrapLines(lines []string, width int) []string {
	wrap := lipgloss.NewStyle().Width(width)
	var wrapped []string
	for _, line := range lines {
		wrapped = append(wrapped, strings.Split(wrap.Render(line), "\n")...)
	}
	return wrapped
}

// maxSidePanelScroll is how far the right pane of a workflow split view can
// scroll when buildLines fills it.
func (m Model) maxSidePanelScroll(buildLines func(width int) []string) int {
	layout := m.calculateRequestSplitLayout()
	lineCount := len(buildLines(paneInnerWidth(layout.rightWidth)))
	return maxPaneScroll(lineCount, paneInnerHeight(layout.listHeight))
}
