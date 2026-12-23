package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

var (
	treeExpandKeyMsg   = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(workflowTreeExpandKey)}
	treeCollapseKeyMsg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(workflowTreeCollapseKey)}
	treeJumpKeyMsg     = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(jumpToStepRequestKey)}
	stepFilterKeyMsg   = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(stepFilterKey)}
	treeEnterKeyMsg    = tea.KeyMsg{Type: tea.KeyEnter}
)

// workflowTreeTestModel lists the generated "policies/TEST" workflow (setup,
// the "invite" folder step running redeem, cleanup) in the workflows tree,
// with the cursor on the workflow.
func workflowTreeTestModel(t *testing.T) Model {
	t.Helper()
	m := folderRunTestModel(t, writeFolderRunCollection(t))
	wf, err := workflow.NewFolderPathWorkflow(m.collection, testFolderPath)
	if err != nil {
		t.Fatal(err)
	}
	m.workflows = []*workflow.Workflow{wf}
	m.workflowOwners = map[*workflow.Workflow]string{wf: m.collection.Info.Name}
	m.mode = ModeWorkflows
	m.height = splitTestHeight
	return m
}

// withTreeRun gives the tree's workflow a run in progress: setup passed,
// invite's redeem failed and cleanup is running.
func withTreeRun(m Model) Model {
	wf := m.workflows[0]
	m.workflowState = workflow.ExecutionState{
		WorkflowID: wf.ID,
		Status:     workflow.StatusRunning,
		Iteration:  1,
		Steps: []*workflow.StepState{
			{ID: "setup", Status: workflow.StatusSuccess, Iteration: 1},
			{ID: "invite", Folder: "policies/TEST/invite", Status: workflow.StatusFailed, Iteration: 1},
			{ID: "invite/redeem", Request: "policies/TEST/invite/redeem", Groups: []string{"invite"}, Status: workflow.StatusFailed, Iteration: 1},
			{ID: "cleanup", Status: workflow.StatusRunning, Iteration: 1},
		},
	}
	m.workflowState.IndexSteps()
	return m
}

func treeRunIDs(m Model) []string {
	var ids []string
	for _, row := range m.workflowTreeRows() {
		ids = append(ids, row.runID)
	}
	return ids
}

func cursorOnTreeRow(t *testing.T, m Model, runID string) Model {
	t.Helper()
	index := slices.Index(treeRunIDs(m), runID)
	if index < 0 {
		t.Fatalf("no tree row %q in %v", runID, treeRunIDs(m))
	}
	m.workflowCursor = index
	return m
}

func plainTreeLines(m Model) string {
	return ansi.Strip(strings.Join(m.buildWorkflowTreeLines(splitTestWidth, splitTestHeight), "\n"))
}

func TestWorkflowTree_ExpandShowsStepsThenStepsIn(t *testing.T) {
	m := workflowTreeTestModel(t)

	m, _ = pressKey(m, treeExpandKeyMsg)
	if got := treeRunIDs(m); !slices.Equal(got, []string{"", "setup", "invite", "cleanup"}) {
		t.Fatalf("rows = %v, want the workflow's steps beneath it", got)
	}
	if m.workflowCursor != 0 {
		t.Errorf("cursor = %d, want it kept on the workflow while expanding", m.workflowCursor)
	}

	m, _ = pressKey(m, treeExpandKeyMsg)
	if m.workflowCursor != 1 {
		t.Errorf("cursor = %d, want a second l to step into the first step", m.workflowCursor)
	}
}

func TestWorkflowTree_CollapseStepsOutToParentThenFolds(t *testing.T) {
	m := workflowTreeTestModel(t)
	m, _ = pressKey(m, treeExpandKeyMsg)
	m = cursorOnTreeRow(t, m, "invite")
	m, _ = pressKey(m, treeExpandKeyMsg)
	m = cursorOnTreeRow(t, m, "invite/redeem")

	m, _ = pressKey(m, treeCollapseKeyMsg)
	if row, _ := m.selectedWorkflowTreeRow(); row.runID != "invite" {
		t.Fatalf("selected %q, want h to step out to the folder step", row.runID)
	}
	m, _ = pressKey(m, treeCollapseKeyMsg)
	if slices.Contains(treeRunIDs(m), "invite/redeem") {
		t.Errorf("rows = %v, want h on an open folder step to fold it", treeRunIDs(m))
	}
	m, _ = pressKey(m, treeCollapseKeyMsg)
	if row, _ := m.selectedWorkflowTreeRow(); !row.isWorkflow() {
		t.Errorf("selected %q, want h to step out to the workflow", row.runID)
	}
	if m.mode != ModeWorkflows {
		t.Errorf("mode = %v, want h to stay in the tree", m.mode)
	}
}

