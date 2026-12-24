package ui

import (
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/protocol"
	"github.com/jaforsgren/postOffice/internal/textdiff"

	tea "github.com/charmbracelet/bubbletea"
)

func sizedTestModel() Model {
	m := createTestModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return updated.(Model)
}

func historyEntryFor(url string) history.Entry {
	return history.Entry{
		ItemID:          "Test Collection/POST Request",
		ItemName:        "POST Request",
		Protocol:        history.ProtocolHTTP,
		EnvironmentName: "Test Environment",
		Snapshot: postman.SavedResponse{
			SavedAt:        time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			RequestMethod:  "POST",
			RequestURL:     url,
			RequestHeaders: map[string]string{"X-Token": "resolved-secret"},
			RequestBody:    `{"resolved":true}`,
			StatusCode:     200,
			Status:         "200 OK",
			Body:           `{"value":1}`,
		},
	}
}

func TestNewHistoryEntry(t *testing.T) {
	executedAt := time.Now()
	msg := requestFinishedMsg{
		ItemID:          "C/req",
		ItemName:        "req",
		Protocol:        history.ProtocolAMQP,
		EnvironmentName: "dev",
		Response: &internalhttp.Response{
			RequestMethod: "AMQP",
			RequestURL:    "amqp://broker/queue",
			Status:        "Message Published",
			StatusCode:    200,
			Body:          "ok",
			Duration:      1500 * time.Millisecond,
		},
	}

	entry := newHistoryEntry(msg, executedAt)

	if entry.Protocol != history.ProtocolAMQP || entry.EnvironmentName != "dev" || entry.ItemID != "C/req" {
		t.Errorf("entry metadata = %+v", entry)
	}
	if entry.Snapshot.RequestURL != "amqp://broker/queue" || entry.Snapshot.DurationMS != 1500 {
		t.Errorf("snapshot = %+v", entry.Snapshot)
	}
	if !entry.Snapshot.SavedAt.Equal(executedAt) {
		t.Errorf("SavedAt = %v, want %v", entry.Snapshot.SavedAt, executedAt)
	}
	if entry.Error != "" {
		t.Errorf("Error = %q, want empty", entry.Error)
	}

	msg.Response.Error = errors.New("connection refused")
	if got := newHistoryEntry(msg, executedAt).Error; got != "connection refused" {
		t.Errorf("Error = %q, want connection refused", got)
	}
}

func TestRequestComplete_RecordsHistory(t *testing.T) {
	m := sizedTestModel()
	msg := requestFinishedMsg{
		ItemID:          "Test Collection/POST Request",
		ItemName:        "POST Request",
		Protocol:        history.ProtocolHTTP,
		EnvironmentName: "Test Environment",
		Response:        &internalhttp.Response{Status: "201 Created", StatusCode: 201, RequestURL: "https://example.com"},
	}

	updated, _ := m.Update(msg)
	m = updated.(Model)

	entries := m.requestHistory.Entries()
	if len(entries) != 1 {
		t.Fatalf("history length = %d, want 1", len(entries))
	}
	if entries[0].Snapshot.Status != "201 Created" || entries[0].EnvironmentName != "Test Environment" {
		t.Errorf("entry = %+v", entries[0])
	}
}

func TestRecordHistory_KeepsCursorOnSelectedEntry(t *testing.T) {
	m := sizedTestModel()
	for _, name := range []string{"a", "b", "c"} {
		m = m.recordHistory(requestFinishedMsg{ItemName: name, Response: &internalhttp.Response{}})
	}
	m.requestHistoryCursor = 1 // "b"

	m = m.recordHistory(requestFinishedMsg{ItemName: "d", Response: &internalhttp.Response{}})

	entry, _ := m.selectedHistoryEntry()
	if entry.ItemName != "b" {
		t.Errorf("selected = %s, want b", entry.ItemName)
	}
}

func TestOpenAndCloseRequestHistory(t *testing.T) {
	m := sizedTestModel()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlY})
	if m.mode != ViewHistory {
		t.Fatalf("mode = %v, want ViewHistory", m.mode)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ViewRequests {
		t.Errorf("mode after esc = %v, want ViewRequests", m.mode)
	}
}

func TestHistoryCommandAndAliases(t *testing.T) {
	for _, name := range []string{"history", "hist", "hi"} {
		t.Run(name, func(t *testing.T) {
			m := sizedTestModel()
			m, _ = m.commandRegistry.ExecuteCommand(m, name, nil)
			if m.mode != ViewHistory {
				t.Errorf("mode = %v, want ViewHistory", m.mode)
			}
			if m.historyReturnMode != ViewRequests {
				t.Errorf("historyReturnMode = %v, want ViewRequests", m.historyReturnMode)
			}
		})
	}
}

