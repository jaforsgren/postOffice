package ui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/textdiff"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	statusSending   = "Sending..."
	timestampLayout = "2006-01-02 15:04:05"

	requestHistoryKey     = "ctrl+y"
	historyDiffKey        = "="
	deleteHistoryEntryKey = "d"
	allHistoryCommand     = ":hist"
	// jumpToHistoryRequestKey jumps to an entry's request, like the workflows tree's step jump.
	jumpToHistoryRequestKey = jumpToStepRequestKey
	saveHistoryEntryKey     = "S"
)

var (
	errNoHistoryEntry       = errors.New("no history entry selected")
	errHistoryRequestIsGone = errors.New("no longer exists in a loaded collection")
)

// requestHistoryScope limits the history view to one request. The zero value shows
// every request.
type requestHistoryScope struct {
	itemID   string
	itemName string
}

func (s requestHistoryScope) isAll() bool {
	return s.itemID == ""
}

func (s requestHistoryScope) includes(itemID string) bool {
	return s.isAll() || s.itemID == itemID
}

func (m Model) environmentName() string {
	if m.environment == nil {
		return ""
	}
	return m.environment.Name
}

func newSavedResponse(resp *internalhttp.Response, savedAt time.Time) postman.SavedResponse {
	return postman.SavedResponse{
		SavedAt:         savedAt,
		RequestMethod:   resp.RequestMethod,
		RequestURL:      resp.RequestURL,
		RequestHeaders:  resp.RequestHeaders,
		RequestBody:     resp.RequestBody,
		StatusCode:      resp.StatusCode,
		Status:          resp.Status,
		ResponseHeaders: resp.Headers,
		Body:            resp.Body,
		DurationMS:      resp.Duration.Milliseconds(),
	}
}

func newHistoryEntry(msg requestFinishedMsg, executedAt time.Time) history.Entry {
	entry := history.Entry{
		ItemID:          msg.ItemID,
		ItemName:        msg.ItemName,
		Protocol:        msg.Protocol,
		EnvironmentName: msg.EnvironmentName,
		Snapshot:        newSavedResponse(msg.Response, executedAt),
		Replayed:        msg.Replayed,
	}
	if msg.Response.Error != nil {
		entry.Error = msg.Response.Error.Error()
	}
	return entry
}

// historyEntryResponse restores the response of entry, including a recorded error message.
func historyEntryResponse(entry history.Entry) *internalhttp.Response {
	resp := savedResponseToHTTPResponse(entry.Snapshot)
	if entry.Error != "" {
		resp.Error = errors.New(entry.Error)
	}
	return resp
}

// recordHistory adds the completed execution and keeps the history cursor on the
// row it pointed at, since new entries are inserted at the top.
func (m Model) recordHistory(msg requestFinishedMsg) Model {
	selected, hadSelection := m.selectedHistoryRow()
	if err := m.requestHistory.Add(newHistoryEntry(msg, time.Now())); err != nil {
		m.setStatus(fmt.Sprintf("Warning: failed to save request history: %v", err))
	}
	if hadSelection {
		m = m.selectHistoryRow(selected.key())
	}
	return m.clampHistoryCursor()
}

func (m Model) clampHistoryCursor() Model {
	m.requestHistoryCursor = clampCursor(m.requestHistoryCursor, m.historySelectableCount())
	return m
}

// scopedHistoryEntries are the entries of the request the history is scoped
// to (every request when unscoped), newest first.
func (m Model) scopedHistoryEntries() []history.Entry {
	if m.requestHistoryScope.isAll() {
		return m.requestHistory.Entries()
	}
	return m.requestHistory.EntriesForItem(m.requestHistoryScope.itemID)
}

// visibleHistoryEntries are the entries the history view lists, newest
// first: the scoped ones the filter admits that match the search.
func (m Model) visibleHistoryEntries() []history.Entry {
	var visible []history.Entry
	for _, entry := range m.scopedHistoryEntries() {
		if m.historyFilter.admits(entry) && (m.historyQuery == "" || strings.Contains(historySearchText(entry), m.historyQuery)) {
			visible = append(visible, entry)
		}
	}
	return visible
}

// historySearchText is what a search of the history matches, in lower case.
func historySearchText(entry history.Entry) string {
	return strings.ToLower(strings.Join([]string{entry.ItemName, entry.Snapshot.RequestURL, entry.EnvironmentName}, "\n"))
}

