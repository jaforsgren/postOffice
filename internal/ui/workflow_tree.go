package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jaforsgren/postOffice/internal/logger"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
)

// Workflows tree keys, after the wiki tree of cmdban: l steps in, h steps out.
const (
	workflowTreeExpandKey   = "l"
	workflowTreeCollapseKey = "h"
	jumpToStepRequestKey    = "J"
)

var (
	workflowTreeExpandKeys   = []string{workflowTreeExpandKey, "right"}
	workflowTreeCollapseKeys = []string{workflowTreeCollapseKey, "left"}
)

// workflowTreeKey identifies a row of the workflows tree across reloads: its
// workflow by collection and ID, and its step by run ID ("" for the
// workflow's own row).
type workflowTreeKey struct {
	collection string
	workflowID string
	runID      string
}

// folderStepsLoad is the sub-workflow a folder step runs, as its folder's
// workflow defines it, or why that could not be read.
type folderStepsLoad struct {
	steps []workflow.Step
	err   error
}

// workflowTreeRow is one line of the workflows tree: a workflow, or a step
// of an expanded workflow or folder step.
type workflowTreeRow struct {
	workflow *workflow.Workflow
	step     workflow.Step
	// runID is the step's run state ID, qualified inside a sub-workflow; "" on a workflow row.
	runID string
	// guides holds, for every level from the workflow's steps down to the
	// row, whether that level's step is the last of its siblings; it decides
	// the tree lines drawn in front of the step. Empty on a workflow row.
	guides []bool
	// folders are the folders of the folder steps the row is nested in.
	folders []string
}

func (r workflowTreeRow) isWorkflow() bool { return r.runID == "" }

// childRow is step's row beneath parent; appendWorkflowTreeChildren marks
// whether it is the last of its siblings.
func (parent workflowTreeRow) childRow(step workflow.Step) workflowTreeRow {
	folders := parent.folders
	if !parent.isWorkflow() {
		folders = append(slices.Clone(parent.folders), parent.step.Folder)
	}
	return workflowTreeRow{
		workflow: parent.workflow,
		step:     step,
		runID:    workflow.QualifiedStepID(parent.runID, step.ID),
		guides:   append(slices.Clone(parent.guides), false),
		folders:  folders,
	}
}

func (r workflowTreeRow) depth() int { return len(r.guides) }

func (r workflowTreeRow) canExpand() bool {
	if r.isWorkflow() {
		return len(r.workflow.Steps) > 0
	}
	return r.step.IsFolder()
}

func (m Model) workflowTreeKeyOf(row workflowTreeRow) workflowTreeKey {
	return workflowTreeKey{collection: m.workflowOwners[row.workflow], workflowID: row.workflow.ID, runID: row.runID}
}

func (m Model) isWorkflowTreeRowExpanded(row workflowTreeRow) bool {
	return m.workflowTreeExpanded[m.workflowTreeKeyOf(row)]
}

// workflowTreeRows flattens the listed workflows into the lines shown: each
// workflow and, beneath every expanded one, the steps the status filter
// admits; a search keeps only matches and the way to them.
func (m Model) workflowTreeRows() []workflowTreeRow {
	var rows []workflowTreeRow
	for _, wf := range m.workflows {
		row := workflowTreeRow{workflow: wf}
		run, _ := m.latestWorkflowRun(wf)
		if !m.showsWorkflowTreeRow(row, run) {
			continue
		}
		rows = append(rows, row)
		if m.showsWorkflowTreeChildren(row) {
			rows = m.appendWorkflowTreeChildren(rows, row, run)
		}
	}
	return rows
}

func (m Model) appendWorkflowTreeChildren(rows []workflowTreeRow, parent workflowTreeRow, run workflow.ExecutionState) []workflowTreeRow {
	var children []workflowTreeRow
	for _, child := range m.workflowTreeChildRows(parent, run) {
		if m.showsWorkflowTreeRow(child, run) {
			children = append(children, child)
		}
	}
	for i, child := range children {
		child.guides[len(child.guides)-1] = i == len(children)-1
		rows = append(rows, child)
		if m.showsWorkflowTreeChildren(child) {
			rows = m.appendWorkflowTreeChildren(rows, child, run)
		}
	}
	return rows
}

