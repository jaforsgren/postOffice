// Kit file: keep in sync with LGTMFaster/internal/ui/kit/listcursor.go.

package kit

const (
	// MinVisibleListRows keeps a list usable in a tiny window.
	MinVisibleListRows = 3
	noSelection        = -1
)

// ListCursor is the selected index of a list and the window of rows scrolled into view.
type ListCursor struct {
	index       int
	offset      int
	visibleRows int
}

func NewListCursor() ListCursor {
	return ListCursor{visibleRows: MinVisibleListRows}
}

func (c *ListCursor) SetVisibleRows(rows int) {
	c.visibleRows = max(MinVisibleListRows, rows)
	c.scrollToIndex()
}

func (c *ListCursor) VisibleRows() int {
	return c.visibleRows
}

func (c *ListCursor) Index() int {
	return c.index
}

func (c *ListCursor) MoveUp() {
	if c.index > 0 {
		c.index--
		c.scrollToIndex()
	}
}

func (c *ListCursor) MoveDown(count int) {
	if c.index < count-1 {
		c.index++
		c.scrollToIndex()
	}
}

// HalfPageUp moves up half the visible rows, like vim's ctrl+u.
func (c *ListCursor) HalfPageUp(count int) {
	c.SetIndex(c.index-c.halfPage(), count)
}

// HalfPageDown moves down half the visible rows, like vim's ctrl+d.
func (c *ListCursor) HalfPageDown(count int) {
	c.SetIndex(c.index+c.halfPage(), count)
}

// Top selects the first row, like vim's gg.
func (c *ListCursor) Top() {
	c.Reset()
}

// Bottom selects the last row, like vim's G.
func (c *ListCursor) Bottom(count int) {
	c.SetIndex(count-1, count)
}

// Unselected is a copy at the same scroll position that marks no row, for an unfocused pane.
func (c ListCursor) Unselected() ListCursor {
	c.index = noSelection
	return c
}

func (c *ListCursor) Reset() {
	c.index = 0
	c.offset = 0
}

func (c *ListCursor) SetIndex(index, count int) {
	c.index = index
	c.Clamp(count)
}

// Clamp keeps the cursor on one of count rows after the list changed.
func (c *ListCursor) Clamp(count int) {
	if c.index >= count {
		c.index = count - 1
	}
	if c.index < 0 {
		c.index = 0
	}
	c.offset = min(c.offset, max(0, count-c.visibleRows))
	c.scrollToIndex()
}

// VisibleRange returns the half-open [start, end) window of row indices to render.
func (c *ListCursor) VisibleRange(count int) (int, int) {
	start := min(c.offset, max(0, count-1))
	end := min(start+c.visibleRows, count)
	return start, end
}

func (c *ListCursor) halfPage() int {
	return max(c.visibleRows/2, 1)
}

func (c *ListCursor) scrollToIndex() {
	if c.index < c.offset {
		c.offset = c.index
	}
	if c.index >= c.offset+c.visibleRows {
		c.offset = c.index - c.visibleRows + 1
	}
}
