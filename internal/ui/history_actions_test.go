package ui

import (
	"strings"
	"testing"

	"github.com/jaforsgren/postOffice/internal/history"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// wideTerminalWidth leaves room for every history column, the URL included.
const wideTerminalWidth = 240

// combinedHistoryModel is the combined view with one history entry for
// collection A's users request, open in the history view.
func combinedHistoryModel(t *testing.T) (Model, history.Entry) {
	t.Helper()
	m, _, _ := combinedModel(t)
	m.width, m.height = testTerminalWidth, testTerminalHeight
	entry := historyEntryForItem(combinedA+"/"+usersRequest, 0)
	entry.ItemName = usersRequest
	_ = m.requestHistory.Add(entry)
	m, _ = m.openRequestHistory()
	return m, entry
}

func TestHistoryEnter_OpensEntryWithoutSending(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("http://127.0.0.1:1/never-called"))
	m, _ = m.openRequestHistory()

	m, cmd := pressKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	if cmd != nil {
		t.Error("opening an entry must not send anything")
	}
	if m.mode != ViewResponse || m.previousMode != ViewHistory {
		t.Fatalf("mode = %v (previous %v), want ViewResponse from ViewHistory", m.mode, m.previousMode)
	}
	if m.lastResponse == nil || m.lastResponse.Body != `{"value":1}` || m.lastExecutedItemID != "Test Collection/POST Request" {
		t.Errorf("lastResponse = %+v, item %q", m.lastResponse, m.lastExecutedItemID)
	}
	if m.requestHistory.Len() != 1 {
		t.Errorf("history length = %d, want 1 (nothing recorded)", m.requestHistory.Len())
	}

	m, _ = pressKey(m, runes(timingKey))
	if m.mode != ViewTiming {
		t.Errorf("t from an opened entry: mode = %v, want ViewTiming", m.mode)
	}
	m, _ = pressKey(m, runes(timingKey))
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ViewHistory {
		t.Errorf("esc: mode = %v, want ViewHistory", m.mode)
	}
}

func TestHistoryRunKeyInOpenedEntry_Replays(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("http://127.0.0.1:1/refused"))
	m, _ = m.openRequestHistory()
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEnter})

	_, cmd := pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlE})

	if cmd == nil {
		t.Fatal("ctrl+e on an opened entry returned no command")
	}
	if msg, ok := cmd().(requestFinishedMsg); !ok || !msg.Replayed {
		t.Errorf("message = %#v, want a replay", msg)
	}
}

func TestHistoryJump_OpensTheEntrysRequest(t *testing.T) {
	m, _ := combinedHistoryModel(t)

	m, _ = pressKey(m, runes(jumpToHistoryRequestKey))

	if m.mode != ViewRequests {
		t.Fatalf("mode = %v, want ViewRequests", m.mode)
	}
	if item, ok := m.selectedItem(); !ok || item.Name != usersRequest {
		t.Errorf("selected = %+v, want %s", item, usersRequest)
	}
}

func TestHistoryJump_GoneRequestStaysInHistory(t *testing.T) {
	m, _ := combinedHistoryModel(t)
	_ = m.requestHistory.Add(historyEntryForItem(combinedA+"/Deleted", 1))
	m = m.clampHistoryCursor()

	m, _ = pressKey(m, runes(jumpToHistoryRequestKey))

	if m.mode != ViewHistory || !strings.Contains(m.statusMessage, errHistoryRequestIsGone.Error()) {
		t.Errorf("mode = %v, status = %q; want history with a gone message", m.mode, m.statusMessage)
	}
}

func TestHistorySave_AddsSavedResponseToTheRequest(t *testing.T) {
	m, entry := combinedHistoryModel(t)

	m, _ = pressKey(m, runes(saveHistoryEntryKey))

	saved, err := m.parser.GetSavedResponses(entry.ItemID)
	if err != nil || len(saved) != 1 || !saved[0].SavedAt.Equal(entry.Snapshot.SavedAt) {
		t.Errorf("saved = %+v, %v; want the entry's snapshot", saved, err)
	}
}

func TestHistoryTab_ShowsDetailsPane(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("https://example.com/orders"))
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyTab})

	view := ansi.Strip(m.renderHistoryView())
	for _, want := range []string{"REQUEST", "POST https://example.com/orders", "X-Token: resolved-secret", "RESPONSE"} {
		if !strings.Contains(view, want) {
			t.Errorf("details pane missing %q:\n%s", want, view)
		}
	}
}

func TestHistoryYank_TargetsSelectedEntry(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryFor("https://example.com/orders"))
	m, _ = m.openRequestHistory()

	target, err := m.currentYankTarget()
	if err != nil {
		t.Fatalf("currentYankTarget() error = %v", err)
	}
	curl, _, _ := target.yankText(yankRequestKey)
	if !strings.Contains(curl, "https://example.com/orders") || !strings.Contains(curl, "resolved-secret") {
		t.Errorf("curl = %q", curl)
	}
	if body, _, _ := target.yankText(yankBodyKey); body != `{"value":1}` {
		t.Errorf("body = %q", body)
	}
}

func TestHistoryRow_MarksReplayedEntries(t *testing.T) {
	entry := historyEntryFor("https://example.com")
	entry.Replayed = true

	if row := ansi.Strip(sizedTestModel().historyEntryFlags(entry)); !strings.Contains(row, historyReplayedMarker) {
		t.Errorf("row = %q, want the replayed marker", row)
	}
}