func TestWorkflowTree_DrawsGuidesMarkersAndFolderCounts(t *testing.T) {
	m := workflowTreeTestModel(t)
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(expandAllFoldersKey)})

	view := plainTreeLines(m)

	for _, want := range []string{
		workflowsListTitle + " (1)",
		workflowTreeExpandedMarker,
		workflowTreeGuideBranch + workflowTreeLeafMarker,
		workflowTreeGuideBranch + workflowTreeExpandedMarker,
		workflowTreeGuideLine + workflowTreeGuideLastBranch + workflowTreeLeafMarker,
		workflowTreeGuideLastBranch + workflowTreeLeafMarker,
		"(1)",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("tree lacks %q:\n%s", want, view)
		}
	}
}

func TestWorkflowTree_ShowsRunningStepAndFailures(t *testing.T) {
	m := withTreeRun(workflowTreeTestModel(t))
	m, _ = pressKey(m, treeExpandKeyMsg)

	workflowLine := ansi.Strip(m.workflowTreeLine(m.workflowTreeRows()[0], false, splitTestWidth))
	for _, want := range []string{"▶ 3/3", "✓ 1 passed", "✗ 1 failed"} {
		if !strings.Contains(workflowLine, want) {
			t.Errorf("workflow line = %q, want %q", workflowLine, want)
		}
	}

	m = cursorOnTreeRow(t, m, "invite")
	folderLine := ansi.Strip(m.workflowTreeLine(m.workflowTreeRows()[m.workflowCursor], false, splitTestWidth))
	if !strings.Contains(folderLine, "(1)") || !strings.Contains(folderLine, "✗ 1 failed") {
		t.Errorf("folder line = %q, want its step count and failure", folderLine)
	}
}

func TestStepFilter_CyclesThroughEveryFilterBackToAll(t *testing.T) {
	m := workflowTreeTestModel(t)

	var seen []stepStatusFilter
	for range stepFilterCount {
		m, _ = pressKey(m, stepFilterKeyMsg)
		seen = append(seen, m.workflowStepFilter)
	}

	want := []stepStatusFilter{stepFilterFailed, stepFilterPassed, stepFilterPending, stepFilterRunning, stepFilterAll}
	if !slices.Equal(seen, want) {
		t.Errorf("filters = %v, want %v", seen, want)
	}
}

func TestStepFilter_FailedKeepsTheWayToAFailedSubStep(t *testing.T) {
	m := withTreeRun(workflowTreeTestModel(t))
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(expandAllFoldersKey)})

	m.workflowStepFilter = stepFilterFailed

	if got := treeRunIDs(m); !slices.Equal(got, []string{"", "invite", "invite/redeem"}) {
		t.Errorf("tree rows = %v, want only the failed folder step and its failed step", got)
	}
	if !strings.Contains(plainTreeLines(m), workflowsListTitle+" (1) · failed") {
		t.Errorf("heading lacks the filter:\n%s", plainTreeLines(m))
	}
}

func TestStepFilter_ClampsTheCursorToTheRowsLeft(t *testing.T) {
	m := withTreeRun(workflowTreeTestModel(t))
	m, _ = pressKey(m, treeExpandKeyMsg)
	m = cursorOnTreeRow(t, m, "cleanup")

	for m.workflowStepFilter != stepFilterPassed {
		m, _ = pressKey(m, stepFilterKeyMsg)
	}

	if rows := m.workflowTreeRows(); m.workflowCursor >= len(rows) {
		t.Errorf("cursor = %d with %d rows", m.workflowCursor, len(rows))
	}
}

func TestJumpToStepRequest_OpensTheRequestsViewOnTheStepsRequest(t *testing.T) {
	m := workflowTreeTestModel(t)
	m, _ = pressKey(m, treeExpandKeyMsg)
	m = cursorOnTreeRow(t, m, "cleanup")

	m, _ = pressKey(m, treeJumpKeyMsg)

	if m.mode != ModeRequests {
		t.Fatalf("mode = %v (%s), want the requests view", m.mode, m.statusMessage)
	}
	if !slices.Equal(m.breadcrumb, testFolderPath) {
		t.Errorf("breadcrumb = %v, want %v", m.breadcrumb, testFolderPath)
	}
	if item, ok := m.selectedItem(); !ok || item.Name != "cleanup" {
		t.Errorf("cursor on %q, want the step's request", item.Name)
	}
}