func TestHistoryNavigation(t *testing.T) {
	m := sizedTestModel()
	for i := 0; i < 3; i++ {
		_ = m.requestHistory.Add(historyEntryFor("https://example.com"))
	}
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.requestHistoryCursor != 2 {
		t.Errorf("cursor after 3x j = %d, want 2 (clamped)", m.requestHistoryCursor)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.requestHistoryCursor != 1 {
		t.Errorf("cursor after k = %d, want 1", m.requestHistoryCursor)
	}
}

func TestReplay_ResendsResolvedRequestAndShowsResponse(t *testing.T) {
	var gotMethod, gotHeader, gotBody string
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		gotMethod = r.Method
		gotHeader = r.Header.Get("X-Token")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(nethttp.StatusAccepted)
		_, _ = w.Write([]byte(`{"value":2}`))
	}))
	defer server.Close()

	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor(server.URL))
	m, _ = m.openRequestHistory()

	m, cmd := pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlE})
	if cmd == nil {
		t.Fatal("replay returned no command")
	}
	msg, ok := cmd().(requestFinishedMsg)
	if !ok || !msg.Replayed {
		t.Fatalf("replay message = %#v, want replayed requestFinishedMsg", msg)
	}

	if gotMethod != "POST" || gotHeader != "resolved-secret" || gotBody != `{"resolved":true}` {
		t.Errorf("server received %s header=%q body=%q", gotMethod, gotHeader, gotBody)
	}

	updated, _ := m.Update(msg)
	m = updated.(Model)

	if m.mode != ViewResponse || m.previousMode != ViewHistory {
		t.Errorf("mode = %v (previous %v), want ViewResponse from ViewHistory", m.mode, m.previousMode)
	}
	if m.lastResponse == nil || m.lastResponse.StatusCode != nethttp.StatusAccepted {
		t.Errorf("lastResponse = %+v", m.lastResponse)
	}
	if m.requestHistory.Len() != 2 {
		t.Errorf("history length = %d, want 2", m.requestHistory.Len())
	}
	if replayed := m.requestHistory.Entries()[0]; replayed.EnvironmentName != "Test Environment" || !replayed.Replayed {
		t.Errorf("replayed entry = %+v, want the original environment and marked replayed", replayed)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ViewHistory {
		t.Errorf("mode after esc = %v, want ViewHistory", m.mode)
	}
	if m.requestHistoryCursor != 1 {
		t.Errorf("cursor = %d, want 1 (still on the original entry)", m.requestHistoryCursor)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ViewRequests {
		t.Errorf("mode after second esc = %v, want ViewRequests", m.mode)
	}
}

func TestReplay_UnknownProtocol(t *testing.T) {
	m := sizedTestModel()
	entry := historyEntryFor("https://example.com")
	entry.Protocol = "SMTP"
	_ = m.requestHistory.Add(entry)
	m, _ = m.openRequestHistory()

	m, cmd := m.replayHistoryEntry()

	if cmd != nil {
		t.Error("expected no command for unknown protocol")
	}
	if !strings.Contains(m.statusMessage, "Cannot replay") {
		t.Errorf("statusMessage = %q", m.statusMessage)
	}
}

func TestReplay_EmptyHistory(t *testing.T) {
	m := sizedTestModel()
	m, _ = m.openRequestHistory()

	_, cmd := m.replayHistoryEntry()
	if cmd != nil {
		t.Error("expected no command for empty history")
	}
}

func newEntryFor(name history.Protocol) history.Entry {
	return history.Entry{ItemName: "replayed", Protocol: name, Snapshot: postman.SavedResponse{RequestMethod: "GET", RequestURL: "https://example.com"}}
}

func TestReplayProtocols_AllHistoryProtocols(t *testing.T) {
	m := sizedTestModel()
	for _, name := range []history.Protocol{history.ProtocolHTTP, history.ProtocolGRPC, history.ProtocolServiceBus, history.ProtocolAMQP} {
		entry := newEntryFor(name)
		if execution, err := m.engine.PrepareReplay(entry); err != nil || execution.Protocol() != name {
			t.Errorf("PrepareReplay(%s) = %v, %v", name, execution, err)
		}
	}
	if _, err := m.engine.PrepareReplay(newEntryFor("SMTP")); !errors.Is(err, protocol.ErrUnknownProtocol) {
		t.Errorf("PrepareReplay(SMTP) error = %v, want ErrUnknownProtocol", err)
	}
}

func TestExecuteRequest_GRPCIsRecordedAsGRPC(t *testing.T) {
	m := sizedTestModel()
	item := postman.Item{
		Name:    "Say Hello",
		Request: &postman.Request{Method: "GRPC", URL: postman.URL{Raw: "grpc://"}},
	}

	_, cmd := m.executeRequest(item, m.breadcrumb)
	if cmd == nil {
		t.Fatal("gRPC execution returned no command")
	}
	msg := cmd().(requestFinishedMsg)
	if msg.Protocol != history.ProtocolGRPC || msg.Response.Error == nil {
		t.Errorf("msg = %+v, want gRPC protocol with invalid URL error", msg)
	}
}

func TestHistoryDiff_RequiresCurrentResponse(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("https://example.com"))
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(historyDiffKey)})

	if m.mode != ViewHistory {
		t.Errorf("mode = %v, want ViewHistory", m.mode)
	}
	if !strings.Contains(m.statusMessage, "No current response") {
		t.Errorf("statusMessage = %q", m.statusMessage)
	}
}

