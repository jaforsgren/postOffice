package kit

import "testing"

func TestContentHeight(t *testing.T) {
	const topBar = 11
	if got := ContentHeight(40, topBar); got != 40-topBar-CommandBarHeight-StatusBarHeight {
		t.Errorf("with top bar = %d", got)
	}
	if got := ContentHeight(40, 0); got != 40-CommandBarHeight-StatusBarHeight {
		t.Errorf("hidden top bar = %d", got)
	}
	if got := ContentHeight(5, topBar); got != MinContentHeight {
		t.Errorf("tiny terminal = %d, want %d", got, MinContentHeight)
	}
}
