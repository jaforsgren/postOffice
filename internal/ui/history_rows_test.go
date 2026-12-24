package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var historyTestNow = time.Date(2026, 12, 23, 15, 30, 0, 0, time.Local)

func TestFormatRelativeTime(t *testing.T) {
	tests := map[string]time.Time{
		"just now":        historyTestNow.Add(-30 * time.Second),
		"2m ago":          historyTestNow.Add(-2*time.Minute - 10*time.Second),
		"09:15":           time.Date(2026, 12, 23, 9, 15, 0, 0, time.Local),
		"yesterday 14:03": time.Date(2026, 12, 22, 14, 3, 0, 0, time.Local),
		"Dec 21 08:00":    time.Date(2026, 12, 21, 8, 0, 0, 0, time.Local),
		"2025-06-01":      time.Date(2025, 6, 1, 8, 0, 0, 0, time.Local),
	}
	for want, at := range tests {
		if got := formatRelativeTime(at, historyTestNow); got != want {
			t.Errorf("formatRelativeTime(%v) = %q, want %q", at, got, want)
		}
	}
}

func TestHistoryDayLabel(t *testing.T) {
	tests := map[string]time.Time{
		historyTodayLabel:     time.Date(2026, 12, 23, 0, 1, 0, 0, time.Local),
		historyYesterdayLabel: time.Date(2026, 12, 22, 23, 59, 0, 0, time.Local),
		"Dec 21":              time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local),
		"Dec 21, 2025":        time.Date(2025, 12, 21, 12, 0, 0, 0, time.Local),
	}
	for want, at := range tests {
		if got := historyDayLabel(at, historyTestNow); got != want {
			t.Errorf("historyDayLabel(%v) = %q, want %q", at, got, want)
		}
	}
}

func entryAt(itemID string, at time.Time) history.Entry {
	entry := historyEntryForItem(itemID, 0)
	entry.Snapshot.SavedAt = at
	return entry
}

// twoDayHistoryModel has entries a (two days ago), b and c (today), so the
// history lists a separator above c and another above a.
func twoDayHistoryModel(t *testing.T) Model {
	t.Helper()
	m := sizedTestModel()
	now := time.Now()
	_ = m.requestHistory.Add(entryAt("a", now.AddDate(0, 0, -2)))
	_ = m.requestHistory.Add(entryAt("b", now.Add(-2*time.Second)))
	_ = m.requestHistory.Add(entryAt("c", now.Add(-time.Second)))
	m, _ = m.openRequestHistory()
	return m
}

func TestHistoryRows_SeparateDays(t *testing.T) {
	rows := twoDayHistoryModel(t).historyRows(time.Now())

	var kinds []historyRowKind
	for _, row := range rows {
		kinds = append(kinds, row.kind)
	}
	want := []historyRowKind{historyRowSeparator, historyRowEntry, historyRowEntry, historyRowSeparator, historyRowEntry}
	if !slices.Equal(kinds, want) || rows[0].label != historyTodayLabel {
		t.Errorf("row kinds = %v (first %q), want %v under Today", kinds, rows[0].label, want)
	}
}

func TestHistoryCursor_SkipsSeparators(t *testing.T) {
	m := twoDayHistoryModel(t)

	var selected []string
	for range 4 {
		entry, ok := m.selectedHistoryEntry()
		if !ok {
			t.Fatalf("cursor %d is on no entry", m.requestHistoryCursor)
		}
		selected = append(selected, entry.ItemID)
		m, _ = pressKey(m, runes("j"))
	}

	if want := []string{"c", "b", "a", "a"}; !slices.Equal(selected, want) {
		t.Errorf("selected while moving down = %v, want %v", selected, want)
	}
}

func TestRecordHistory_KeepsSelectionAcrossSeparators(t *testing.T) {
	m := twoDayHistoryModel(t)
	m, _ = pressKey(m, runes("G"))

	m = m.recordHistory(requestFinishedMsg{ItemID: "d", ItemName: "d", Response: &internalhttp.Response{}})

	if entry, _ := m.selectedHistoryEntry(); entry.ItemID != "a" {
		t.Errorf("selected = %q, want a", entry.ItemID)
	}
}