// workflowTreeChildSteps are the steps beneath row: a workflow's own steps,
// or a folder step's sub-workflow as its latest run listed it, else as its
// folder's workflow defines it.
func (m Model) workflowTreeChildSteps(row workflowTreeRow) []workflow.Step {
	if row.isWorkflow() {
		return row.workflow.Steps
	}
	// A folder workflow running its own folder again is refused by the runner (ErrFolderCycle).
	if !row.step.IsFolder() || slices.Contains(row.folders, row.step.Folder) {
		return nil
	}
	if run, ok := m.latestWorkflowRun(row.workflow); ok {
		if ran := ranSubSteps(run, row.runID); len(ran) > 0 {
			return ran
		}
	}
	return m.workflowTreeFolders[m.workflowTreeKeyOf(row)].steps
}

// workflowTreeTally counts how row's own steps fared in its workflow's latest run.
func (m Model) workflowTreeTally(row workflowTreeRow) stepTally {
	run, _ := m.latestWorkflowRun(row.workflow)
	return tallySteps(childRunIDs(row.runID, m.workflowTreeChildSteps(row)), run)
}

func (m Model) selectedWorkflowTreeRow() (workflowTreeRow, bool) {
	rows := m.workflowTreeRows()
	if m.workflowCursor < 0 || m.workflowCursor >= len(rows) {
		return workflowTreeRow{}, false
	}
	return rows[m.workflowCursor], true
}

// workflowTreeRowIndex is the row of wf's own line, or 0 when it is not listed.
func (m Model) workflowTreeRowIndex(wf *workflow.Workflow) int {
	return max(slices.IndexFunc(m.workflowTreeRows(), func(row workflowTreeRow) bool {
		return row.isWorkflow() && row.workflow == wf
	}), 0)
}

func (m Model) moveWorkflowCursor(delta int) Model {
	m.workflowCursor = max(min(m.workflowCursor+delta, len(m.workflowTreeRows())-1), 0)
	m.workflowPreviewScroll = 0
	return m
}

// expandWorkflowTreeRow opens row, first reading the sub-workflows of the
// folder steps it shows so their step counts are known.
func (m Model) expandWorkflowTreeRow(row workflowTreeRow) Model {
	if m.workflowTreeExpanded == nil {
		m.workflowTreeExpanded = make(map[workflowTreeKey]bool)
	}
	if row.step.IsFolder() {
		m = m.loadWorkflowTreeFolder(row)
	}
	m.workflowTreeExpanded[m.workflowTreeKeyOf(row)] = true
	for _, step := range m.workflowTreeChildSteps(row) {
		if step.IsFolder() {
			m = m.loadWorkflowTreeFolder(row.childRow(step))
		}
	}
	return m
}

// loadWorkflowTreeFolder reads the workflow of folder step row's folder
// unless it is cached; a failure is cached too and shown on the row.
func (m Model) loadWorkflowTreeFolder(row workflowTreeRow) Model {
	key := m.workflowTreeKeyOf(row)
	if _, cached := m.workflowTreeFolders[key]; cached {
		return m
	}
	if m.workflowTreeFolders == nil {
		m.workflowTreeFolders = make(map[workflowTreeKey]folderStepsLoad)
	}
	sub, err := m.folderWorkflowSource(key.collection)(postman.SplitItemPath(row.step.Folder))
	if err != nil {
		err = fmt.Errorf("in collection %q: %w", key.collection, err)
		logger.LogError("loadWorkflowTreeFolder", row.step.Folder, err)
		m.workflowTreeFolders[key] = folderStepsLoad{err: err}
		return m
	}
	m.workflowTreeFolders[key] = folderStepsLoad{steps: sub.Steps}
	return m
}

// handleWorkflowTreeExpandKey opens the selected row, or steps into its first
// step when it is already open.
func handleWorkflowTreeExpandKey(m Model) (Model, tea.Cmd) {
	row, ok := m.selectedWorkflowTreeRow()
	if !ok || !row.canExpand() {
		return m, nil
	}
	if !m.isWorkflowTreeRowExpanded(row) {
		return m.expandWorkflowTreeRow(row), nil
	}
	return m.moveWorkflowCursor(1), nil
}