func (m Model) historyCountStatus() string {
	count := len(m.visibleHistoryEntries())
	if m.requestHistoryScope.isAll() {
		return fmt.Sprintf("%d request(s) in history", count)
	}
	return fmt.Sprintf("%d request(s) in history for %s", count, m.requestHistoryScope.itemName)
}

// openRequestHistory shows the history of every request.
func (m Model) openRequestHistory() (Model, tea.Cmd) {
	return m.openScopedRequestHistory(requestHistoryScope{})
}

// openSelectedRequestHistory shows the selected request's history. Views and rows
// without a request, such as folders, fall back to the full history.
func (m Model) openSelectedRequestHistory() (Model, tea.Cmd) {
	if m.mode != ViewRequests || m.cursor >= len(m.currentItems) || !m.currentItems[m.cursor].IsRequest() {
		return m.openRequestHistory()
	}
	item := m.currentItems[m.cursor]
	return m.openScopedRequestHistory(requestHistoryScope{
		itemID:   m.requestItemID(m.folderPathForCursor(), item.Name),
		itemName: item.Name,
	})
}

func (m Model) openScopedRequestHistory(scope requestHistoryScope) (Model, tea.Cmd) {
	if m.mode != ViewHistory && m.mode != ViewHistoryDiff {
		m.historyReturnMode = m.mode
	}
	m.mode = ViewHistory
	m.requestHistoryScope = scope
	m.historyFilter = historyFilter{}
	m.historyQuery = ""
	m.requestHistoryCursor = 0
	m.setStatus(m.historyCountStatus())
	return m, nil
}

// closeRequestHistory clears a search first, then returns to where the
// history was opened from.
func (m Model) closeRequestHistory() (Model, tea.Cmd) {
	if m.historyQuery != "" {
		m = m.clearSearch()
		m.setStatus("Search cleared")
		return m, nil
	}
	m.mode = m.historyReturnMode
	if m.mode == viewUnset {
		m.mode = ViewRequests
	}
	m.setStatus("Closed request history")
	return m, nil
}

func handleDeleteHistoryEntryKey(m Model) (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	subject := fmt.Sprintf("history entry %q from %s", entry.ItemName, entry.Snapshot.SavedAt.Format(timestampLayout))
	return m.confirmDeletion(subject, func(m Model) (Model, tea.Cmd) {
		return m.deleteHistoryEntry(entry)
	}), nil
}

// deleteHistoryEntry takes the entry rather than the cursor because a request finishing
// while the confirmation is open shifts every position in the list.
func (m Model) deleteHistoryEntry(entry history.Entry) (Model, tea.Cmd) {
	removed, err := m.requestHistory.Remove(entry)
	if err != nil {
		m.setStatus(fmt.Sprintf("Delete failed: %v", err))
		return m, nil
	}
	if !removed {
		m.setStatus("History entry no longer exists")
		return m, nil
	}
	m = m.clampHistoryCursor()
	m.setStatus(m.historyCountStatus())
	return m, nil
}

// replayHistoryEntry re-sends the recorded resolved request as-is: no variable
// resolution against the current environment and no pre-request or test scripts.
func (m Model) replayHistoryEntry() (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}

	execution, err := m.engine.PrepareReplay(entry)
	if err != nil {
		m.setStatus(fmt.Sprintf("Cannot replay %s: %v", entry.ItemName, err))
		return m, nil
	}

	m.requestExecutions[entry.ItemID] = &RequestExecution{
		Status:    statusSending,
		Timestamp: time.Now(),
	}
	m.setStatus(fmt.Sprintf("Replaying: %s %s", entry.Snapshot.RequestMethod, entry.ItemName))

	return m, func() tea.Msg {
		return requestFinishedMsg{
			ItemID:          entry.ItemID,
			Response:        execution.Run(context.Background()).Response,
			EnvironmentName: entry.EnvironmentName,
			Protocol:        execution.Protocol(),
			ItemName:        entry.ItemName,
			Replayed:        true,
		}
	}
}

// openHistoryEntry shows the selected entry's recorded exchange in the
// response view, without sending anything.
func (m Model) openHistoryEntry() (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	m.lastResponse = historyEntryResponse(entry)
	m.lastTestResult = nil
	m.lastExecutedItemID = entry.ItemID
	m.responsePanelItem = nil
	m.viewingSavedResponse = false
	m.previousMode = ViewHistory
	m.mode = ViewResponse
	m.configureViewport(&m.responseViewport, strings.Join(m.responseViewLines(), "\n"))
	m.setStatus(fmt.Sprintf("History: %s @ %s (%s replays)", entry.ItemName, entry.Snapshot.SavedAt.Format(timestampLayout), runKey))
	return m, nil
}

