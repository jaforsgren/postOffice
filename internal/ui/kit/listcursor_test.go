package kit

import "testing"

func TestListCursor_ScrollsToKeepTheIndexVisible(t *testing.T) {
	c := NewListCursor()
	c.SetVisibleRows(5)
	const count = 20
	for range 7 {
		c.MoveDown(count)
	}
	if c.Index() != 7 {
		t.Fatalf("index = %d", c.Index())
	}
	if start, end := c.VisibleRange(count); start != 3 || end != 8 {
		t.Errorf("range = [%d, %d), want [3, 8)", start, end)
	}
	for range 10 {
		c.MoveUp()
	}
	if start, _ := c.VisibleRange(count); c.Index() != 0 || start != 0 {
		t.Errorf("index = %d, start = %d", c.Index(), start)
	}
}

func TestListCursor_StopsAtTheEnds(t *testing.T) {
	c := NewListCursor()
	c.MoveUp()
	c.MoveDown(1)
	if c.Index() != 0 {
		t.Errorf("index = %d", c.Index())
	}
}

func TestListCursor_KeepsAMinimumOfVisibleRows(t *testing.T) {
	c := NewListCursor()
	c.SetVisibleRows(1)
	if c.VisibleRows() != MinVisibleListRows {
		t.Errorf("visible rows = %d", c.VisibleRows())
	}
}

func TestListCursor_HalfPagesTopAndBottom(t *testing.T) {
	c := NewListCursor()
	c.SetVisibleRows(10)
	const count = 30
	c.HalfPageDown(count)
	if c.Index() != 5 {
		t.Errorf("after ctrl+d index = %d, want 5", c.Index())
	}
	c.HalfPageUp(count)
	c.HalfPageUp(count)
	if c.Index() != 0 {
		t.Errorf("after ctrl+u index = %d, want 0", c.Index())
	}
	c.Bottom(count)
	if start, end := c.VisibleRange(count); c.Index() != count-1 || end != count || start != count-10 {
		t.Errorf("bottom: index = %d, range = [%d, %d)", c.Index(), start, end)
	}
	c.Top()
	if c.Index() != 0 {
		t.Errorf("top: index = %d", c.Index())
	}
}

func TestListCursor_ClampAfterTheListShrinks(t *testing.T) {
	c := NewListCursor()
	c.SetIndex(10, 20)
	c.Clamp(4)
	if c.Index() != 3 {
		t.Errorf("index = %d, want 3", c.Index())
	}
	c.Clamp(0)
	if c.Index() != 0 {
		t.Errorf("empty list index = %d", c.Index())
	}
}

func TestListCursor_UnselectedKeepsTheScrollPosition(t *testing.T) {
	c := NewListCursor()
	c.SetVisibleRows(3)
	c.SetIndex(8, 10)
	unselected := c.Unselected()
	if unselected.Index() != noSelection {
		t.Errorf("index = %d", unselected.Index())
	}
	start, end := unselected.VisibleRange(10)
	wantStart, wantEnd := c.VisibleRange(10)
	if start != wantStart || end != wantEnd {
		t.Errorf("range = [%d, %d), want [%d, %d)", start, end, wantStart, wantEnd)
	}
}
