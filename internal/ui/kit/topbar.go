// Kit file: keep in sync with LGTMFaster/internal/ui/kit/topbar.go.

package kit

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	topBarTitleRows    = 2 // the title and the blank line under it
	topBarHeadingRows  = 1
	topBarPaddingRows  = 1 // above and below
	topBarPaddingCols  = 1 // left and right
	topBarSeparator    = " │ "
	topBarShortcutsGap = 3
	shortcutsHeading   = "SHORTCUTS"
	// TopBarChromeRows is every row of the top bar that is not a section row.
	TopBarChromeRows = topBarTitleRows + topBarHeadingRows + 2*topBarPaddingRows
)

// TopBarStyles colour the top bar; Bar's padding is set by the bar itself, since its height
// depends on it.
type TopBarStyles struct {
	Bar                 lipgloss.Style
	Title               lipgloss.Style
	Heading             lipgloss.Style
	Separator           lipgloss.Style
	ShortcutKey         lipgloss.Style
	ShortcutDescription lipgloss.Style
}

// TopBarSection is one headed column of the top bar.
type TopBarSection struct {
	Heading string
	Lines   []string
}

// Shortcut is a key and what it does, as the SHORTCUTS section lists it.
type Shortcut struct {
	Key         string
	Description string
}

// TopBar lays a title over headed sections divided by vertical rules, followed by the shortcuts
// flowing into as many columns as the remaining width allows.
type TopBar struct {
	Title string
	// SectionRows is the number of rows under each heading; longer sections are cut.
	SectionRows int
	Styles      TopBarStyles
}

// Height is the rendered height; Render truncates lines so they never wrap and grow it.
func (b TopBar) Height() int {
	return TopBarChromeRows + b.SectionRows
}

// InnerWidth is the room for lines in a bar width columns wide.
func (b TopBar) InnerWidth(width int) int {
	return max(width-2*topBarPaddingCols, 0)
}

func (b TopBar) Render(width int, sections []TopBarSection, shortcuts []Shortcut) string {
	columns := make([][]string, 0, len(sections)+1)
	used := 2 * topBarPaddingCols
	for _, section := range sections {
		column := b.column(section)
		columns = append(columns, column)
		used += ColumnWidth(column) + lipgloss.Width(topBarSeparator)
	}
	shortcutLines := b.shortcutColumns(shortcuts, width-used)
	columns = append(columns, b.column(TopBarSection{Heading: shortcutsHeading, Lines: shortcutLines}))

	lines := strings.Split(b.Styles.Title.Render(b.Title)+"\n\n"+b.JoinSections(columns), "\n")
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], b.InnerWidth(width), "")
	}
	bar := b.Styles.Bar.Padding(topBarPaddingRows, topBarPaddingCols).Width(width)
	return bar.Render(strings.Join(lines, "\n"))
}

func (b TopBar) column(section TopBarSection) []string {
	lines := section.Lines
	if len(lines) > b.SectionRows {
		lines = lines[:b.SectionRows]
	}
	return append([]string{b.Styles.Heading.Render(section.Heading)}, lines...)
}

// JoinSections pads every section (heading included) to its widest line and puts a vertical rule
// between them on every row.
func (b TopBar) JoinSections(sections [][]string) string {
	// Every row is emitted, even when all sections are short, to keep the height fixed.
	rows := topBarHeadingRows + b.SectionRows

	separator := b.Styles.Separator.Render(topBarSeparator)
	lines := make([]string, rows)
	for i := range lines {
		cells := make([]string, 0, len(sections))
		for s, section := range sections {
			cell := ""
			if i < len(section) {
				cell = section[i]
			}
			if s < len(sections)-1 {
				cell += strings.Repeat(" ", ColumnWidth(section)-lipgloss.Width(cell))
			}
			cells = append(cells, cell)
		}
		lines[i] = strings.TrimRight(strings.Join(cells, separator), " ")
	}
	return strings.Join(lines, "\n")
}

// shortcutColumns flows the shortcuts into columns of SectionRows rows, as many as fit in width.
func (b TopBar) shortcutColumns(shortcuts []Shortcut, width int) []string {
	formatted := make([]string, len(shortcuts))
	for i, shortcut := range shortcuts {
		formatted[i] = b.Styles.ShortcutKey.Render("<"+shortcut.Key+">") + " " + b.Styles.ShortcutDescription.Render(shortcut.Description)
	}

	rows := make([]string, min(len(formatted), b.SectionRows))
	used := 0
	for start := 0; start < len(formatted); start += b.SectionRows {
		column := formatted[start:min(start+b.SectionRows, len(formatted))]
		columnWidth := ColumnWidth(column)
		gap := 0
		if start > 0 {
			gap = topBarShortcutsGap
		}
		if used+gap+columnWidth > width {
			break
		}
		for i := range column {
			if start > 0 {
				rows[i] += strings.Repeat(" ", used+gap-lipgloss.Width(rows[i]))
			}
			rows[i] += column[i]
		}
		used += gap + columnWidth
	}
	return rows
}

// ColumnWidth is the width of the widest line.
func ColumnWidth(lines []string) int {
	widest := 0
	for _, line := range lines {
		widest = max(widest, lipgloss.Width(line))
	}
	return widest
}
