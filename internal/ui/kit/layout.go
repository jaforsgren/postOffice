// Kit file: keep in sync with LGTMFaster/internal/ui/kit/layout.go.

package kit

// The screen is a vertical stack: top bar (hidden with T), content, command bar, status bar. The
// bars below the content always keep their rows, so the layout never jumps.
const (
	// CommandBarHeight is reserved even while the command bar is inactive.
	CommandBarHeight = 1
	// StatusBarHeight is the message row and the help row.
	StatusBarHeight  = 2
	MinContentHeight = 1
)

// ContentHeight is the rows left between the top bar and the command and status bars; pass 0 for
// a hidden top bar.
func ContentHeight(termHeight, topBarHeight int) int {
	return max(termHeight-topBarHeight-CommandBarHeight-StatusBarHeight, MinContentHeight)
}