// handleWorkflowTreeCollapseKey closes the selected row, or steps out to its
// parent when there is nothing to close.
func handleWorkflowTreeCollapseKey(m Model) (Model, tea.Cmd) {
	row, ok := m.selectedWorkflowTreeRow()
	if !ok {
		return m, nil
	}
	if row.canExpand() && m.isWorkflowTreeRowExpanded(row) {
		delete(m.workflowTreeExpanded, m.workflowTreeKeyOf(row))
		return m, nil
	}
	rows := m.workflowTreeRows()
	for i := m.workflowCursor - 1; i >= 0; i-- {
		if rows[i].workflow == row.workflow && rows[i].depth() < row.depth() {
			return m.moveWorkflowCursor(i - m.workflowCursor), nil
		}
	}
	return m, nil
}

// handleWorkflowTreeFoldKey opens or folds the selected row, keeping the
// selection where it is.
func handleWorkflowTreeFoldKey(m Model) (Model, tea.Cmd) {
	row, ok := m.selectedWorkflowTreeRow()
	if !ok || !row.canExpand() {
		return m, nil
	}
	if m.isWorkflowTreeRowExpanded(row) {
		delete(m.workflowTreeExpanded, m.workflowTreeKeyOf(row))
		return m, nil
	}
	return m.expandWorkflowTreeRow(row), nil
}

// handleWorkflowTreeFoldAllKey opens the selected row and every folder step
// beneath it, or folds them all when they are all open already.
func handleWorkflowTreeFoldAllKey(m Model) (Model, tea.Cmd) {
	row, ok := m.selectedWorkflowTreeRow()
	if !ok || !row.canExpand() {
		return m, nil
	}
	keys := m.workflowTreeSubtreeKeys(row)
	if !slices.ContainsFunc(keys, func(key workflowTreeKey) bool { return !m.workflowTreeExpanded[key] }) {
		for _, key := range keys {
			delete(m.workflowTreeExpanded, key)
		}
		return m, nil
	}
	// Expanding a row lists its steps after it, so the walk reaches nested folder steps too.
	for i := m.workflowCursor; i < len(m.workflowTreeRows()); i++ {
		current := m.workflowTreeRows()[i]
		if i > m.workflowCursor && (current.workflow != row.workflow || current.depth() <= row.depth()) {
			break
		}
		if current.canExpand() && !m.isWorkflowTreeRowExpanded(current) {
			m = m.expandWorkflowTreeRow(current)
		}
	}
	return m, nil
}

// workflowTreeSubtreeKeys are the keys of row and of every folder step
// beneath it whose steps are known.
func (m Model) workflowTreeSubtreeKeys(row workflowTreeRow) []workflowTreeKey {
	keys := []workflowTreeKey{m.workflowTreeKeyOf(row)}
	for _, step := range m.workflowTreeChildSteps(row) {
		if step.IsFolder() {
			child := row.childRow(step)
			keys = append(keys, m.workflowTreeSubtreeKeys(child)...)
		}
	}
	return keys
}

// enclosingRunIDs are the run IDs of the folder steps runID is nested in,
// outermost first: "a/b/c" is inside "a" and "a/b".
func enclosingRunIDs(runID string) []string {
	parts := strings.Split(runID, workflow.SubStepSeparator)
	ids := make([]string, len(parts)-1)
	for i := range ids {
		ids[i] = strings.Join(parts[:i+1], workflow.SubStepSeparator)
	}
	return ids
}

// handleJumpToStepRequestKey opens the requests view on the selected step's
// request, or on the folder a folder step runs.
func handleJumpToStepRequestKey(m Model) (Model, tea.Cmd) {
	step, owner, ok := m.selectedStepWithOwner()
	if !ok {
		m.statusMessage = "Select a step to jump to its request"
		return m, nil
	}
	item, folderPath, err := resolveItemPath(m.collectionOwning(owner), step.Target())
	if err != nil {
		m.statusMessage = fmt.Sprintf("Cannot find %q: %v", step.Target(), err)
		m.statusIsError = true
		return m, nil
	}
	m = m.revealRequestsItem(m.workflowViewPathIn(owner, folderPath), item.Name)
	m.statusMessage = "Jumped to " + step.Target()
	return m, nil
}

