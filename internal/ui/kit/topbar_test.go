package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const testSectionRows = 4

func testTopBar() TopBar {
	return TopBar{Title: "App", SectionRows: testSectionRows}
}

func TestTopBar_HasItsHeightAndWidthWhateverTheContent(t *testing.T) {
	bar := testTopBar()
	long := []string{"1", "2", "3", "4", "5", "6", strings.Repeat("wide ", 50)}
	shortcuts := make([]Shortcut, 20)
	for i := range shortcuts {
		shortcuts[i] = Shortcut{Key: "k", Description: "does something"}
	}
	for _, width := range []int{40, 120} {
		view := bar.Render(width, []TopBarSection{{Heading: "CONTEXT", Lines: long}}, shortcuts)
		if got := lipgloss.Height(view); got != bar.Height() {
			t.Errorf("width %d: height = %d, want %d", width, got, bar.Height())
		}
		for _, line := range strings.Split(view, "\n") {
			if w := ansi.StringWidth(line); w > width {
				t.Errorf("width %d: line is %d wide", width, w)
			}
		}
	}
}

func TestTopBar_JoinSectionsPutsARuleBetweenPaddedColumns(t *testing.T) {
	joined := testTopBar().JoinSections([][]string{{"A", "long cell"}, {"B"}})
	lines := strings.Split(joined, "\n")
	if len(lines) != topBarHeadingRows+testSectionRows {
		t.Fatalf("rows = %d", len(lines))
	}
	if lines[0] != "A         │ B" {
		t.Errorf("first row = %q", lines[0])
	}
	if lines[1] != "long cell │" {
		t.Errorf("second row = %q", lines[1])
	}
}

func TestTopBar_ShortcutsFlowIntoColumnsThatFit(t *testing.T) {
	bar := testTopBar()
	shortcuts := make([]Shortcut, testSectionRows+1)
	for i := range shortcuts {
		shortcuts[i] = Shortcut{Key: "x", Description: "act"}
	}
	rows := bar.shortcutColumns(shortcuts, 100)
	if len(rows) != testSectionRows {
		t.Fatalf("rows = %d", len(rows))
	}
	if !strings.Contains(rows[0], "<x> act") || strings.Count(rows[0], "<x>") != 2 {
		t.Errorf("first row = %q, want two columns", rows[0])
	}
	if narrow := bar.shortcutColumns(shortcuts, len("<x> act")); strings.Count(narrow[0], "<x>") != 1 {
		t.Errorf("narrow first row = %q, want one column", narrow[0])
	}
}

func TestColumnWidth(t *testing.T) {
	if got := ColumnWidth([]string{"a", "abc", ""}); got != 3 {
		t.Errorf("got %d", got)
	}
}
