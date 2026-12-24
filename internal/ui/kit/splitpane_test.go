package kit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

const (
	splitTestWidth  = 140
	splitTestHeight = 30
)

func testDetailLines(count int) []string {
	lines := make([]string, count)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i)
	}
	return lines
}

func TestSplitView_RendersAtTheSizeOfOnePane(t *testing.T) {
	split := SplitView{}
	panes := []DetailPane{
		{Title: "Info", Lines: testDetailLines(4), FitContent: true},
		{Title: "Description", Lines: testDetailLines(200)},
	}
	closed := split.Render(SplitStyles{}, "list", panes, splitTestWidth, splitTestHeight)

	split.Toggle()
	open := split.Render(SplitStyles{}, "list", panes, splitTestWidth, splitTestHeight)

	if lipgloss.Height(open) != lipgloss.Height(closed) || lipgloss.Width(open) != lipgloss.Width(closed) {
		t.Errorf("expected the split to match the single pane, got %dx%d vs %dx%d",
			lipgloss.Width(open), lipgloss.Height(open), lipgloss.Width(closed), lipgloss.Height(closed))
	}
}

func TestDetailHeights_FitContentPaneTakesOnlyWhatItNeeds(t *testing.T) {
	outerHeight := 40
	panes := []DetailPane{
		{Lines: testDetailLines(3), FitContent: true},
		{Lines: testDetailLines(100)},
	}

	heights := detailHeights(outerHeight, panes)

	if heights[0] != len(panes[0].Lines)+detailPaneTitleRows {
		t.Errorf("expected the fitted pane to hold exactly its lines and title, got %d", heights[0])
	}
	total := 0
	for _, height := range heights {
		total += OuterSize(height, PaneVerticalPadding)
	}
	if total != outerHeight {
		t.Errorf("expected the panes to fill %d rows, got %d", outerHeight, total)
	}
}

func TestDetailHeights_FitContentPaneIsCappedAtAnEvenShare(t *testing.T) {
	outerHeight := 30
	panes := []DetailPane{
		{Lines: testDetailLines(100), FitContent: true},
		{Lines: testDetailLines(100)},
	}

	heights := detailHeights(outerHeight, panes)

	if heights[0] != InnerSize(outerHeight/len(panes), PaneVerticalPadding) {
		t.Errorf("expected the fitted pane to be capped at an even share, got %d", heights[0])
	}
}

func TestSplitView_FocusAndScroll(t *testing.T) {
	split := SplitView{}
	panes := []DetailPane{{Title: "Description", Lines: testDetailLines(200)}}

	split.FocusNext(len(panes))
	if split.IsDetailFocused() {
		t.Fatal("expected a closed split not to take focus")
	}

	split.Toggle()
	split.FocusNext(len(panes))
	split.FocusNext(len(panes))
	if split.focus != len(panes) {
		t.Fatalf("expected focus to stop at the last pane, got %d", split.focus)
	}

	split.ScrollFocused(panes, -1, splitTestWidth, splitTestHeight)
	if split.scroll[0] != 0 {
		t.Errorf("expected scrolling to stop at the top, got %d", split.scroll[0])
	}
	split.ScrollFocused(panes, 1000, splitTestWidth, splitTestHeight)
	view := split.Render(SplitStyles{}, "list", panes, splitTestWidth, splitTestHeight)
	if !strings.Contains(view, "line 199") {
		t.Error("expected scrolling to the end to show the last line")
	}

	split.FocusPrev()
	split.FocusPrev()
	if split.IsDetailFocused() {
		t.Error("expected focus to return to the list")
	}
}

func TestSplitView_ListWidth(t *testing.T) {
	split := SplitView{}
	if got := split.ListWidth(splitTestWidth); got != splitTestWidth {
		t.Errorf("closed list width = %d", got)
	}
	split.Toggle()
	if listWidth, _ := SplitWidths(splitTestWidth); split.ListWidth(splitTestWidth) != listWidth {
		t.Errorf("open list width = %d, want %d", split.ListWidth(splitTestWidth), listWidth)
	}
}

func TestRenderDetailPaneContent_SummarisesHiddenLines(t *testing.T) {
	content := renderDetailPaneContent(SplitStyles{}, DetailPane{Title: "T", Lines: testDetailLines(10)}, 0, splitTestWidth, 6)

	if !strings.Contains(content, "… 7 more") {
		t.Errorf("expected a count of the hidden lines, got %q", content)
	}
}
