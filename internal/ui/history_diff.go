package ui

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/textdiff"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	historyDiffKey = "="
	// historyMarkKey marks the entry = diffs other entries against.
	historyMarkKey = keySpace
	// historyDiffSideKey switches the diff between the requests and the responses.
	historyDiffSideKey = "s"

	historyMarkMarker       = "◆"
	currentResponseLabel    = "current response"
	historyDiffHeaderLength = 3
)

type historyDiffSide int

const (
	historyDiffResponseSide historyDiffSide = iota
	historyDiffRequestSide
)

func (side historyDiffSide) String() string {
	if side == historyDiffRequestSide {
		return "request"
	}
	return "response"
}

func (side historyDiffSide) other() historyDiffSide {
	if side == historyDiffRequestSide {
		return historyDiffResponseSide
	}
	return historyDiffRequestSide
}

// historyDiffSubject is one side of a diff: an exchange and what to call it.
type historyDiffSubject struct {
	label    string
	response *internalhttp.Response
}

func historyEntrySubject(entry history.Entry) historyDiffSubject {
	return historyDiffSubject{
		label:    fmt.Sprintf("%s @ %s", entry.ItemName, entry.Snapshot.SavedAt.Format(timestampLayout)),
		response: historyEntryResponse(entry),
	}
}

// historyDiffState is the diff the history diff view shows: before turned
// into after on side, and the viewport line each change hunk starts on.
type historyDiffState struct {
	before, after historyDiffSubject
	side          historyDiffSide
	hunks         []int
}

func (m Model) isHistoryMarked(entry history.Entry) bool {
	return m.historyMark != nil && m.historyMark.Same(entry)
}

// handleToggleHistoryMarkKey marks the selected entry, or unmarks it when it
// is the marked one.
func handleToggleHistoryMarkKey(m Model) (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	if m.isHistoryMarked(entry) {
		m.historyMark = nil
		m.setStatus("Unmarked " + entry.ItemName)
		return m, nil
	}
	m.historyMark = &entry
	m.setStatus(fmt.Sprintf("Marked %s: %s on another entry diffs it against this one", entry.ItemName, historyDiffKey))
	return m, nil
}

// showHistoryDiff diffs the marked entry against the selected one, or with
// no mark the selected entry against the current response.
func (m Model) showHistoryDiff() (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	diff := historyDiffState{before: historyEntrySubject(entry)}
	switch {
	case m.isHistoryMarked(entry):
		m.setStatus(fmt.Sprintf("This is the marked entry: select another to diff against it (%s unmarks)", spaceShortHelp))
		return m, nil
	case m.historyMark != nil:
		diff.before, diff.after = historyEntrySubject(*m.historyMark), historyEntrySubject(entry)
	case m.lastResponse == nil:
		m.setStatus("No current response to diff against. Execute or replay a request, or mark an entry with " + spaceShortHelp)
		return m, nil
	default:
		diff.after = historyDiffSubject{label: currentResponseLabel, response: m.lastResponse}
	}

	m.mode = ViewHistoryDiff
	m.historyDiff = diff
	m = m.refreshHistoryDiff()
	m.historyDiffViewport.GotoTop()
	return m, nil
}

func handleToggleHistoryDiffSideKey(m Model) (Model, tea.Cmd) {
	m.historyDiff.side = m.historyDiff.side.other()
	m = m.refreshHistoryDiff()
	m.historyDiffViewport.GotoTop()
	return m, nil
}

// refreshHistoryDiff renders m.historyDiff into the diff viewport.
func (m Model) refreshHistoryDiff() Model {
	diffLines := responseDiffLines
	if m.historyDiff.side == historyDiffRequestSide {
		diffLines = requestDiffLines
	}
	diff := textdiff.Lines(diffLines(m.historyDiff.before.response), diffLines(m.historyDiff.after.response))

	m.historyDiff.hunks = nil
	for _, start := range textdiff.HunkStarts(diff) {
		m.historyDiff.hunks = append(m.historyDiff.hunks, historyDiffHeaderLength+start)
	}
	m.configureViewport(&m.historyDiffViewport, buildHistoryDiffContent(m.historyDiff, diff))
	m.setStatus(fmt.Sprintf("Diff (%s): %s → %s, %d change(s)", m.historyDiff.side, m.historyDiff.before.label, m.historyDiff.after.label, len(m.historyDiff.hunks)))
	return m
}

