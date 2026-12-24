package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/script"
	"github.com/jaforsgren/postOffice/internal/timing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestNewHistoryEntry_RecordsTestsTimingAndCollection(t *testing.T) {
	phases := []timing.Phase{{Name: "DNS", Duration: time.Millisecond}}
	msg := requestFinishedMsg{
		ItemID:         "C/req",
		CollectionName: "C",
		Response:       &internalhttp.Response{StatusCode: 200, Timing: phases},
		TestResult:     &script.TestResult{Tests: []script.Test{{Passed: true}, {Passed: true}, {Passed: false}}},
	}

	entry := newHistoryEntry(msg, time.Now())

	if entry.CollectionName != "C" || len(entry.Timing) != 1 {
		t.Errorf("entry = %+v", entry)
	}
	if entry.Tests == nil || entry.Tests.Passed != 2 || entry.Tests.Failed != 1 {
		t.Errorf("tests = %+v, want 2 passed, 1 failed", entry.Tests)
	}
	if historyEntryResponse(entry).Timing[0].Name != "DNS" {
		t.Error("the restored response must carry the recorded timing phases")
	}

	msg.TestResult = &script.TestResult{}
	if newHistoryEntry(msg, time.Now()).Tests != nil {
		t.Error("no tests ran: want no test summary")
	}
}

func TestHistoryPin_TogglesAndShowsMarker(t *testing.T) {
	m := sizedTestModel()
	_ = m.requestHistory.Add(historyEntryForItem("a", 0))
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, runes(pinHistoryEntryKey))

	entry, _ := m.selectedHistoryEntry()
	if !entry.Pinned || !strings.Contains(ansi.Strip(m.renderHistoryView()), historyPinnedMarker) {
		t.Errorf("entry = %+v, want pinned and marked", entry)
	}
	m, _ = pressKey(m, runes(pinHistoryEntryKey))
	if entry, _ := m.selectedHistoryEntry(); entry.Pinned {
		t.Error("p again must unpin")
	}
}

func TestHistoryClear_DeletesListedUnpinnedEntriesAfterConfirmation(t *testing.T) {
	m := sizedTestModel()
	pinned := historyEntryForItem("a", 0)
	pinned.Pinned = true
	_ = m.requestHistory.Add(pinned)
	_ = m.requestHistory.Add(historyEntryForItem("a", time.Second))
	_ = m.requestHistory.Add(historyEntryForItem("b", 2*time.Second))
	m, _ = m.openScopedRequestHistory(requestHistoryScope{itemID: "a", itemName: "a"})

	m, _ = pressKey(m, runes(clearHistoryKey))
	if m.pendingConfirmation == nil || m.requestHistory.Len() != 3 {
		t.Fatal("clearing must ask first")
	}
	m, _ = pressKey(m, runes(confirmKey))

	entries := m.requestHistory.Entries()
	if len(entries) != 2 || entries[0].ItemID != "b" || !entries[1].Pinned {
		t.Errorf("entries = %+v, want b and the pinned a", entries)
	}
}

func TestHistoryClear_NothingButPinned(t *testing.T) {
	m := sizedTestModel()
	pinned := historyEntryForItem("a", 0)
	pinned.Pinned = true
	_ = m.requestHistory.Add(pinned)
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, runes(clearHistoryKey))

	if m.pendingConfirmation != nil {
		t.Error("asked to confirm clearing only pinned entries")
	}
}

func groupedHistoryModel(t *testing.T) Model {
	t.Helper()
	m := sizedTestModel()
	for i, duration := range []int64{100, 300, 200} {
		entry := historyEntryForItem("a", time.Duration(i)*time.Second)
		entry.Snapshot.DurationMS = duration
		_ = m.requestHistory.Add(entry)
	}
	failed := historyEntryForItem("b", 10*time.Second)
	failed.Error = "refused"
	_ = m.requestHistory.Add(failed)
	m, _ = m.openRequestHistory()
	return pressKeys(t, m, runes(historyGroupKey))
}

func TestHistoryGroups_OneRowPerRequest(t *testing.T) {
	m := groupedHistoryModel(t)

	rows := m.historyRows(time.Now())
	if len(rows) != 2 || rows[0].group.itemID != "b" || rows[1].group.itemID != "a" {
		t.Fatalf("rows = %+v, want groups b then a", rows)
	}
	if rate := rows[1].group.passRate(); rate != percent {
		t.Errorf("a pass rate = %d, want %d", rate, percent)
	}
	if rate := rows[0].group.passRate(); rate != 0 {
		t.Errorf("b pass rate = %d, want 0", rate)
	}
	view := ansi.Strip(m.renderHistoryView())
	for _, want := range []string{"3 run(s)", "100% pass", "▁█▄"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
}

func TestHistoryGroups_ExpandListsEntries(t *testing.T) {
	m := groupedHistoryModel(t)
	m, _ = pressKey(m, runes("j"))

	m, _ = pressKey(m, runes(expandHistoryGroupKey))

	if got := m.historySelectableCount(); got != 5 {
		t.Fatalf("selectable rows = %d, want 2 groups and a's 3 entries", got)
	}
	m, _ = pressKey(m, runes("j"))
	if entry, ok := m.selectedHistoryEntry(); !ok || entry.ItemID != "a" {
		t.Errorf("selected = %+v, want a's newest entry", entry)
	}
	m, _ = pressKey(m, runes(expandHistoryGroupKey))
	if row, _ := m.selectedHistoryRow(); row.kind != historyRowGroup || m.historySelectableCount() != 2 {
		t.Errorf("z on an entry must fold its group onto the group row, got %+v", row)
	}
}

func TestHistoryGroups_EnterFoldsAndToggleBackKeepsRequest(t *testing.T) {
	m := groupedHistoryModel(t)
	m, _ = pressKey(m, runes("j"))

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.mode != ViewHistory || !m.historyExpandedGroups["a"] {
		t.Fatalf("enter on a group: mode %v, expanded %v", m.mode, m.historyExpandedGroups)
	}

	m, _ = pressKey(m, runes(historyGroupKey))
	if entry, ok := m.selectedHistoryEntry(); m.historyGrouped || !ok || entry.ItemID != "a" {
		t.Errorf("ungrouped selection = %+v, want a's latest entry", entry)
	}
}

func TestSparkline(t *testing.T) {
	if got := sparkline([]int64{1, 8, 1}); got != "▁█▁" {
		t.Errorf("sparkline = %q", got)
	}
	if got := sparkline([]int64{5, 5}); got != "▁▁" {
		t.Errorf("flat sparkline = %q", got)
	}
	if sparkline(nil) != "" {
		t.Error("empty sparkline must be empty")
	}
}

func TestHistoryGroups_RecentDurationsOldestFirst(t *testing.T) {
	group := historyGroups([]history.Entry{
		{ItemID: "a", Snapshot: historyEntryFor("").Snapshot},
	})[0]
	group.entries[0].Snapshot.DurationMS = 7
	group.entries = append(group.entries, history.Entry{ItemID: "a"})

	if got := group.recentDurations(); len(got) != 2 || got[0] != 0 || got[1] != 7 {
		t.Errorf("recentDurations = %v, want oldest (0) first", got)
	}
}
