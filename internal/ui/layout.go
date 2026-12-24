package ui

import "github.com/jaforsgren/postOffice/internal/ui/kit"

// The layout constants every view's height derives from; see kit.ContentHeight.
const (
	commandBarHeight = kit.CommandBarHeight
	statusBarHeight  = kit.StatusBarHeight
	minContentHeight = kit.MinContentHeight
)

// contentHeight is the rows between the top bar and the command and status bars.
func (m Model) contentHeight() int {
	return kit.ContentHeight(m.height, m.renderedTopBarHeight())
}

// paneHeight is the lipgloss Height of a bordered content window: lipgloss Height excludes the
// border.
func (m Model) paneHeight() int {
	return m.contentHeight() - paneBorderSize
}

const (
	windowWidthInset      = 4
	paneBorderSize        = kit.PaneBorderSize
	paneVerticalPadding   = kit.PaneVerticalPadding
	paneHorizontalPadding = kit.PaneHorizontalPadding
	splitListWidthPercent = 40
	percentScale          = 100
	minPaneSize           = kit.MinPaneSize
)

// requestSplitLayout holds lipgloss Width/Height values for the panes of the
// requests split view. Like lipgloss, they include padding but not the border.
type requestSplitLayout struct {
	listWidth      int
	listHeight     int
	rightWidth     int
	infoHeight     int
	responseHeight int
}

// calculateRequestSplitLayout divides the single-pane main window so that the
// bordered panes together occupy exactly the same outer size.
func (m Model) calculateRequestSplitLayout() requestSplitLayout {
	outerWidth := m.width - windowWidthInset + paneBorderSize
	listOuterWidth := outerWidth * splitListWidthPercent / percentScale
	rightOuterWidth := outerWidth - listOuterWidth

	outerHeight := m.contentHeight()
	infoOuterHeight := outerHeight / 2
	responseOuterHeight := outerHeight - infoOuterHeight

	return requestSplitLayout{
		listWidth:      max(listOuterWidth-paneBorderSize, minPaneSize),
		listHeight:     max(m.paneHeight(), minPaneSize),
		rightWidth:     max(rightOuterWidth-paneBorderSize, minPaneSize),
		infoHeight:     max(infoOuterHeight-paneBorderSize, minPaneSize),
		responseHeight: max(responseOuterHeight-paneBorderSize, minPaneSize),
	}
}

func paneInnerWidth(width int) int {
	return max(width-2*paneHorizontalPadding, minPaneSize)
}

func paneInnerHeight(height int) int {
	return max(height-2*paneVerticalPadding, minPaneSize)
}

// mainWindowRows is how many content rows fit inside the bordered, padded
// main window.
func (m Model) mainWindowRows() int {
	return max(m.paneHeight()-2*paneVerticalPadding, minPaneSize)
}
