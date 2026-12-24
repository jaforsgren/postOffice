package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	testSectionRows     = 4
	testMaxShortcutRows = 6
)

func testTopBar() TopBar {
	return TopBar{Title: "App", SectionRows: testSectionRows}
}

func testShortcuts(count int, description string) []Shortcut {
	shortcuts := make([]Shortcut, count)
	for i := range shortcuts {
		shortcuts[i] = Shortcut{Key: "x", Description: description}
	}
	return shortcuts
}

func TestTopBar_HasItsHeightAndWidthWhateverTheContent(t *testing.T) {
	long := []string{"1", "2", "3", "4", "5", "6", strings.Repeat("wide ", 50)}
	sections := []TopBarSection{{Heading: "CONTEXT", Lines: long}}
	shortcuts := testShortcuts(20, "does something")
	for _, bar := range []TopBar{testTopBar(), {Title: "App", SectionRows: testSectionRows, MaxShortcutRows: testMaxShortcutRows}} {
		for _, width := range []int{40, 120} {
			view := bar.Render(width, sections, shortcuts)
			if got, want := lipgloss.Height(view), bar.Height(width, sections, shortcuts); got != want {
				t.Errorf("width %d, max rows %d: height = %d, want %d", width, bar.MaxShortcutRows, got, want)
			}
			for _, line := range strings.Split(view, "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("width %d: line is %d wide", width, w)
				}
			}
		}
	}
}

func TestTopBar_JoinSectionsPutsARuleBetweenPaddedColumns(t *testing.T) {
	joined := testTopBar().joinSections([][]string{{"A", "long cell"}, {"B"}}, testSectionRows)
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
	formatted := bar.formatShortcuts(testShortcuts(testSectionRows+1, "act"))
	rows := bar.shortcutColumns(formatted, testSectionRows, 100)
	if len(rows) != testSectionRows {
		t.Fatalf("rows = %d", len(rows))
	}
	if !strings.Contains(rows[0], "<x> act") || strings.Count(rows[0], "<x>") != 2 {
		t.Errorf("first row = %q, want two columns", rows[0])
	}
	if narrow := bar.shortcutColumns(formatted, testSectionRows, len("<x> act")); strings.Count(narrow[0], "<x>") != 1 {
		t.Errorf("narrow first row = %q, want one column", narrow[0])
	}
}

func TestTopBar_TruncatesAFirstColumnTooWideToFit(t *testing.T) {
	bar := testTopBar()
	formatted := bar.formatShortcuts(testShortcuts(1, strings.Repeat("long ", 20)))
	const width = 20
	rows := bar.shortcutColumns(formatted, testSectionRows, width)
	if len(rows) != 1 || !strings.HasPrefix(rows[0], "<x> long") || !strings.HasSuffix(rows[0], truncatedShortcut) {
		t.Fatalf("rows = %q, want the shortcut truncated", rows)
	}
	if w := ansi.StringWidth(rows[0]); w > width {
		t.Errorf("truncated shortcut is %d wide, want at most %d", w, width)
	}
}

func TestTopBar_GrowsTallerUntilTheShortcutsFit(t *testing.T) {
	bar := TopBar{Title: "App", SectionRows: testSectionRows, MaxShortcutRows: testMaxShortcutRows}
	shortcuts := testShortcuts(testSectionRows+1, "act")
	oneColumn := len("<x> act")

	if got := bar.Height(oneColumn+2*topBarPaddingCols, nil, shortcuts); got != TopBarChromeRows+testSectionRows+1 {
		t.Errorf("height = %d, want one more row so a single column holds every shortcut", got)
	}
	if got := bar.Height(100, nil, shortcuts); got != TopBarChromeRows+testSectionRows {
		t.Errorf("height = %d, want no growth while the columns fit side by side", got)
	}
	many := testShortcuts(testMaxShortcutRows*3, "act")
	if got := bar.Height(oneColumn+2*topBarPaddingCols, nil, many); got != TopBarChromeRows+testMaxShortcutRows {
		t.Errorf("height = %d, want growth capped at MaxShortcutRows", got)
	}
	if got := testTopBar().Height(oneColumn+2*topBarPaddingCols, nil, shortcuts); got != TopBarChromeRows+testSectionRows {
		t.Errorf("height = %d, want no growth without MaxShortcutRows", got)
	}
}

func TestColumnWidth(t *testing.T) {
	if got := ColumnWidth([]string{"a", "abc", ""}); got != 3 {
		t.Errorf("got %d", got)
	}
}