func handleNextHistoryDiffHunkKey(m Model) (Model, tea.Cmd) {
	return m.jumpToHistoryDiffHunk(true), nil
}

func handlePreviousHistoryDiffHunkKey(m Model) (Model, tea.Cmd) {
	return m.jumpToHistoryDiffHunk(false), nil
}

// jumpToHistoryDiffHunk scrolls the next (or previous) change hunk to the top of the diff view.
func (m Model) jumpToHistoryDiffHunk(forward bool) Model {
	offset := m.historyDiffViewport.YOffset
	hunks := m.historyDiff.hunks
	index := slices.IndexFunc(hunks, func(line int) bool { return line > offset })
	if !forward {
		index = len(hunks) - 1
		for index >= 0 && hunks[index] >= offset {
			index--
		}
	}
	if index < 0 {
		m.setStatus("No more changes")
		return m
	}
	m.historyDiffViewport.SetYOffset(hunks[index])
	m.setStatus(fmt.Sprintf("Change %d/%d", index+1, len(hunks)))
	return m
}

// responseDiffLines renders a response deterministically (sorted headers,
// pretty-printed body) so diffs only show real changes.
func responseDiffLines(resp *internalhttp.Response) []string {
	if resp.Error != nil {
		return []string{"Error: " + resp.Error.Error()}
	}

	lines := []string{"Status: " + resp.Status}
	for _, key := range slices.Sorted(maps.Keys(resp.Headers)) {
		for _, value := range resp.Headers[key] {
			lines = append(lines, fmt.Sprintf("%s: %s", key, value))
		}
	}
	return appendDiffBody(lines, resp.Body)
}

// requestDiffLines renders the request a response records as sent like
// responseDiffLines renders the response.
func requestDiffLines(resp *internalhttp.Response) []string {
	lines := []string{resp.RequestMethod + " " + resp.RequestURL}
	for _, key := range slices.Sorted(maps.Keys(resp.RequestHeaders)) {
		lines = append(lines, fmt.Sprintf("%s: %s", key, resp.RequestHeaders[key]))
	}
	return appendDiffBody(lines, resp.RequestBody)
}

func appendDiffBody(lines []string, body string) []string {
	if body == "" {
		return lines
	}
	return append(append(lines, ""), prettyBodyLines(body)...)
}

func buildHistoryDiffContent(state historyDiffState, diff []textdiff.Line) string {
	titleStyle := lipgloss.NewStyle().Bold(true)

	lines := []string{
		titleStyle.Render(fmt.Sprintf("Diff (%s side): %s → %s", state.side, state.before.label, state.after.label)) + " " +
			MutedStyle.Render(fmt.Sprintf("(%s: %s side | %s: next/previous change | q: close)", historyDiffSideKey, state.side.other(), matchShortHelp)),
		DiffDeleteStyle.Render("- "+state.before.label) + "  " + DiffAddStyle.Render("+ "+state.after.label),
		"",
	}

	if !textdiff.HasChanges(diff) {
		return strings.Join(append(lines, MutedStyle.Render(fmt.Sprintf("The %ss are identical", state.side))), "\n")
	}

	for _, line := range diff {
		switch line.Op {
		case textdiff.OpDelete:
			lines = append(lines, DiffDeleteStyle.Render("- "+line.Text))
		case textdiff.OpInsert:
			lines = append(lines, DiffAddStyle.Render("+ "+line.Text))
		default:
			lines = append(lines, "  "+line.Text)
		}
	}
	return strings.Join(lines, "\n")
}
