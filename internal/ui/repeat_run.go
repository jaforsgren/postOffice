package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/runstats"
	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	// repeatRunKey prompts for a count; digits can't be a count prefix since 1-4 switch views.
	repeatRunKey       = "#"
	repeatCommandName  = "repeat"
	repeatCommandAlias = "rep"
	minRepeatRunCount  = 1
	maxRepeatRunCount  = 1000
	repeatRunHeading   = "REPEAT RUN"
	repeatCountErrorOp = "Cannot repeat"
	// iterationSummarySep joins a workflow run's status and its iterations' summary.
	iterationSummarySep = " · "
)

// repeatRunModes are the views a repeat run starts from: the selected request
// in Requests, the selected row's workflow in Workflows.
var repeatRunModes = []ViewState{ViewRequests, ViewWorkflows}

var (
	errMissingRepeatCount  = errors.New("missing repeat count")
	errInvalidRepeatCount  = fmt.Errorf("repeat count must be a whole number of at least %d", minRepeatRunCount)
	errRepeatCountTooLarge = fmt.Errorf("repeat count must be at most %d", maxRepeatRunCount)
)

// parseRepeatCount reads the :repeat argument: a whole number from
// minRepeatRunCount to maxRepeatRunCount.
func parseRepeatCount(args []string) (int, error) {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return 0, fmt.Errorf("%w (:%s <n>)", errMissingRepeatCount, repeatCommandName)
	}
	value := strings.TrimSpace(args[0])
	count, err := strconv.Atoi(value)
	switch {
	case err != nil || count < minRepeatRunCount:
		return 0, fmt.Errorf("%w: %q", errInvalidRepeatCount, value)
	case count > maxRepeatRunCount:
		return 0, fmt.Errorf("%w: %d", errRepeatCountTooLarge, count)
	}
	return count, nil
}

// handleRepeatRunKey opens the command bar on ":repeat " so the count is
// typed there, with its history and esc to back out.
func handleRepeatRunKey(m Model) (Model, tea.Cmd) {
	if problem := m.repeatRunProblem(); problem != "" {
		return m, m.setStatus(problem)
	}
	m.commandMode = true
	m.commandInput.SetValue(repeatCommandName + " ")
	m.commandInput.CursorEnd()
	return m, m.commandInput.Focus()
}

// repeatRunProblem explains why the current view has nothing to repeat, or
// is empty when its selection can be repeated.
func (m Model) repeatRunProblem() string {
	switch m.mode {
	case ViewRequests:
		if item, ok := m.selectedItem(); ok && item.IsRequest() {
			return ""
		}
		return "Select a request to repeat"
	case ViewWorkflows:
		if _, ok := m.selectedListWorkflow(); ok {
			return ""
		}
		return "Select a workflow to repeat"
	}
	return "Repeat runs start from the Requests or Workflows view"
}

func handleRepeatCommand(m Model, args []string) (Model, tea.Cmd) {
	if problem := m.repeatRunProblem(); problem != "" {
		return m, m.setStatus(problem)
	}
	count, err := parseRepeatCount(args)
	if err != nil {
		return m, m.setError(repeatCountErrorOp, err)
	}
	if m.mode == ViewWorkflows {
		return withSelectedWorkflow(func(m Model) (Model, tea.Cmd) {
			return m.startWorkflowRepeat(m.activeWorkflow, count)
		})(m)
	}
	item, _ := m.selectedItem()
	return m.startRequestRepeat(item, m.folderPathForCursor(), count)
}

// startWorkflowRepeat runs wf count times in a row as one run of count
// iterations, the runner's own repetition, so :runopts iterations is
// overridden for this run only.
func (m Model) startWorkflowRepeat(wf *workflow.Workflow, count int) (Model, tea.Cmd) {
	settings := m.runSettings
	m.runSettings.iterations = count
	m, cmd := m.startWorkflow(wf)
	m.runSettings = settings
	return m, cmd
}

// requestRepeatRun sends one request again each time the previous send
// completes, through executeRequest like any other send.
type requestRepeatRun struct {
	itemID         string
	item           postman.Item
	viewFolderPath []string
	planned        int
	outcomes       []runstats.Outcome
	// lastResponse is the last completed send's, the one the result shows with.
	lastResponse *http.Response
}

func (r *requestRepeatRun) iteration() int { return len(r.outcomes) + 1 }

// progressLabel is the send in progress out of the planned ones, e.g. "▶ 3/10".
func (r *requestRepeatRun) progressLabel() string {
	return fmt.Sprintf("%s %d/%d", workflow.StatusIcon(workflow.StatusRunning), r.iteration(), r.planned)
}

