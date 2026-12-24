package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var testColumns = []ListColumn{{Title: "Name", Width: 6}, {Title: "Status", Width: 8}}

func testRows(count int) func(int) ListRow {
	return func(i int) ListRow {
		return ListRow{Icon: RenderListIcon("●", nil), Values: []string{"row", "a very long status", "extra"}, DividerAbove: i == 2}
	}
}

func TestListStyles_RenderRowsMarksTheSelectionAndScrolls(t *testing.T) {
	cursor := NewListCursor()
	cursor.SetVisibleRows(3)
	cursor.MoveDown(10)

	lines := strings.Split(strings.TrimRight(ListStyles{}.RenderRows(testColumns, 10, cursor, testRows(10)), "\n"), "\n")
	// header, rows 0-1, the divider above row 2, row 2, scroll info
	if len(lines) != 6 {
		t.Fatalf("got %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	if !strings.HasPrefix(lines[2], SelectedRowMarker) {
		t.Errorf("selected row = %q", lines[2])
	}
	if !strings.Contains(lines[3], ListDividerGlyph) {
		t.Errorf("divider row = %q", lines[3])
	}
	if lines[5] != "[1-3 of 10]" {
		t.Errorf("scroll info = %q", lines[5])
	}
	if w := ansi.StringWidth(lines[1]); w != ListRowWidth(testColumns) {
		t.Errorf("row width = %d, want %d", w, ListRowWidth(testColumns))
	}
}

func TestListStyles_RenderTitleIsABreadcrumb(t *testing.T) {
	if got := (ListStyles{}).RenderTitle("Pipelines", "deploy"); got != "/ Pipelines / deploy" {
		t.Errorf("title = %q", got)
	}
}

func TestListStyles_RenderDetailLabelPads(t *testing.T) {
	if got := (ListStyles{}).RenderDetailLabel("Repo", 8); got != "Repo:   " {
		t.Errorf("label = %q", got)
	}
}

func TestFlexColumnWidth(t *testing.T) {
	if got := FlexColumnWidth(100, 40, 10); got != 100-40-rowChrome {
		t.Errorf("got %d", got)
	}
	if got := FlexColumnWidth(20, 40, 10); got != 10 {
		t.Errorf("narrow got %d", got)
	}
}