// historyEntryLocation is where in the loaded collections the request entry
// was recorded for is.
func (m Model) historyEntryLocation(entry history.Entry) (collectionName string, folderPath []string, err error) {
	collectionName, folderPath, requestName, ok := splitRequestItemID(entry.ItemID)
	if ok {
		collection, _ := m.parser.GetCollection(collectionName)
		ok = findRequest(collection, folderPath, requestName) != nil
	}
	if !ok {
		return "", nil, fmt.Errorf("%s %w", entry.ItemName, errHistoryRequestIsGone)
	}
	return collectionName, folderPath, nil
}

// handleJumpToHistoryRequestKey opens the requests view on the selected
// entry's request.
func handleJumpToHistoryRequestKey(m Model) (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	collectionName, folderPath, err := m.historyEntryLocation(entry)
	if err != nil {
		m.setError("Cannot jump", err)
		return m, nil
	}
	m, _ = m.showCollectionFolder(collectionName, folderPath)
	m = m.selectRequestsItem(entry.ItemName)
	m.setStatus("Jumped to " + entry.ItemID)
	return m, nil
}

// handleSaveHistoryEntryKey saves the selected entry's exchange as a saved
// response of its request.
func handleSaveHistoryEntryKey(m Model) (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	if _, _, err := m.historyEntryLocation(entry); err != nil {
		m.setError("Cannot save the response", err)
		return m, nil
	}
	return m.saveResponse(entry.ItemID, entry.Snapshot), nil
}

func handleToggleHistorySplitKey(m Model) (Model, tea.Cmd) {
	m.historySplitActive = !m.historySplitActive
	m.historyDetailScroll = 0
	return m, nil
}

func (m Model) isHistorySplitActive() bool { return m.historySplitActive }

func handleHistoryDetailScrollDownKey(m Model) (Model, tea.Cmd) {
	m.historyDetailScroll = min(m.historyDetailScroll+1, m.maxSidePanelScroll(m.buildHistoryDetailLines))
	return m, nil
}

func handleHistoryDetailScrollUpKey(m Model) (Model, tea.Cmd) {
	m.historyDetailScroll = max(m.historyDetailScroll-1, 0)
	return m, nil
}

func (m Model) showHistoryDiff() (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	if m.lastResponse == nil {
		m.setStatus("No current response to diff against. Execute or replay a request first")
		return m, nil
	}

	diff := textdiff.Lines(responseDiffLines(historyEntryResponse(entry)), responseDiffLines(m.lastResponse))

	m.mode = ViewHistoryDiff
	m.configureViewport(&m.historyDiffViewport, buildHistoryDiffContent(entry, diff))
	m.setStatus(fmt.Sprintf("Diff: %s (history → current response)", entry.ItemName))
	return m, nil
}

// responseDiffLines renders a response deterministically (sorted headers,
// pretty-printed body) so diffs only show real changes.
func responseDiffLines(resp *internalhttp.Response) []string {
	if resp.Error != nil {
		return []string{"Error: " + resp.Error.Error()}
	}

	lines := []string{"Status: " + resp.Status}

	keys := make([]string, 0, len(resp.Headers))
	for key := range resp.Headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range resp.Headers[key] {
			lines = append(lines, fmt.Sprintf("%s: %s", key, value))
		}
	}

	if resp.Body != "" {
		lines = append(lines, "")
		lines = append(lines, prettyBodyLines(resp.Body)...)
	}
	return lines
}

func buildHistoryDiffContent(entry history.Entry, diff []textdiff.Line) string {
	titleStyle := lipgloss.NewStyle().Bold(true)

	lines := []string{
		titleStyle.Render(fmt.Sprintf("Diff: %s @ %s → current response (q: close)",
			entry.ItemName, entry.Snapshot.SavedAt.Format(timestampLayout))),
		DiffDeleteStyle.Render("- history entry") + "  " + DiffAddStyle.Render("+ current response"),
		"",
	}

	if !textdiff.HasChanges(diff) {
		return strings.Join(append(lines, MutedStyle.Render("Responses are identical")), "\n")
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