func TestHistoryDiff_ShowsChangesAndCloses(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("https://example.com"))
	m.lastResponse = &internalhttp.Response{Status: "500 Internal Server Error", StatusCode: 500, Body: `{"value":1}`}
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(historyDiffKey)})

	if m.mode != ViewHistoryDiff {
		t.Fatalf("mode = %v, want ViewHistoryDiff", m.mode)
	}
	content := m.renderHistoryDiffView()
	if !strings.Contains(content, "- Status: 200 OK") || !strings.Contains(content, "+ Status: 500 Internal Server Error") {
		t.Errorf("diff content missing status changes:\n%s", content)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if m.mode != ViewHistory {
		t.Errorf("mode after q = %v, want ViewHistory", m.mode)
	}
}

func TestBuildHistoryDiffContent_Identical(t *testing.T) {
	entry := historyEntryFor("https://example.com")
	lines := responseDiffLines(historyEntryResponse(entry))

	subject := historyEntrySubject(entry)
	content := buildHistoryDiffContent(historyDiffState{before: subject, after: subject}, textdiff.Lines(lines, lines))

	if !strings.Contains(content, "The responses are identical") {
		t.Errorf("content = %q", content)
	}
}

func TestResponseDiffLines(t *testing.T) {
	resp := &internalhttp.Response{
		Status:  "200 OK",
		Headers: map[string][]string{"X-B": {"2"}, "A-Header": {"1"}},
		Body:    `{"a":1}`,
	}

	got := responseDiffLines(resp)
	want := []string{"Status: 200 OK", "A-Header: 1", "X-B: 2", "", "{", `  "a": 1`, "}"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("responseDiffLines() = %q, want %q", got, want)
	}

	errResp := &internalhttp.Response{Error: errors.New("timeout")}
	if got := responseDiffLines(errResp); len(got) != 1 || got[0] != "Error: timeout" {
		t.Errorf("error lines = %q", got)
	}
}

func TestHistoryEntryResponse_RestoresError(t *testing.T) {
	entry := historyEntryFor("https://example.com")
	entry.Error = "dial tcp: refused"

	if resp := historyEntryResponse(entry); resp.Error == nil || resp.Error.Error() != entry.Error {
		t.Errorf("Error = %v, want %q", resp.Error, entry.Error)
	}
}

func TestRenderHistoryView(t *testing.T) {
	m := sizedTestModel()
	m.width = wideTerminalWidth
	m, _ = m.openRequestHistory()
	if view := m.renderHistoryView(); !strings.Contains(view, "No requests executed yet") {
		t.Errorf("empty view = %q", view)
	}

	_ = m.requestHistory.Add(historyEntryFor("https://example.com/orders"))
	view := m.renderHistoryView()
	for _, want := range []string{"POST Request", "https://example.com/orders", "Test Environment", "200 OK"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func historyEntryForItem(itemID string, savedAtOffset time.Duration) history.Entry {
	entry := historyEntryFor("https://example.com")
	entry.ItemID = itemID
	entry.ItemName = itemID
	entry.Snapshot.SavedAt = entry.Snapshot.SavedAt.Add(savedAtOffset)
	return entry
}

func selectFirstRequest(t *testing.T, m Model) (Model, postman.Item) {
	t.Helper()
	for i, item := range m.currentItems {
		if item.IsRequest() {
			m.cursor = i
			return m, item
		}
	}
	t.Fatal("test collection has no top-level request")
	return m, postman.Item{}
}

func TestCtrlY_ShowsOnlySelectedRequest(t *testing.T) {
	m, item := selectFirstRequest(t, sizedTestModel())
	selectedID := m.requestItemID(m.folderPathForCursor(), item.Name)
	_ = m.requestHistory.Add(historyEntryForItem(selectedID, 0))
	_ = m.requestHistory.Add(historyEntryForItem("other", time.Second))
	_ = m.requestHistory.Add(historyEntryForItem(selectedID, 2*time.Second))

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlY})

	entries := m.visibleHistoryEntries()
	if len(entries) != 2 {
		t.Fatalf("visible = %d, want 2", len(entries))
	}
	for _, entry := range entries {
		if entry.ItemID != selectedID {
			t.Errorf("visible entry for %q, want %q", entry.ItemID, selectedID)
		}
	}
	if view := m.renderHistoryView(); !strings.Contains(view, "Request History: "+item.Name) {
		t.Errorf("view missing scoped title:\n%s", view)
	}

	for range 3 {
		m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	}
	if m.requestHistoryCursor != 1 {
		t.Errorf("cursor = %d, want 1 (clamped to the scoped list)", m.requestHistoryCursor)
	}
}

