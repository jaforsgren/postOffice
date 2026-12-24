// Kit file: keep in sync with LGTMFaster/internal/ui/kit/statusbar.go.

package kit

import "github.com/charmbracelet/lipgloss"

const statusBarPaddingCols = 2

// StatusBarStyles colour the status bar; Bar's horizontal padding is set by the bar itself.
type StatusBarStyles struct {
	Bar     lipgloss.Style
	Message lipgloss.Style
	Error   lipgloss.Style
	Help    lipgloss.Style
}

// StatusBar is the message row over the help row, StatusBarHeight rows in all.
type StatusBar struct {
	styles  StatusBarStyles
	width   int
	message string
	isError bool
	// generation counts the messages shown, so a clear scheduled for an older one leaves a newer
	// one alone. It lives here, not on the app's model, because the bar is shared by every copy of
	// a value-type model.
	generation int
}

func NewStatusBar(styles StatusBarStyles) *StatusBar {
	return &StatusBar{styles: styles}
}

func (b *StatusBar) SetWidth(width int) {
	b.width = width
}

func (b *StatusBar) SetMessage(message string, isError bool) {
	b.message = message
	b.isError = isError
	b.generation++
}

func (b *StatusBar) ClearMessage() {
	b.SetMessage("", false)
}

// Generation identifies the message shown now.
func (b *StatusBar) Generation() int {
	return b.generation
}

// ClearIfCurrent clears the message unless another replaced it since generation was read.
func (b *StatusBar) ClearIfCurrent(generation int) {
	if generation == b.generation {
		b.ClearMessage()
	}
}

func (b *StatusBar) Message() string {
	return b.message
}

func (b *StatusBar) IsError() bool {
	return b.isError
}

// View renders the message over help in exactly StatusBarHeight rows; both are truncated, because
// wrapping would push the layout past the terminal.
func (b *StatusBar) View(help string) string {
	maxWidth := max(b.width-statusBarPaddingCols, 0)
	messageStyle := b.styles.Message
	if b.isError {
		messageStyle = b.styles.Error
	}
	message := messageStyle.Render(TruncateEnd(b.message, maxWidth))
	hints := b.styles.Help.Render(TruncateEnd(help, maxWidth))
	return b.styles.Bar.Padding(0, statusBarPaddingCols/2).Width(b.width).Render(message + "\n" + hints)
}
