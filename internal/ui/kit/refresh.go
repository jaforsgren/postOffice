// Kit file: keep in sync with LGTMFaster/internal/ui/kit/refresh.go.

package kit

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// The top-bar auto-refresh indicator: icon, label and state, e.g. "🔄 Auto-refresh: ON every 30s".
const (
	AutoRefreshLabel     = "Auto-refresh"
	AutoRefreshOnIcon    = "🔄"
	AutoRefreshOffIcon   = "⏸️"
	autoRefreshOffState  = "OFF"
	autoRefreshOnPattern = "ON every %s"
)

// AutoRefreshTickMsg is one tick of an auto-refresh loop. Generation is the loop's generation when
// the tick was scheduled: a tick from a loop that was toggled off or restarted carries an older
// one and is dropped, instead of running a second loop beside the new one.
type AutoRefreshTickMsg struct {
	Generation int
}

// AutoRefreshTick schedules the next tick of the loop with generation after interval.
func AutoRefreshTick(generation int, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(time.Time) tea.Msg {
		return AutoRefreshTickMsg{Generation: generation}
	})
}

// AutoRefreshIcon is the indicator's icon for the auto-refresh state.
func AutoRefreshIcon(enabled bool) string {
	if enabled {
		return AutoRefreshOnIcon
	}
	return AutoRefreshOffIcon
}

// AutoRefreshState is the indicator's value: "ON every 30s" or "OFF".
func AutoRefreshState(enabled bool, interval time.Duration) string {
	if !enabled {
		return autoRefreshOffState
	}
	return fmt.Sprintf(autoRefreshOnPattern, interval)
}
