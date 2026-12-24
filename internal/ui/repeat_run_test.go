package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/runstats"
	"github.com/jaforsgren/postOffice/internal/workflow"
)

const repeatTestDuration = 10 * time.Millisecond

func TestParseRepeatCount(t *testing.T) {
	if count, err := parseRepeatCount([]string{" 3 "}); err != nil || count != 3 {
		t.Errorf("parseRepeatCount(3) = %d, %v; want 3", count, err)
	}
	if count, err := parseRepeatCount([]string{"1000"}); err != nil || count != maxRepeatRunCount {
		t.Errorf("parseRepeatCount(max) = %d, %v; want %d", count, err, maxRepeatRunCount)
	}

	failures := []struct {
		args []string
		want error
	}{
		{nil, errMissingRepeatCount},
		{[]string{" "}, errMissingRepeatCount},
		{[]string{"0"}, errInvalidRepeatCount},
		{[]string{"-2"}, errInvalidRepeatCount},
		{[]string{"many"}, errInvalidRepeatCount},
		{[]string{"2.5"}, errInvalidRepeatCount},
		{[]string{"1001"}, errRepeatCountTooLarge},
	}
	for _, tc := range failures {
		if _, err := parseRepeatCount(tc.args); !errors.Is(err, tc.want) {
			t.Errorf("parseRepeatCount(%q): expected %v, got %v", tc.args, tc.want, err)
		}
	}
}

func TestRepeatRunKey_PromptsForTheCountInTheCommandBar(t *testing.T) {
	m := pressKeys(t, slowRequestModel(t), runes(repeatRunKey))

	if !m.commandMode || m.commandInput.Value() != repeatCommandName+" " {
		t.Errorf("expected the command bar on %q, got mode %v with %q", repeatCommandName+" ", m.commandMode, m.commandInput.Value())
	}
}

func TestRepeatRunKey_NeedsARequest(t *testing.T) {
	m := slowRequestModel(t)
	m.currentItems = nil

	m = pressKeys(t, m, runes(repeatRunKey))

	if m.commandMode || m.statusMessage != "Select a request to repeat" {
		t.Errorf("expected no prompt and an explanation, got mode %v, %q", m.commandMode, m.statusMessage)
	}
}

func TestRepeatCommand_InvalidCountIsReported(t *testing.T) {
	m, cmd := handleRepeatCommand(slowRequestModel(t), []string{"0"})

	if cmd != nil || m.requestRepeat != nil {
		t.Fatal("expected nothing to run")
	}
	if !m.statusIsError || !strings.Contains(m.statusMessage, errInvalidRepeatCount.Error()) {
		t.Errorf("expected the invalid count error, got %q", m.statusMessage)
	}
}

// startRepeat runs :repeat count on the selected request.
func startRepeat(t *testing.T, m Model, count string) Model {
	t.Helper()
	m, cmd := m.commandRegistry.ExecuteCommand(m, repeatCommandAlias, []string{count})
	if cmd == nil || m.requestRepeat == nil {
		t.Fatalf("expected a repeat run to start, got %q", m.statusMessage)
	}
	return m
}

func completeSend(t *testing.T, m Model, msg requestFinishedMsg) Model {
	t.Helper()
	msg.ItemID = m.requestItemID(nil, slowRequest)
	msg.ItemName = slowRequest
	updated, _ := m.Update(msg)
	return updated.(Model)
}

func sentWith(statusCode int, status string) requestFinishedMsg {
	return requestFinishedMsg{Response: &internalhttp.Response{StatusCode: statusCode, Status: status, Duration: repeatTestDuration}}
}