// requestRepeatResult is a finished request repeat run.
type requestRepeatResult struct {
	itemName     string
	summary      runstats.Summary
	lastResponse *http.Response
}

func (m Model) startRequestRepeat(item postman.Item, viewFolderPath []string, count int) (Model, tea.Cmd) {
	if m.requestRepeat != nil {
		return m, m.setStatus(fmt.Sprintf("Repeat run of %q is still running", m.requestRepeat.item.Name))
	}
	if m.prerequisiteRun != nil {
		return m, m.setStatus(fmt.Sprintf("Prerequisites for %q are still running", m.prerequisiteRun.target().path))
	}
	m.requestRepeat = &requestRepeatRun{
		itemID:         m.requestItemID(viewFolderPath, item.Name),
		item:           item,
		viewFolderPath: slices.Clone(viewFolderPath),
		planned:        count,
	}
	return m.sendRepeatIteration()
}

func (m Model) sendRepeatIteration() (Model, tea.Cmd) {
	run := m.requestRepeat
	m, cmd := m.executeRequest(run.item, run.viewFolderPath)
	if cmd == nil {
		return m.finishRequestRepeat(fmt.Sprintf("Repeat of %q stopped (%s)", run.item.Name, m.statusMessage)), nil
	}
	m.setStatus(fmt.Sprintf("Repeat %s: %s", run.progressLabel(), m.statusMessage))
	return m, cmd
}

// continueRequestRuns advances the prerequisite chain and the repeat run
// that msg completes a send of.
func (m Model) continueRequestRuns(msg requestFinishedMsg) (Model, tea.Cmd) {
	m, prerequisiteCmd := m.continuePrerequisiteRun(msg)
	m, repeatCmd := m.continueRequestRepeat(msg)
	return m, tea.Batch(prerequisiteCmd, repeatCmd)
}

// continueRequestRepeat sends the next iteration when msg completes the
// current one, and finishes the run after the last or a cancelled one.
func (m Model) continueRequestRepeat(msg requestFinishedMsg) (Model, tea.Cmd) {
	run := m.requestRepeat
	if run == nil || msg.ItemID != run.itemID {
		return m, nil
	}
	if msg.Cancelled {
		return m.finishRequestRepeat(fmt.Sprintf("Cancelled repeat of %q", run.item.Name)), nil
	}

	next := *run
	next.outcomes = append(slices.Clone(run.outcomes), runstats.Outcome{
		Duration: msg.Response.Duration,
		Failed:   executionFailure(msg.Response, msg.TestResult) != "",
	})
	next.lastResponse = msg.Response
	m.requestRepeat = &next
	if len(next.outcomes) == next.planned {
		return m.finishRequestRepeat(fmt.Sprintf("Repeated %q", run.item.Name)), nil
	}
	return m.sendRepeatIteration()
}

func (m Model) finishRequestRepeat(label string) Model {
	run := m.requestRepeat
	m.requestRepeat = nil
	summary := runstats.Summarize(run.planned, run.outcomes)
	if summary.Completed > 0 {
		m.requestRepeatResult = &requestRepeatResult{itemName: run.item.Name, summary: summary, lastResponse: run.lastResponse}
	}
	m.setStatus(fmt.Sprintf("%s — %s", label, formatRepeatSummary(summary)))
	return m
}

// formatRepeatSummary renders a repeat run's totals on one line, e.g.
// "10/10 iterations: 9 passed, 1 failed · min 12ms avg 20ms max 41ms".
func formatRepeatSummary(summary runstats.Summary) string {
	line := fmt.Sprintf("%d/%d iterations: %d passed, %d failed", summary.Completed, summary.Planned, summary.Passed, summary.Failed)
	if summary.Completed == 0 {
		return line
	}
	return fmt.Sprintf("%s · min %s avg %s max %s", line, formatElapsed(summary.Min), formatElapsed(summary.Avg), formatElapsed(summary.Max))
}

// iterationSummaryLine totals a multi-iteration workflow run's iterations,
// or is empty for a single-iteration run.
func iterationSummaryLine(state workflow.ExecutionState) string {
	if !state.IsMultiIteration() {
		return ""
	}
	return formatRepeatSummary(runstats.Summarize(state.Iterations, state.IterationOutcomes()))
}

// requestRepeatSection heads the response view while it shows the last
// response of the finished repeat run.
func (m Model) requestRepeatSection() []string {
	result := m.requestRepeatResult
	if result == nil || m.lastResponse == nil || result.lastResponse != m.lastResponse {
		return nil
	}
	return []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorSpecial).Render(repeatRunHeading),
		formatRepeatSummary(result.summary),
		MutedStyle.Render(fmt.Sprintf("Showing the last completed iteration of %s", result.itemName)),
		"",
	}
}
