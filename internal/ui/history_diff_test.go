package ui

import (
	"strings"
	"testing"
	"time"

	internalhttp "github.com/jaforsgren/postOffice/internal/http"

	"github.com/charmbracelet/x/ansi"
)

// markedPairModel has two entries for one request that differ in status,
// request URL and body; the older one (second row) is marked and the newer
// one selected.
func markedPairModel(t *testing.T) Model {
	t.Helper()
	m := sizedTestModel()
	older := historyEntryForItem("a", 0)
	newer := historyEntryForItem("a", time.Second)
	newer.Snapshot.Status, newer.Snapshot.StatusCode = "404 Not Found", 404
	newer.Snapshot.RequestURL = "https://example.com/v2"
	_ = m.requestHistory.Add(older)
	_ = m.requestHistory.Add(newer)
	m, _ = m.openRequestHistory()

	m = pressKeys(t, m, runes("j"), runes(historyMarkKey), runes("k"))
	if m.historyMark == nil || !m.historyMark.Same(older) {
		t.Fatalf("mark = %+v, want the older entry", m.historyMark)
	}
	return m
}

func TestHistoryMark_ShowsAndToggles(t *testing.T) {
	m := markedPairModel(t)

	if view := ansi.Strip(m.renderHistoryView()); !strings.Contains(view, historyMarkMarker) {
		t.Errorf("view missing the mark:\n%s", view)
	}
	m = pressKeys(t, m, runes("j"), runes(historyMarkKey))
	if m.historyMark != nil {
		t.Error("space on the marked entry must unmark it")
	}
}

func TestHistoryDiff_DiffsMarkedAgainstSelected(t *testing.T) {
	m := markedPairModel(t)
	m.lastResponse = &internalhttp.Response{Status: "500 Internal Server Error"}

	m, _ = pressKey(m, runes(historyDiffKey))

	if m.mode != ViewHistoryDiff {
		t.Fatalf("mode = %v, want ViewHistoryDiff", m.mode)
	}
	content := ansi.Strip(m.renderHistoryDiffView())
	if !strings.Contains(content, "- Status: 200 OK") || !strings.Contains(content, "+ Status: 404 Not Found") {
		t.Errorf("diff is not marked → selected:\n%s", content)
	}
	if strings.Contains(content, "500") {
		t.Errorf("diff used the current response despite the mark:\n%s", content)
	}
}

func TestHistoryDiff_MarkedEntryAgainstItself(t *testing.T) {
	m := markedPairModel(t)
	m, _ = pressKey(m, runes("j"))

	m, _ = pressKey(m, runes(historyDiffKey))

	if m.mode != ViewHistory {
		t.Errorf("mode = %v, want to stay in the history", m.mode)
	}
}

func TestHistoryDiff_TogglesRequestSide(t *testing.T) {
	m := markedPairModel(t)
	m, _ = pressKey(m, runes(historyDiffKey))

	m, _ = pressKey(m, runes(historyDiffSideKey))

	content := ansi.Strip(m.renderHistoryDiffView())
	if !strings.Contains(content, "- POST https://example.com") || !strings.Contains(content, "+ POST https://example.com/v2") {
		t.Errorf("request side diff missing the URL change:\n%s", content)
	}
	if m.historyDiff.side != historyDiffRequestSide {
		t.Errorf("side = %v, want request", m.historyDiff.side)
	}
}

func TestHistoryDiff_NextAndPreviousHunk(t *testing.T) {
	m := sizedTestModel()
	m.historyDiff = historyDiffState{
		before: historyDiffSubject{response: &internalhttp.Response{Body: numberedLines(60, -1)}},
		after:  historyDiffSubject{response: &internalhttp.Response{Body: numberedLines(60, 5, 50)}},
	}
	m.mode = ViewHistoryDiff
	m = m.refreshHistoryDiff()
	if len(m.historyDiff.hunks) != 2 {
		t.Fatalf("hunks = %v, want 2", m.historyDiff.hunks)
	}

	m, _ = pressKey(m, runes(keyNextMatch))
	if m.historyDiffViewport.YOffset != m.historyDiff.hunks[0] {
		t.Errorf("n: offset = %d, want first hunk %d", m.historyDiffViewport.YOffset, m.historyDiff.hunks[0])
	}
	m, _ = pressKey(m, runes(keyNextMatch))
	second := m.historyDiffViewport.YOffset
	m, _ = pressKey(m, runes(keyPrevMatch))
	if m.historyDiffViewport.YOffset != m.historyDiff.hunks[0] || second <= m.historyDiff.hunks[0] {
		t.Errorf("N: offset = %d (after n at %d), want back on the first hunk %d", m.historyDiffViewport.YOffset, second, m.historyDiff.hunks[0])
	}
}

// numberedLines is count numbered lines, with the lines at changed altered.
func numberedLines(count int, changed ...int) string {
	lines := make([]string, count)
	for i := range lines {
		lines[i] = "line " + strings.Repeat("x", i)
		for _, c := range changed {
			if c == i {
				lines[i] = "changed"
			}
		}
	}
	return strings.Join(lines, "\n")
}

func TestRequestDiffLines(t *testing.T) {
	resp := &internalhttp.Response{
		RequestMethod:  "POST",
		RequestURL:     "https://example.com",
		RequestHeaders: map[string]string{"X-B": "2", "A": "1"},
		RequestBody:    `{"a":1}`,
	}

	got := strings.Join(requestDiffLines(resp), "\n")
	want := strings.Join([]string{"POST https://example.com", "A: 1", "X-B: 2", "", "{", `  "a": 1`, "}"}, "\n")
	if got != want {
		t.Errorf("requestDiffLines() = %q, want %q", got, want)
	}
}
