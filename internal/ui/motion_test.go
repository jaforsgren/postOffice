package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/workflow"
)

const motionListRows = 100

func listModel(t *testing.T) Model {
	t.Helper()
	m := newTestModel(t, withState(ViewCollections))
	for i := range motionListRows {
		m.items = append(m.items, fmt.Sprintf("collection %02d", i))
	}
	return m
}

func ctrlKey(keyType tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: keyType} }

func TestListMotion_TopBottomAndHalfPages(t *testing.T) {
	m := listModel(t)

	m = pressKeys(t, m, runes(keyBottom))
	if m.cursor != motionListRows-1 {
		t.Fatalf("G: cursor %d, want %d", m.cursor, motionListRows-1)
	}

	m = pressKeys(t, m, ctrlKey(tea.KeyCtrlU))
	if want := motionListRows - 1 - m.halfPage(); m.cursor != want {
		t.Errorf("ctrl+u: cursor %d, want %d", m.cursor, want)
	}

	m = pressKeys(t, m, runes(keyTop), runes(keyTop))
	if m.cursor != 0 {
		t.Errorf("gg: cursor %d, want 0", m.cursor)
	}

	m = pressKeys(t, m, ctrlKey(tea.KeyCtrlD))
	if m.cursor != m.halfPage() {
		t.Errorf("ctrl+d: cursor %d, want %d", m.cursor, m.halfPage())
	}
}

func TestListMotion_SingleGDoesNothingAndNextKeyStillWorks(t *testing.T) {
	m := listModel(t)
	m.cursor = 5

	m = pressKeys(t, m, runes(keyTop), runes(keyDownVim))

	if m.cursor != 6 || m.pendingPrefix != "" {
		t.Errorf("g then j: cursor %d prefix %q, want 6 and no prefix", m.cursor, m.pendingPrefix)
	}
}

func TestViewportMotion_TopAndBottom(t *testing.T) {
	m := newTestModel(t, withState(ViewHelp))
	m.configureViewport(&m.helpViewport, strings.Repeat("line\n", motionListRows))

	m = pressKeys(t, m, runes(keyBottom))
	if !m.helpViewport.AtBottom() {
		t.Error("G should scroll the viewport to its bottom")
	}

	m = pressKeys(t, m, ctrlKey(tea.KeyCtrlU))
	if m.helpViewport.AtBottom() {
		t.Error("ctrl+u should scroll the viewport up")
	}

	m = pressKeys(t, m, runes(keyTop), runes(keyTop))
	if !m.helpViewport.AtTop() {
		t.Error("gg should scroll the viewport to its top")
	}
}

func TestWorkflowTreeSearch_NextAndPreviousMatch(t *testing.T) {
	m := createTestModel()
	m, _ = openInWorkflowTree(m, &workflow.Workflow{ID: "wf", Steps: []workflow.Step{{ID: "login"}, {ID: "fetch"}, {ID: "login-again"}}})
	m = m.searchWorkflowTree("login")
	matches := m.workflowTreeMatches()
	if len(matches) != 2 || m.workflowCursor != matches[0] {
		t.Fatalf("matches %v cursor %d, want two matches with the cursor on the first", matches, m.workflowCursor)
	}

	m = pressKeys(t, m, runes(keyNextMatch))
	if m.workflowCursor != matches[1] {
		t.Errorf("n: cursor %d, want %d", m.workflowCursor, matches[1])
	}
	m = pressKeys(t, m, runes(keyNextMatch))
	if m.workflowCursor != matches[0] {
		t.Errorf("n wraps: cursor %d, want %d", m.workflowCursor, matches[0])
	}
	m = pressKeys(t, m, runes(keyPrevMatch))
	if m.workflowCursor != matches[1] {
		t.Errorf("N wraps back: cursor %d, want %d", m.workflowCursor, matches[1])
	}
}

func TestSplitPaneMotion_GGScrollsTheFocusedPaneToTheTop(t *testing.T) {
	m := pressKeys(t, splitFocusModel(t), rightKeyMsg, rightKeyMsg, runes(keyBottom))
	if m.splitPaneScroll[splitPaneResponse] == 0 {
		t.Fatal("G should scroll the response pane down")
	}
	cursor := m.cursor

	m = pressKeys(t, m, runes(keyTop), runes(keyTop))

	if m.splitPaneScroll[splitPaneResponse] != 0 || m.cursor != cursor {
		t.Errorf("gg: scroll %d cursor %d, want the pane at the top and the list cursor kept at %d", m.splitPaneScroll[splitPaneResponse], m.cursor, cursor)
	}
}
