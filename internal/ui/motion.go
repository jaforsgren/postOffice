package ui

import (
	"math"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// cursorJump moves past either end of any list; moveCursor clamps it to the first or last row.
const cursorJump = math.MaxInt32

// motionStates are the lists and viewports j/k, gg/G and ctrl+u/ctrl+d move through.
var motionStates = []ViewState{
	ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewChanges,
	ViewWorkflows, ViewWorkflowRun, ViewSavedResponses, ViewHistory, ViewDependencyGraph, ViewListeners,
	ViewResponse, ViewInfo, ViewJSON, ViewLog, ViewHelp, ViewHistoryDiff, ViewListenerMessage,
}

// scrollingViewport is the viewport the current view scrolls, or nil for a list.
func (m *Model) scrollingViewport() *viewport.Model {
	switch m.mode {
	case ViewResponse:
		return &m.responseViewport
	case ViewInfo:
		return &m.infoViewport
	case ViewJSON:
		return &m.jsonViewport
	case ViewLog:
		return &m.logsViewport
	case ViewHelp:
		return &m.helpViewport
	case ViewHistoryDiff:
		return &m.historyDiffViewport
	case ViewListenerMessage:
		return &m.listenerMessageViewport
	case ViewWorkflowRun:
		return &m.workflowViewport
	}
	return nil
}

// moveCursor moves the current list's cursor by delta rows, or scrolls the current viewport.
func (m Model) moveCursor(delta int) Model {
	if vp := m.scrollingViewport(); vp != nil {
		if delta < 0 {
			vp.ScrollUp(-delta)
		} else {
			vp.ScrollDown(delta)
		}
		return m
	}
	switch m.mode {
	case ViewWorkflows:
		return m.moveWorkflowCursor(delta)
	case ViewListeners:
		return m.moveListenerCursor(delta)
	case ViewDependencyGraph:
		return m.moveDependencyGraphCursor(delta)
	case ViewSavedResponses:
		m.savedResponseCursor = clampCursor(m.savedResponseCursor+delta, len(m.savedResponses))
	case ViewHistory:
		m.requestHistoryCursor = clampCursor(m.requestHistoryCursor+delta, len(m.visibleHistoryEntries()))
	default:
		m.cursor = clampCursor(m.cursor+delta, len(m.items))
	}
	return m
}

func clampCursor(cursor, rows int) int {
	return max(0, min(cursor, rows-1))
}

// halfPage is how far ctrl+u/ctrl+d move: half the rows on screen.
func (m Model) halfPage() int {
	if vp := m.scrollingViewport(); vp != nil {
		return max(vp.Height/2, 1)
	}
	return max(m.mainWindowRows()/2, 1)
}

func handleUpKey(m Model) (Model, tea.Cmd) {
	return m.moveCursor(-1), nil
}

func handleDownKey(m Model) (Model, tea.Cmd) {
	return m.moveCursor(1), nil
}

func handleHalfPageUpKey(m Model) (Model, tea.Cmd) {
	return m.moveCursor(-m.halfPage()), nil
}

func handleHalfPageDownKey(m Model) (Model, tea.Cmd) {
	return m.moveCursor(m.halfPage()), nil
}

// handleTopPrefixKey starts gg: the next g jumps to the top.
func handleTopPrefixKey(m Model) (Model, tea.Cmd) {
	m.pendingPrefix = keyTop
	return m, nil
}

// handleGoTopKey selects the first row (in the listeners view, the newest message) or scrolls
// the viewport to its top.
func handleGoTopKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && m.splitFocus != splitPaneNone {
		m.splitPaneScroll[m.splitFocus] = 0
		return m, nil
	}
	if vp := m.scrollingViewport(); vp != nil {
		vp.GotoTop()
		return m, nil
	}
	return m.moveCursor(-cursorJump), nil
}

func handleGoBottomKey(m Model) (Model, tea.Cmd) {
	if vp := m.scrollingViewport(); vp != nil {
		vp.GotoBottom()
		return m, nil
	}
	return m.moveCursor(cursorJump), nil
}