func TestCtrlY_WithoutSelectedRequestShowsAll(t *testing.T) {
	m := sizedTestModel()
	m.mode = ViewCollections
	_ = m.requestHistory.Add(historyEntryForItem("a", 0))
	_ = m.requestHistory.Add(historyEntryForItem("b", time.Second))

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlY})

	if got := len(m.visibleHistoryEntries()); got != 2 {
		t.Errorf("visible = %d, want 2", got)
	}
}

func TestHistoryCommand_WidensScopedHistoryToAll(t *testing.T) {
	m, item := selectFirstRequest(t, sizedTestModel())
	_ = m.requestHistory.Add(historyEntryForItem(m.requestItemID(m.folderPathForCursor(), item.Name), 0))
	_ = m.requestHistory.Add(historyEntryForItem("other", time.Second))
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlY})

	m, _ = m.commandRegistry.ExecuteCommand(m, "history", nil)

	if got := len(m.visibleHistoryEntries()); got != 2 {
		t.Errorf("visible = %d, want 2", got)
	}
	if m.historyReturnMode != ViewRequests {
		t.Errorf("historyReturnMode = %v, want ViewRequests", m.historyReturnMode)
	}
}

func TestRecordHistory_OtherRequestKeepsScopedCursor(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryForItem("a", 0))
	_ = m.requestHistory.Add(historyEntryForItem("a", time.Second))
	m.requestHistoryScope = requestHistoryScope{itemID: "a", itemName: "a"}
	m.requestHistoryCursor = 1

	m = m.recordHistory(requestFinishedMsg{ItemID: "b", ItemName: "b", Response: &internalhttp.Response{}})

	if m.requestHistoryCursor != 1 {
		t.Errorf("cursor = %d, want 1", m.requestHistoryCursor)
	}
}

func TestDeleteHistoryEntry_ConfirmRemovesSelected(t *testing.T) {
	m := sizedTestModel()
	older, newer := historyEntryForItem("a", 0), historyEntryForItem("a", time.Second)
	_ = m.requestHistory.Add(older)
	_ = m.requestHistory.Add(newer)
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(deleteHistoryEntryKey)})
	if m.requestHistory.Len() != 2 {
		t.Fatal("entry deleted before confirmation")
	}
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(confirmKey)})

	entries := m.requestHistory.Entries()
	if len(entries) != 1 || !entries[0].Snapshot.SavedAt.Equal(newer.Snapshot.SavedAt) {
		t.Fatalf("entries = %+v, want only the newer entry", entries)
	}
	if m.requestHistoryCursor != 0 {
		t.Errorf("cursor = %d, want 0", m.requestHistoryCursor)
	}
}

func TestDeleteHistoryEntry_CancelKeepsEntry(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryForItem("a", 0))
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(deleteHistoryEntryKey)})
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(cancelKey)})

	if m.requestHistory.Len() != 1 {
		t.Errorf("history length = %d, want 1", m.requestHistory.Len())
	}
}

func TestDeleteHistoryEntry_RequestFinishingDuringConfirmation(t *testing.T) {
	m := sizedTestModel()
	target := historyEntryForItem("a", 0)
	_ = m.requestHistory.Add(target)
	m, _ = m.openRequestHistory()
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(deleteHistoryEntryKey)})

	m = m.recordHistory(requestFinishedMsg{ItemID: "b", ItemName: "b", Response: &internalhttp.Response{}})
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(confirmKey)})

	entries := m.requestHistory.Entries()
	if len(entries) != 1 || entries[0].ItemID != "b" {
		t.Errorf("entries = %+v, want only the newly finished request", entries)
	}
}

func TestDeleteHistoryEntry_EmptyHistory(t *testing.T) {
	m := sizedTestModel()
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(deleteHistoryEntryKey)})

	if m.pendingConfirmation != nil {
		t.Error("asked to confirm deleting nothing")
	}
}

func TestFormatByteSize(t *testing.T) {
	tests := map[int]string{
		0:                   "0B",
		bytesPerKiB - 1:     "1023B",
		bytesPerKiB:         "1.0KB",
		bytesPerMiB * 3 / 2: "1.5MB",
	}
	for size, want := range tests {
		if got := formatByteSize(size); got != want {
			t.Errorf("formatByteSize(%d) = %q, want %q", size, got, want)
		}
	}
}
