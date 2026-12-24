// Kit file: keep in sync with LGTMFaster/internal/ui/kit/splitpane.go.

package kit

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	// SplitListWidthPercent is the list's share of the width while the detail panes are open.
	SplitListWidthPercent = 40
	percentScale          = 100
	detailPaneTitleRows   = 2
	splitFocusList        = 0
	hiddenLinesFormat     = "… %d more"
)

// SplitStyles colour a split view: the list's border, the detail panes' border and the focused
// pane's border, the pane titles and the muted "more" row.
type SplitStyles struct {
	ListBorder   lipgloss.TerminalColor
	DetailBorder lipgloss.TerminalColor
	FocusBorder  lipgloss.TerminalColor
	Title        lipgloss.Style
	Muted        lipgloss.Style
}

// DetailPane is one of the stacked right-hand panes of a split view. A FitContent pane is only as
// tall as its lines need, up to an even share, leaving the rest to the other panes.
type DetailPane struct {
	Title      string
	Lines      []string
	FitContent bool
}

// SplitView renders a list next to stacked detail panes; tab toggles them. Focus moves right from
// the list into the panes, so a long pane can be scrolled without moving the list cursor. The zero
// value is a closed split.
type SplitView struct {
	open   bool
	focus  int
	scroll map[int]int
}

type splitLayout struct {
	listWidth     int
	listHeight    int
	detailWidth   int
	detailHeights []int
}

// newSplitLayout divides the area so that the framed panes together take exactly the outer size
// of one pane of innerWidth x innerHeight.
func newSplitLayout(innerWidth, innerHeight int, panes []DetailPane) splitLayout {
	listWidth, detailWidth := SplitWidths(innerWidth)
	return splitLayout{
		listWidth:     listWidth,
		listHeight:    innerHeight,
		detailWidth:   detailWidth,
		detailHeights: detailHeights(OuterSize(innerHeight, PaneVerticalPadding), panes),
	}
}

// SplitWidths are the inner widths of the list and the detail panes of a split innerWidth wide.
func SplitWidths(innerWidth int) (int, int) {
	outerWidth := OuterSize(innerWidth, PaneHorizontalPadding)
	listOuterWidth := outerWidth * SplitListWidthPercent / percentScale
	return InnerSize(listOuterWidth, PaneHorizontalPadding), InnerSize(outerWidth-listOuterWidth, PaneHorizontalPadding)
}

func detailHeights(outerHeight int, panes []DetailPane) []int {
	if len(panes) == 0 {
		return nil
	}
	evenShare := outerHeight / len(panes)
	outerHeights := make([]int, len(panes))
	remaining := outerHeight
	flexible := 0
	for i, pane := range panes {
		if !pane.FitContent {
			flexible++
			continue
		}
		needed := OuterSize(len(pane.Lines)+detailPaneTitleRows, PaneVerticalPadding)
		outerHeights[i] = min(needed, evenShare)
		remaining -= outerHeights[i]
	}

	// The last flexible pane takes the rounding remainder, so the column is exactly outerHeight.
	for i, pane := range panes {
		if pane.FitContent {
			continue
		}
		share := remaining / flexible
		if flexible == 1 {
			share = remaining
		}
		outerHeights[i] = share
		remaining -= share
		flexible--
	}
	if remaining > 0 {
		outerHeights[len(outerHeights)-1] += remaining
	}

	heights := make([]int, len(panes))
	for i, height := range outerHeights {
		heights[i] = InnerSize(height, PaneVerticalPadding)
	}
	return heights
}

func (s *SplitView) Toggle() {
	s.open = !s.open
	s.focus = splitFocusList
	s.ResetScroll()
}

func (s *SplitView) Close() {
	if s.open {
		s.Toggle()
	}
}

func (s *SplitView) IsOpen() bool {
	return s.open
}

func (s *SplitView) IsDetailFocused() bool {
	return s.open && s.focus != splitFocusList
}

// FocusNext moves focus one pane to the right, stopping at the last pane.
func (s *SplitView) FocusNext(paneCount int) {
	if s.open && s.focus < paneCount {
		s.focus++
	}
}

// FocusPrev moves focus one pane to the left, stopping at the list.
func (s *SplitView) FocusPrev() {
	if s.IsDetailFocused() {
		s.focus--
	}
}

func (s *SplitView) ResetScroll() {
	s.scroll = make(map[int]int)
}

// ListWidth is the inner width available to the list, whether or not the panes are open.
func (s *SplitView) ListWidth(innerWidth int) int {
	if !s.open {
		return innerWidth
	}
	listWidth, _ := SplitWidths(innerWidth)
	return listWidth
}

// ScrollFocused scrolls the focused pane by delta lines, within its content.
func (s *SplitView) ScrollFocused(panes []DetailPane, delta, innerWidth, innerHeight int) {
	if !s.IsDetailFocused() || s.focus > len(panes) {
		return
	}
	layout := newSplitLayout(innerWidth, innerHeight, panes)
	index := s.focus - 1
	maxScroll := max(len(panes[index].Lines)-paneBodyRows(layout.detailHeights[index]), 0)
	if s.scroll == nil {
		s.ResetScroll()
	}
	s.scroll[index] = min(max(s.scroll[index]+delta, 0), maxScroll)
}

// Render frames list alone while the panes are closed, else the list beside the stacked panes, in
// the same outer size.
func (s *SplitView) Render(styles SplitStyles, list string, panes []DetailPane, innerWidth, innerHeight int) string {
	if !s.open {
		return RenderPane(list, innerWidth, innerHeight, styles.ListBorder)
	}

	layout := newSplitLayout(innerWidth, innerHeight, panes)
	rendered := make([]string, len(panes))
	for i, pane := range panes {
		borderColor := styles.DetailBorder
		if s.focus == i+1 {
			borderColor = styles.FocusBorder
		}
		content := renderDetailPaneContent(styles, pane, s.scroll[i], layout.detailWidth, layout.detailHeights[i])
		rendered[i] = RenderPane(content, layout.detailWidth, layout.detailHeights[i], borderColor)
	}

	listPane := RenderPane(list, layout.listWidth, layout.listHeight, styles.ListBorder)
	return lipgloss.JoinHorizontal(lipgloss.Top, listPane, lipgloss.JoinVertical(lipgloss.Left, rendered...))
}

func paneBodyRows(innerHeight int) int {
	return max(innerHeight-detailPaneTitleRows, MinPaneSize)
}

// renderDetailPaneContent shows the pane from scroll on, replacing the last row with a count of the
// rows below it, so a cut-off pane is never mistaken for a complete one.
func renderDetailPaneContent(styles SplitStyles, pane DetailPane, scroll, width, innerHeight int) string {
	rows := paneBodyRows(innerHeight)
	scroll = min(scroll, max(len(pane.Lines)-rows, 0))
	visible := pane.Lines[scroll:]
	if len(visible) > rows {
		hidden := len(visible) - rows + 1
		visible = append(visible[:rows-1:rows-1], styles.Muted.Render(fmt.Sprintf(hiddenLinesFormat, hidden)))
	}

	lines := make([]string, 0, len(visible)+detailPaneTitleRows)
	lines = append(lines, styles.Title.Render(TruncateEnd(pane.Title, width)), "")
	lines = append(lines, visible...)
	return strings.Join(lines, "\n")
}
