// Kit file: keep in sync with LGTMFaster/internal/ui/kit/logview.go.

package kit

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	logTimestampFormat = "15:04:05.000"
	logViewTitleFormat = "Session Logs (%d entries)"
	logViewEmpty       = "No logs yet"
	logViewHelp        = "j/k: scroll | ctrl+u/ctrl+d: half page | pgup/pgdn: page | gg/G: top/bottom | esc/q: close"
	logViewScrollFmt   = " | %d-%d of %d"
	// logViewChromeRows is the box's border (2) and padding (2), the padded title with the blank row
	// under it (4), the blank row under the lines (1) and the help (1).
	logViewChromeRows = 10
	logViewBoxInset   = 4
	logViewPaddingRow = 1
	logViewPaddingCol = 2
	logViewTitlePad   = 1
)

// LogLine is one session log entry as the log view shows it; Error lines get the error style.
type LogLine struct {
	Timestamp time.Time
	Message   string
	Error     bool
}

// LogViewStyles colour the log view; Box gets its border and padding from the view.
type LogViewStyles struct {
	Box   lipgloss.Style
	Title lipgloss.Style
	Empty lipgloss.Style
	Line  lipgloss.Style
	Error lipgloss.Style
	Help  lipgloss.Style
}

// LogView is the :logs overlay: the session log, newest at the bottom, scrolled with vim keys.
type LogView struct {
	styles   LogViewStyles
	width    int
	height   int
	offset   int
	active   bool
	pendingG bool
	lines    []LogLine
}

func NewLogView(styles LogViewStyles) *LogView {
	return &LogView{styles: styles}
}

func (v *LogView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

// Activate shows lines scrolled to the newest.
func (v *LogView) Activate(lines []LogLine) {
	v.active = true
	v.pendingG = false
	v.lines = lines
	v.offset = v.maxOffset()
}

func (v *LogView) Deactivate() {
	v.active = false
	v.offset = 0
}

func (v *LogView) IsActive() bool {
	return v.active
}

func (v *LogView) visibleLines() int {
	return max(v.height-logViewChromeRows, MinPaneSize)
}

func (v *LogView) maxOffset() int {
	return max(len(v.lines)-v.visibleLines(), 0)
}

func (v *LogView) scrollBy(delta int) {
	v.offset = min(max(v.offset+delta, 0), v.maxOffset())
}

func (v *LogView) Update(msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyMsg)
	if !v.active || !ok {
		return nil
	}
	pendingG := v.pendingG
	v.pendingG = false
	switch key.String() {
	case "up", "k":
		v.scrollBy(-1)
	case "down", "j":
		v.scrollBy(1)
	case "ctrl+u":
		v.scrollBy(-v.visibleLines() / 2)
	case "ctrl+d":
		v.scrollBy(v.visibleLines() / 2)
	case "pgup":
		v.scrollBy(-v.visibleLines())
	case "pgdown":
		v.scrollBy(v.visibleLines())
	case "g":
		if pendingG {
			v.offset = 0
		} else {
			v.pendingG = true
		}
	case "home":
		v.offset = 0
	case "G", "end":
		v.offset = v.maxOffset()
	}
	return nil
}

func (v *LogView) View() string {
	if !v.active {
		return ""
	}
	var b strings.Builder
	b.WriteString(v.styles.Title.Padding(logViewTitlePad, 0).Render(fmt.Sprintf(logViewTitleFormat, len(v.lines))))
	b.WriteString("\n\n")

	if len(v.lines) == 0 {
		b.WriteString(v.styles.Empty.Render(logViewEmpty))
	}
	textWidth := v.textWidth()
	end := min(v.offset+v.visibleLines(), len(v.lines))
	for _, line := range v.lines[v.offset:end] {
		style := v.styles.Line
		if line.Error {
			style = v.styles.Error
		}
		row := fmt.Sprintf("[%s] %s", line.Timestamp.Format(logTimestampFormat), line.Message)
		b.WriteString(style.Render(TruncateEnd(row, textWidth)))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	help := logViewHelp
	if len(v.lines) > v.visibleLines() {
		help += fmt.Sprintf(logViewScrollFmt, v.offset+1, end, len(v.lines))
	}
	b.WriteString(v.styles.Help.Render(TruncateEnd(help, textWidth)))

	return v.styles.Box.
		Border(lipgloss.RoundedBorder()).
		Padding(logViewPaddingRow, logViewPaddingCol).
		Width(v.boxWidth()).
		Render(b.String())
}

// boxWidth is the box's width inside its border; lipgloss counts the padding in it.
func (v *LogView) boxWidth() int {
	return max(v.width-logViewBoxInset, MinPaneSize)
}

// textWidth is what a row may take inside the padding. Rows are cut to it, because the box would
// otherwise wrap them onto extra rows and grow past its height.
func (v *LogView) textWidth() int {
	return max(v.boxWidth()-2*logViewPaddingCol, MinPaneSize)
}
