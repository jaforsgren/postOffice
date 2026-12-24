// Kit file: keep in sync with LGTMFaster/internal/ui/kit/refresh_test.go.

package kit

import (
	"testing"
	"time"
)

func TestAutoRefreshTickCarriesItsGeneration(t *testing.T) {
	msg := AutoRefreshTick(7, time.Millisecond)()

	tick, ok := msg.(AutoRefreshTickMsg)
	if !ok || tick.Generation != 7 {
		t.Errorf("AutoRefreshTick() = %#v, want generation 7", msg)
	}
}

func TestAutoRefreshIndicator(t *testing.T) {
	if got := AutoRefreshState(true, 30*time.Second); got != "ON every 30s" {
		t.Errorf("AutoRefreshState(on) = %q", got)
	}
	if got := AutoRefreshState(false, 30*time.Second); got != "OFF" {
		t.Errorf("AutoRefreshState(off) = %q", got)
	}
	if AutoRefreshIcon(true) != AutoRefreshOnIcon || AutoRefreshIcon(false) != AutoRefreshOffIcon {
		t.Error("AutoRefreshIcon picked the wrong icon")
	}
}
