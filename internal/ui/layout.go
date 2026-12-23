package ui

// The screen is a top bar (topBarHeight, none while hidden), the content, a command bar and a
// two-row status bar (message and navigation help), each with a fixed height.
const (
	commandBarHeight = 1
	statusBarHeight  = 2
	// minContentHeight keeps a bordered window drawable on a tiny terminal.
	minContentHeight = paneBorderSize + minPaneSize
)

// contentHeight is the rows between the top bar and the command bar.
func (m Model) contentHeight() int {
	return max(m.height-m.renderedTopBarHeight()-commandBarHeight-statusBarHeight, minContentHeight)
}

// paneHeight is the lipgloss Height of a bordered content window: lipgloss Height excludes the
// border.
func (m Model) paneHeight() int {
	return m.contentHeight() - paneBorderSize
}

const (
	windowWidthInset      = 4
	paneBorderSize        = 2
	paneVerticalPadding   = 1
	paneHorizontalPadding = 2
	splitListWidthPercent = 40
	percentScale          = 100
	minPaneSize           = 1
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
