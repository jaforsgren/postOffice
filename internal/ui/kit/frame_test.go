package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestRenderPane_IsExactlyItsOuterSize(t *testing.T) {
	const innerWidth, innerHeight = 20, 5
	content := strings.Repeat(strings.Repeat("x", 50)+"\n", 20)
	pane := RenderPane(content, innerWidth, innerHeight, nil)
	if got := lipgloss.Width(pane); got != OuterSize(innerWidth, PaneHorizontalPadding) {
		t.Errorf("width = %d", got)
	}
	if got := lipgloss.Height(pane); got != OuterSize(innerHeight, PaneVerticalPadding) {
		t.Errorf("height = %d", got)
	}
}

func TestPaneContentSize_IsTheInverseOfOuterSize(t *testing.T) {
	width, height := PaneContentSize(OuterSize(30, PaneHorizontalPadding), OuterSize(10, PaneVerticalPadding))
	if width != 30 || height != 10 {
		t.Errorf("got %dx%d", width, height)
	}
	if width, height := PaneContentSize(1, 1); width != MinPaneSize || height != MinPaneSize {
		t.Errorf("tiny pane %dx%d", width, height)
	}
}