// selectedStepWithOwner is the step under the workflows tree cursor and the
// collection its workflow belongs to.
func (m Model) selectedStepWithOwner() (workflow.Step, string, bool) {
	row, ok := m.selectedWorkflowRow()
	if !ok {
		return workflow.Step{}, "", false
	}
	return row.step, m.workflowOwner(row.workflow), true
}

// workflowTreeBindings are the keys of the workflows tree.
func workflowTreeBindings() []*KeyBinding {
	return []*KeyBinding{
		{
			Keys:        workflowTreeExpandKeys,
			Description: "Expand / step in",
			ShortHelp:   workflowTreeExpandKey,
			Handler:     handleWorkflowTreeExpandKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        workflowTreeCollapseKeys,
			Description: "Collapse / step out",
			ShortHelp:   workflowTreeCollapseKey,
			Handler:     handleWorkflowTreeCollapseKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{expandFolderKey},
			Description: "Expand / fold",
			ShortHelp:   expandFolderKey,
			Handler:     handleWorkflowTreeFoldKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{expandAllFoldersKey},
			Description: "Expand / fold all beneath",
			ShortHelp:   expandAllFoldersKey,
			Handler:     handleWorkflowTreeFoldAllKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{stepFilterKey},
			Description: "Show steps: all / failed / passed / pending / running",
			ShortHelp:   stepFilterKey,
			Handler:     handleStepFilterKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{jumpToStepRequestKey},
			Description: "Jump to the step's request (folder step: its folder)",
			ShortHelp:   jumpToStepRequestKey,
			Handler:     handleJumpToStepRequestKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
	}
}

// withSelectedWorkflow runs a step action on the workflow of the tree row
// under the cursor: in the workflows tree it makes that workflow the active
// one first, as the step actions change and run the active workflow.
func withSelectedWorkflow(handler KeyHandler) KeyHandler {
	return func(m Model) (Model, tea.Cmd) {
		if m.mode != ViewWorkflows {
			return handler(m)
		}
		wf, ok := m.selectedListWorkflow()
		if !ok {
			m.statusMessage = "No workflow selected"
			return m, nil
		}
		if m.activeWorkflow != wf {
			m = m.activateWorkflow(wf)
		}
		return handler(m)
	}
}

// handleWorkflowTreeEnterKey opens a step's response (a folder step's info
// and logs), and opens or folds a workflow.
func handleWorkflowTreeEnterKey(m Model) (Model, tea.Cmd) {
	if row, ok := m.selectedWorkflowTreeRow(); ok && row.isWorkflow() {
		return handleWorkflowTreeFoldKey(m)
	}
	return withSelectedWorkflow(Model.openWorkflowStep)(m)
}

// handleWorkflowTreeInfoKey opens a step's request info and run logs, and
// on a workflow's row the preview of its steps and last run.
func handleWorkflowTreeInfoKey(m Model) (Model, tea.Cmd) {
	if row, ok := m.selectedWorkflowTreeRow(); ok && row.isWorkflow() {
		m.workflowPreviewOpen = true
		m.workflowPreviewScroll = 0
		return m, nil
	}
	return withSelectedWorkflow(Model.showWorkflowStepInfo)(m)
}

// revealWorkflowInTree opens wf's row so its run's progress shows, moving the
// cursor onto it unless the cursor is on one of its steps already.
func (m Model) revealWorkflowInTree(wf *workflow.Workflow) Model {
	if !slices.Contains(m.workflows, wf) {
		return m
	}
	if selected, ok := m.selectedListWorkflow(); !ok || selected != wf {
		m.workflowCursor = m.workflowTreeRowIndex(wf)
	}
	row := workflowTreeRow{workflow: wf}
	if row.canExpand() && !m.isWorkflowTreeRowExpanded(row) {
		m = m.expandWorkflowTreeRow(row)
	}
	return m
}