func TestHistoryFilter_CyclesOutcomesProtocolsAndEnvironments(t *testing.T) {
	failed := historyEntryForItem("a", 0)
	failed.Snapshot.StatusCode = 500
	grpc := historyEntryForItem("b", 0)
	grpc.Protocol = history.ProtocolGRPC
	grpc.EnvironmentName = "dev"
	entries := []history.Entry{failed, grpc}

	var labels []string
	filter := historyFilter{}
	for range 7 {
		labels = append(labels, filter.String())
		filter = filter.next(historyFilterChoices(entries))
	}
	want := []string{"all", "failed", "success", "protocol HTTP", "protocol gRPC", "env Test Environment", "env dev"}
	if !slices.Equal(labels, want) {
		t.Errorf("cycle = %v, want %v", labels, want)
	}
	if filter.kind != historyFilterAll {
		t.Errorf("after the last choice: %v, want all", filter)
	}

	if !(historyFilter{kind: historyFilterFailed}).admits(failed) || (historyFilter{kind: historyFilterSuccess}).admits(failed) {
		t.Error("a 500 must be failed, not success")
	}
	if !(historyFilter{kind: historyFilterEnvironment, value: "dev"}).admits(grpc) || (historyFilter{kind: historyFilterProtocol, value: "HTTP"}).admits(grpc) {
		t.Error("the gRPC entry in dev must pass env dev, not protocol HTTP")
	}
}

func TestHistoryFilterKey_ShowsFilterInHeading(t *testing.T) {
	m := sizedTestModel()
	failed := historyEntryForItem("a", 0)
	failed.Error = "refused"
	_ = m.requestHistory.Add(failed)
	_ = m.requestHistory.Add(historyEntryForItem("b", time.Second))
	m, _ = m.openRequestHistory()

	m, _ = pressKey(m, runes(historyFilterKey))

	if entries := m.visibleHistoryEntries(); len(entries) != 1 || entries[0].ItemID != "a" {
		t.Errorf("visible = %+v, want only the failed entry", entries)
	}
	if heading := ansi.Strip(m.historyHeading()); !strings.Contains(heading, "filter: failed") {
		t.Errorf("heading = %q", heading)
	}
}

func TestHistorySearch_MatchesNameURLAndEnvironment(t *testing.T) {
	m := sizedTestModel()
	byName := historyEntryForItem("orders", 0)
	byURL := historyEntryForItem("x", time.Second)
	byURL.Snapshot.RequestURL = "https://example.com/ORDERS/1"
	byEnvironment := historyEntryForItem("y", 2*time.Second)
	byEnvironment.EnvironmentName = "orders-staging"
	_ = m.requestHistory.Add(byName)
	_ = m.requestHistory.Add(byURL)
	_ = m.requestHistory.Add(byEnvironment)
	_ = m.requestHistory.Add(historyEntryForItem("users", 3*time.Second))
	m, _ = m.openRequestHistory()

	m = pressKeys(t, m, runes(keyFilter), runes("orders"), tea.KeyMsg{Type: tea.KeyEnter})

	if got := len(m.visibleHistoryEntries()); got != 3 {
		t.Errorf("matches = %d, want 3", got)
	}
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != ViewHistory || len(m.visibleHistoryEntries()) != 4 {
		t.Errorf("esc: mode %v with %d entries, want the history with the search cleared", m.mode, len(m.visibleHistoryEntries()))
	}
}

func TestHistoryColumnsFor_DropsColumnsOnNarrowWidths(t *testing.T) {
	wide := historyColumnsFor(wideTerminalWidth)
	if !wide.protocol || !wide.duration || !wide.size || !wide.environment || wide.urlWidth == 0 || wide.nameWidth != historyMaxNameWidth {
		t.Errorf("wide columns = %+v, want every column and the URL", wide)
	}
	narrow := historyColumnsFor(60)
	if narrow.environment || narrow.urlWidth != 0 || narrow.nameWidth < historyMinNameWidth {
		t.Errorf("narrow columns = %+v, want no environment or URL and a readable name", narrow)
	}
}

func TestHistoryList_RowsFitTheWidth(t *testing.T) {
	m := twoDayHistoryModel(t)
	const width = 70
	for _, line := range m.buildHistoryListLines(width, testTerminalHeight) {
		if got := ansi.StringWidth(line); got > width {
			t.Errorf("line is %d cells wide, want at most %d: %q", got, width, ansi.Strip(line))
		}
	}
}

func TestHistoryMedian_HighlightsSlowDurations(t *testing.T) {
	var entries []history.Entry
	for _, duration := range []int64{100, 100, 110, 90} {
		entry := historyEntryForItem("a", 0)
		entry.Snapshot.DurationMS = duration
		entries = append(entries, entry)
	}
	median := historyDurationMedians(entries)["a"]

	if median.milliseconds != 100 || median.samples != 4 {
		t.Fatalf("median = %+v, want 100ms over 4", median)
	}
	for duration, want := range map[int64]lipgloss.Style{100: historyDimStyle, 160: historySlowStyle, 400: historyVerySlowStyle} {
		if median.durationStyle(duration).GetForeground() != want.GetForeground() {
			t.Errorf("durationStyle(%d) = %v, want %v", duration, median.durationStyle(duration).GetForeground(), want.GetForeground())
		}
	}
	if (historyMedian{milliseconds: 100, samples: historyMinMedianSamples - 1}).durationStyle(1000).GetForeground() != historyDimStyle.GetForeground() {
		t.Error("too few samples must not highlight")
	}
}