func TestStepActions_TargetTheSelectedRowsWorkflow(t *testing.T) {
	m := workflowKeysTestModel()
	other := &workflow.Workflow{ID: "other-panel", Name: "Other", Steps: []workflow.Step{{ID: loginStepID, Request: "Auth/Login"}}}
	m.workflows = append(m.workflows, other)
	m = m.expandWorkflowTreeRow(workflowTreeRow{workflow: other})
	m.workflowCursor = m.workflowTreeRowIndex(other) + 1

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(runStepOnlyKey)})
	if m.cancelWorkflowRun != nil {
		defer m.cancelWorkflowRun()
	}

	if m.activeWorkflow != other || m.workflowState.WorkflowID != other.ID || m.mode != ModeWorkflows {
		t.Errorf("active %q, running %q, mode %v: want the selected row's workflow run from the tree", m.activeWorkflow.ID, m.workflowState.WorkflowID, m.mode)
	}
}

func TestWorkflowTreeInfo_OpensAStepsInfoOrAWorkflowsPreview(t *testing.T) {
	m := panelTestModel()
	m.activeWorkflow.Steps[0].Request = formRequestName

	onStep, _ := pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	if onStep.mode != ModeInfo || onStep.previousMode != ModeWorkflows {
		t.Errorf("mode %v (from %v, %q), want the step's info opened over the tree", onStep.mode, onStep.previousMode, onStep.statusMessage)
	}

	m.workflowCursor = m.workflowTreeRowIndex(m.activeWorkflow)
	onWorkflow, _ := pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	if onWorkflow.mode != ModeWorkflows || !onWorkflow.workflowPreviewOpen {
		t.Errorf("mode %v, preview %v, want the workflow's preview opened", onWorkflow.mode, onWorkflow.workflowPreviewOpen)
	}
}

func TestWorkflowSidePane_ShowsTheSelectedStepsRunOrTheWorkflowsSteps(t *testing.T) {
	m := panelTestModel()

	step := ansi.Strip(strings.Join(m.buildWorkflowSidePaneLines(splitTestWidth), "\n"))
	if !strings.Contains(step, loginPassLog) {
		t.Errorf("side pane on a step = %q, want its run's logs", step)
	}

	m.workflowCursor = m.workflowTreeRowIndex(m.activeWorkflow)
	preview := ansi.Strip(strings.Join(m.buildWorkflowSidePaneLines(splitTestWidth), "\n"))
	if !strings.Contains(preview, workflowPreviewStepsTitle) {
		t.Errorf("side pane on a workflow = %q, want its steps", preview)
	}
}

func TestWorkflowTreeSearch_FindsStepsInsideFoldersNeverOpened(t *testing.T) {
	m := workflowTreeTestModel(t)

	m = pressKeys(t, m, runes("/"), runes("REDEEM"), enterKey)

	if got := treeRunIDs(m); !slices.Equal(got, []string{"", "invite", "invite/redeem"}) {
		t.Fatalf("rows = %v, want the match and the way to it", got)
	}
	if row, _ := m.selectedWorkflowTreeRow(); row.runID != "invite/redeem" {
		t.Errorf("cursor on %q, want the first match", row.runID)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if got := treeRunIDs(m); !slices.Equal(got, []string{""}) || m.mode != ModeWorkflows {
		t.Errorf("rows after esc = %v (mode %v), want the search cleared", got, m.mode)
	}
}

func TestWorkflowTreeSearch_MatchesTheRequestAStepRuns(t *testing.T) {
	m := workflowTreeTestModel(t)

	m = m.searchWorkflowTree("policies/test/clean")

	if got := treeRunIDs(m); !slices.Equal(got, []string{"", "cleanup"}) {
		t.Errorf("rows = %v, want the step running that request", got)
	}
}

func TestNextEnvironmentKey_WorksInTheWorkflowsTree(t *testing.T) {
	m := workflowTreeTestModel(t)

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlN})

	if m.workflowStepFilter != stepFilterAll || !strings.Contains(m.statusMessage, "nvironment") {
		t.Errorf("filter %v, status %q, want ctrl+n to switch environments", m.workflowStepFilter, m.statusMessage)
	}
}

