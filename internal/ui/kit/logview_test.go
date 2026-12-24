package kit

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func testLogLines(count int) []LogLine {
	lines := make([]LogLine, count)
	for i := range lines {
		lines[i] = LogLine{Timestamp: time.Now(), Message: fmt.Sprintf("entry %d", i), Error: i%2 == 0}
	}
	return lines
}

func pressLogKey(v *LogView, key string) {
	v.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
}

func TestLogView_OpensOnTheNewestLines(t *testing.T) {
	v := NewLogView(LogViewStyles{})
	v.SetSize(100, 20)
	v.Activate(testLogLines(50))

	view := ansi.Strip(v.View())
	if !strings.Contains(view, "entry 49") || strings.Contains(view, "entry 0]") {
		t.Errorf("expected the newest entries:\n%s", view)
	}
	if !strings.Contains(view, "Session Logs (50 entries)") {
		t.Errorf("missing title:\n%s", view)
	}
}

func TestLogView_VimMotions(t *testing.T) {
	v := NewLogView(LogViewStyles{})
	v.SetSize(100, 20)
	v.Activate(testLogLines(50))

	pressLogKey(v, "g")
	if v.offset != v.maxOffset() {
		t.Fatal("a single g moved the view")
	}
	pressLogKey(v, "g")
	if v.offset != 0 {
		t.Errorf("gg offset = %d", v.offset)
	}
	v.Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	if v.offset != v.visibleLines()/2 {
		t.Errorf("ctrl+d offset = %d", v.offset)
	}
	v.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	pressLogKey(v, "k")
	if v.offset != 0 {
		t.Errorf("ctrl+u, k offset = %d", v.offset)
	}
	pressLogKey(v, "G")
	if v.offset != v.maxOffset() {
		t.Errorf("G offset = %d", v.offset)
	}
	pressLogKey(v, "j")
	if v.offset != v.maxOffset() {
		t.Errorf("j past the end moved to %d", v.offset)
	}
}

func TestLogView_EmptyAndInactive(t *testing.T) {
	v := NewLogView(LogViewStyles{})
	v.SetSize(100, 20)
	if v.View() != "" {
		t.Error("an inactive view rendered")
	}
	v.Activate(nil)
	if !strings.Contains(v.View(), logViewEmpty) {
		t.Errorf("expected %q", logViewEmpty)
	}
	v.Deactivate()
	if v.IsActive() {
		t.Error("still active")
	}
}

func TestLogView_FitsItsSizeWithLongLines(t *testing.T) {
	const width, height = 60, 20
	v := NewLogView(LogViewStyles{})
	v.SetSize(width, height)
	lines := testLogLines(50)
	lines[len(lines)-1].Message = strings.Repeat("long message ", 20)
	v.Activate(lines)

	view := v.View()
	if got := lipgloss.Height(view); got != height {
		t.Errorf("view is %d rows tall, want %d:\n%s", got, height, ansi.Strip(view))
	}
	for _, row := range strings.Split(view, "\n") {
		if ansi.StringWidth(row) > width {
			t.Errorf("row is %d columns wide, want at most %d: %q", ansi.StringWidth(row), width, ansi.Strip(row))
		}
	}
}
