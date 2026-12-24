// Kit file: keep in sync with LGTMFaster/internal/ui/kit/topbar.go and cmdban/internal/ui/kit/topbar.go.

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
	truncatedShortcut  = "…"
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
	// MaxShortcutRows lets the bar grow taller, up to this many rows under the headings, while the
	// shortcuts don't fit side by side in SectionRows rows. At or below SectionRows it never grows.
	MaxShortcutRows int
	Styles          TopBarStyles
}

// Height is the rendered height for this content; Render truncates lines so they never wrap and
// grow it.
func (b TopBar) Height(width int, sections []TopBarSection, shortcuts []Shortcut) int {
	return TopBarChromeRows + b.rows(b.shortcutsWidth(width, sections), b.formatShortcuts(shortcuts))
}

// InnerWidth is the room for lines in a bar width columns wide.
func (b TopBar) InnerWidth(width int) int {
	return max(width-2*topBarPaddingCols, 0)
}

func (b TopBar) Render(width int, sections []TopBarSection, shortcuts []Shortcut) string {
	shortcutsWidth := b.shortcutsWidth(width, sections)
	formatted := b.formatShortcuts(shortcuts)
	rows := b.rows(shortcutsWidth, formatted)

	columns := make([][]string, 0, len(sections)+1)
	for _, section := range sections {
		columns = append(columns, b.column(section))
	}
	shortcutColumn := append([]string{b.Styles.Heading.Render(shortcutsHeading)}, b.shortcutColumns(formatted, rows, shortcutsWidth)...)
	columns = append(columns, shortcutColumn)

	lines := strings.Split(b.Styles.Title.Render(b.Title)+"\n\n"+b.joinSections(columns, rows), "\n")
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

// shortcutsWidth is what the sections leave of a bar width columns wide.
func (b TopBar) shortcutsWidth(width int, sections []TopBarSection) int {
	used := 2 * topBarPaddingCols
	for _, section := range sections {
		used += ColumnWidth(b.column(section)) + lipgloss.Width(topBarSeparator)
	}
	return width - used
}

func (b TopBar) formatShortcuts(shortcuts []Shortcut) []string {
	formatted := make([]string, len(shortcuts))
	for i, shortcut := range shortcuts {
		formatted[i] = b.Styles.ShortcutKey.Render("<"+shortcut.Key+">") + " " + b.Styles.ShortcutDescription.Render(shortcut.Description)
	}
	return formatted
}

// rows is the fewest rows under the headings, from SectionRows up to MaxShortcutRows, at which
// every shortcut column fits in width.
func (b TopBar) rows(width int, formatted []string) int {
	maxRows := max(b.SectionRows, b.MaxShortcutRows)
	for rows := b.SectionRows; rows < maxRows; rows++ {
		if shortcutColumnsWidth(formatted, rows) <= width {
			return rows
		}
	}
	return maxRows
}

func shortcutColumnsWidth(formatted []string, rows int) int {
	width := 0
	for start := 0; start < len(formatted); start += rows {
		if start > 0 {
			width += topBarShortcutsGap
		}
		width += ColumnWidth(formatted[start:min(start+rows, len(formatted))])
	}
	return width
}

// shortcutColumns flows the shortcuts into columns of rows rows, as many as fit in width. The first
// column is truncated rather than dropped, so a narrow bar still lists some shortcuts.
func (b TopBar) shortcutColumns(formatted []string, rows int, width int) []string {
	lines := make([]string, min(len(formatted), rows))
	used := 0
	for start := 0; start < len(formatted); start += rows {
		column := formatted[start:min(start+rows, len(formatted))]
		columnWidth := ColumnWidth(column)
		gap := 0
		if start > 0 {
			gap = topBarShortcutsGap
		}
		if used+gap+columnWidth > width {
			if start == 0 {
				for i := range column {
					lines[i] = ansi.Truncate(column[i], max(width, 0), truncatedShortcut)
				}
			}
			break
		}
		for i := range column {
			if start > 0 {
				lines[i] += strings.Repeat(" ", used+gap-lipgloss.Width(lines[i]))
			}
			lines[i] += column[i]
		}
		used += gap + columnWidth
	}
	return lines
}

// joinSections pads every section (heading included) to its widest line and puts a vertical rule
// between them on each of the heading row and rows rows.
func (b TopBar) joinSections(sections [][]string, rows int) string {
	// Every row is emitted, even when all sections are short, to keep the height fixed.
	separator := b.Styles.Separator.Render(topBarSeparator)
	lines := make([]string, topBarHeadingRows+rows)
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

// ColumnWidth is the width of the widest line.
func ColumnWidth(lines []string) int {
	widest := 0
	for _, line := range lines {
		widest = max(widest, lipgloss.Width(line))
	}
	return widest
}