func TestRequestRepeat_SendsEachIterationAndSummarises(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := startRepeat(t, slowRequestModel(t), "3")

	if row := ansi.Strip(m.formatItemLine(m.cursor, itemNameWidth)); !strings.Contains(row, "▶ 1/3") {
		t.Errorf("expected the row to show the progress, got %q", row)
	}

	m = completeSend(t, m, sentWith(200, "200 OK"))
	if m.requestRepeat == nil || len(m.inFlightRequests) != 1 || !strings.HasPrefix(m.statusMessage, "Repeat ▶ 2/3") {
		t.Fatalf("expected the second iteration sent, got %q with %d in flight", m.statusMessage, len(m.inFlightRequests))
	}
	m = completeSend(t, m, sentWith(500, "500 Internal Server Error"))
	last := sentWith(200, "200 OK")
	m = completeSend(t, m, last)

	if m.requestRepeat != nil || len(m.inFlightRequests) != 0 {
		t.Fatal("expected the run finished with nothing in flight")
	}
	if m.requestHistory.Len() != 3 {
		t.Errorf("expected every iteration in history, got %d", m.requestHistory.Len())
	}
	want := runstats.Summary{Planned: 3, Completed: 3, Passed: 2, Failed: 1, Min: repeatTestDuration, Avg: repeatTestDuration, Max: repeatTestDuration}
	if m.requestRepeatResult == nil || m.requestRepeatResult.summary != want {
		t.Fatalf("expected summary %+v, got %+v", want, m.requestRepeatResult)
	}
	if !strings.Contains(m.statusMessage, "3/3 iterations: 2 passed, 1 failed · min 10ms avg 10ms max 10ms") {
		t.Errorf("expected the summary in the status, got %q", m.statusMessage)
	}
	if m.lastResponse != last.Response || !slices.ContainsFunc(m.buildResponseLines(), func(line string) bool { return strings.Contains(line, repeatRunHeading) }) {
		t.Error("expected the last response shown headed by the repeat summary")
	}
}

func TestRequestRepeat_CancellingStopsTheRun(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := startRepeat(t, slowRequestModel(t), "3")
	m = completeSend(t, m, sentWith(200, "200 OK"))

	m = completeSend(t, m, requestFinishedMsg{Cancelled: true, Response: &internalhttp.Response{}})

	if m.requestRepeat != nil || len(m.inFlightRequests) != 0 {
		t.Fatal("expected the run stopped with nothing in flight")
	}
	if !strings.HasPrefix(m.statusMessage, "Cancelled repeat") || !strings.Contains(m.statusMessage, "1/3 iterations") {
		t.Errorf("expected the cancellation with the completed count, got %q", m.statusMessage)
	}
}

func TestRequestRepeat_OneRunAtATime(t *testing.T) {
	m := startRepeat(t, slowRequestModel(t), "2")

	m, cmd := handleRepeatCommand(m, []string{"2"})

	if cmd != nil || !strings.Contains(m.statusMessage, "still running") {
		t.Errorf("expected a second repeat run refused, got %q", m.statusMessage)
	}
}

func TestWorkflowRepeat_RunsTheWorkflowAsIterations(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := workflowKeysTestModel()
	m.mode = ViewWorkflows

	m, cmd := handleRepeatCommand(m, []string{"4"})

	if cmd == nil || m.workflowChan == nil {
		t.Fatalf("expected the workflow to start, got %q", m.statusMessage)
	}
	if !strings.Contains(m.statusMessage, "4 iterations") {
		t.Errorf("expected the run to use 4 iterations, got %q", m.statusMessage)
	}
	if !m.runSettings.isDefault() {
		t.Errorf("expected :runopts left unchanged, got %+v", m.runSettings)
	}
}

func multiIterationState() workflow.ExecutionState {
	base := time.Now()
	step := func(iteration int, status string, start time.Duration) *workflow.StepState {
		return &workflow.StepState{ID: "s", Iteration: iteration, Status: status, StartedAt: base.Add(start), FinishedAt: base.Add(start + repeatTestDuration)}
	}
	return workflow.ExecutionState{
		WorkflowName: "Panel",
		Status:       workflow.StatusFailed,
		Error:        workflow.ErrStepsFailed.Error(),
		Iteration:    2,
		Iterations:   2,
		Steps:        []*workflow.StepState{step(1, workflow.StatusSuccess, 0), step(2, workflow.StatusFailed, time.Second)},
	}
}

func TestIterationSummaryLine(t *testing.T) {
	if line := iterationSummaryLine(workflow.ExecutionState{Iteration: 1, Iterations: 1}); line != "" {
		t.Errorf("expected no summary for a single iteration, got %q", line)
	}
	want := "2/2 iterations: 1 passed, 1 failed · min 10ms avg 10ms max 10ms"
	if line := iterationSummaryLine(multiIterationState()); line != want {
		t.Errorf("got %q, want %q", line, want)
	}
}

func TestWorkflowDone_StatusSummarisesIterations(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := workflowKeysTestModel()

	updated, _ := m.Update(workflowProgressMsg{State: multiIterationState(), Done: true})
	m = updated.(Model)

	if !strings.HasSuffix(m.statusMessage, iterationSummarySep+iterationSummaryLine(multiIterationState())) {
		t.Errorf("expected the iteration summary in the status, got %q", m.statusMessage)
	}
}