func TestWorkflowTreeChildSteps_StopsAtAFolderRunningItself(t *testing.T) {
	m := workflowTreeTestModel(t)
	looping := workflowTreeRow{
		workflow: m.workflows[0],
		step:     workflow.Step{ID: "again", Folder: "policies/TEST"},
		runID:    "again",
		guides:   []bool{true},
		folders:  []string{"policies/TEST"},
	}

	if steps := m.workflowTreeChildSteps(looping); steps != nil {
		t.Errorf("steps = %v, want none under a folder step that would run itself", steps)
	}
}

func TestJumpToStepRequest_OnAWorkflowRowExplains(t *testing.T) {
	m := workflowTreeTestModel(t)

	m, _ = pressKey(m, treeJumpKeyMsg)

	if m.mode != ModeWorkflows || m.statusMessage == "" {
		t.Errorf("mode = %v, status = %q, want to stay with a hint", m.mode, m.statusMessage)
	}
}

func TestTallySteps(t *testing.T) {
	run := workflow.ExecutionState{Steps: []*workflow.StepState{
		{ID: "a", Status: workflow.StatusSuccess},
		{ID: "b", Status: workflow.StatusStopped},
		{ID: "c", Status: workflow.StatusRunning},
	}}
	run.IndexSteps()

	got := tallySteps([]string{"a", "b", "c", "d"}, run)

	if want := (stepTally{total: 4, passed: 1, failed: 1, position: 3}); got != want {
		t.Errorf("tally = %+v, want %+v", got, want)
	}
}

func TestEnclosingRunIDs(t *testing.T) {
	if got := enclosingRunIDs("a/b/c"); !slices.Equal(got, []string{"a", "a/b"}) {
		t.Errorf("enclosingRunIDs = %v", got)
	}
	if got := enclosingRunIDs("a"); len(got) != 0 {
		t.Errorf("enclosingRunIDs(top level) = %v, want none", got)
	}
}

// openInWorkflowTree lists wf in the workflows tree (when it is not listed
// yet), makes it the active workflow and opens its row with the cursor on its
// first step: where step actions used to start from in the detail view.
func openInWorkflowTree(m Model, wf *workflow.Workflow) (Model, tea.Cmd) {
	if !slices.Contains(m.workflows, wf) {
		if m.workflowOwners == nil {
			m.workflowOwners = make(map[*workflow.Workflow]string)
		}
		m.workflowOwners[wf] = m.workflowCollectionName()
		m.workflows = append(m.workflows, wf)
	}
	m.mode = ModeWorkflows
	m.workflowCursor = m.workflowTreeRowIndex(wf)
	m = m.activateWorkflow(wf)
	m = m.revealWorkflowInTree(wf)
	return cursorOnStepIndex(m, 0), nil
}

// cursorOnStepIndex selects the active workflow's step at index, with none
// of its folder steps open.
func cursorOnStepIndex(m Model, index int) Model {
	m.workflowCursor = m.workflowTreeRowIndex(m.activeWorkflow) + 1 + index
	return m
}

func TestWorkflowTree_TellsNeverStartedStepsFromSkippedOnes(t *testing.T) {
	m := withTreeRun(workflowTreeTestModel(t))
	m.workflowState.StepIndex["setup"].Status = workflow.StatusSkipped
	m.workflowState.StepIndex["setup"].StartedAt = time.Time{}
	m.workflowState.StepIndex["cleanup"].Status = workflow.StatusSkipped
	m.workflowState.StepIndex["cleanup"].StartedAt = time.Now()
	m, _ = pressKey(m, treeExpandKeyMsg)

	setup := ansi.Strip(m.workflowTreeLine(m.workflowTreeRows()[1], false, splitTestWidth))
	cleanup := ansi.Strip(m.workflowTreeLine(m.workflowTreeRows()[3], false, splitTestWidth))

	if !strings.Contains(setup, workflow.StatusIcon(workflow.StatusPending)+" setup") || !strings.Contains(setup, notRunLabel) {
		t.Errorf("never started line = %q, want it marked not run", setup)
	}
	if !strings.Contains(cleanup, workflow.StatusIcon(workflow.StatusSkipped)+" cleanup") || strings.Contains(cleanup, notRunLabel) {
		t.Errorf("script skipped line = %q, want it marked skipped", cleanup)
	}
}
