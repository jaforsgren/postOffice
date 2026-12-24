// Kit file: keep in sync with LGTMFaster/internal/ui/kit/listrow.go.

package kit

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	ListIconColumnWidth = 3
	SelectedRowMarker   = "> "
	UnselectedRowMarker = "  "
	// ListTitleRows is the breadcrumb title and the blank row under it.
	ListTitleRows      = 2
	ListHeaderRows     = 1
	ListScrollInfoRows = 1
	breadcrumbSep      = " / "
	ListDividerGlyph   = "─"
	// rowChrome is the marker, the icon column and the space after it.
	rowChrome = len(UnselectedRowMarker) + ListIconColumnWidth + 1
)

// ListStyles colour the list rows.
type ListStyles struct {
	Title       lipgloss.Style
	Header      lipgloss.Style
	Row         lipgloss.Style
	SelectedRow lipgloss.Style
	Muted       lipgloss.Style
	Divider     lipgloss.Style
	DetailLabel lipgloss.Style
}

type ListColumn struct {
	Title string
	Width int
}

// ListRow is one line of a list: a coloured icon, then a cell per column in Style. A DividerAbove
// row is set off from the rows before it by a discreet rule. Accent colours the row's text even
// while it is selected.
type ListRow struct {
	Icon         string
	Values       []string
	Style        lipgloss.Style
	Accent       lipgloss.TerminalColor
	DividerAbove bool
}

// RenderTitle renders a view's location as a breadcrumb, like "/ Pipelines / deploy".
func (s ListStyles) RenderTitle(segments ...string) string {
	return s.Title.Render(strings.TrimSpace(breadcrumbSep + strings.Join(segments, breadcrumbSep)))
}

// RenderDetailLabel renders "label:" padded to width, for label/value rows.
func (s ListStyles) RenderDetailLabel(label string, width int) string {
	return s.DetailLabel.Render(PadToWidth(label+":", width))
}

func (s ListStyles) RenderHeader(columns []ListColumn) string {
	cells := make([]string, len(columns))
	for i, column := range columns {
		cells[i] = PadToWidth(TruncateEnd(column.Title, column.Width), column.Width)
	}
	return UnselectedRowMarker + PadToWidth("", ListIconColumnWidth) + " " + s.Header.Render(strings.Join(cells, " "))
}

func (s ListStyles) RenderRow(row ListRow, columns []ListColumn, selected bool) string {
	cells := make([]string, len(columns))
	for i, column := range columns {
		cells[i] = PadToWidth(TruncateEnd(row.Values[i], column.Width), column.Width)
	}

	marker := UnselectedRowMarker
	style := row.Style
	if selected {
		marker = SelectedRowMarker
		style = s.SelectedRow
	}
	if row.Accent != nil {
		style = style.Foreground(row.Accent)
	}
	return style.Render(marker) + row.Icon + " " + style.Render(strings.Join(cells, " "))
}

// RenderRows renders the header and the cursor's window of rows, with the scroll position when not
// every row fits.
func (s ListStyles) RenderRows(columns []ListColumn, count int, cursor ListCursor, rowAt func(index int) ListRow) string {
	var b strings.Builder
	b.WriteString(s.RenderHeader(columns))
	b.WriteString("\n")

	start, end := cursor.VisibleRange(count)
	for i := start; i < end; i++ {
		row := rowAt(i)
		row.Values = row.Values[:len(columns)]
		if row.DividerAbove && i > start {
			b.WriteString(s.Divider.Render(strings.Repeat(ListDividerGlyph, ListRowWidth(columns))))
			b.WriteString("\n")
		}
		b.WriteString(s.RenderRow(row, columns, i == cursor.Index()))
		b.WriteString("\n")
	}
	if count > end-start {
		b.WriteString(s.RenderScrollInfo(start, end, count))
		b.WriteString("\n")
	}
	return b.String()
}

// RenderScrollInfo is the "[11-20 of 42]" position of a list that does not fit.
func (s ListStyles) RenderScrollInfo(start, end, count int) string {
	return s.Muted.Render(fmt.Sprintf("[%d-%d of %d]", start+1, end, count))
}

// RenderDivider is a rule width columns wide.
func (s ListStyles) RenderDivider(width int) string {
	return s.Divider.Render(strings.Repeat(ListDividerGlyph, max(width, 0)))
}

// RenderListIcon renders a row's icon in its colour (nil for none), padded to the icon column.
func RenderListIcon(icon string, color lipgloss.TerminalColor) string {
	style := lipgloss.NewStyle().Bold(true)
	if color != nil {
		style = style.Foreground(color)
	}
	return style.Render(PadToWidth(icon, ListIconColumnWidth))
}

// ListRowWidth is the width of a row with these columns.
func ListRowWidth(columns []ListColumn) int {
	width := len(UnselectedRowMarker) + ListIconColumnWidth + len(columns)
	for _, column := range columns {
		width += column.Width
	}
	return width
}

// FlexColumnWidth sizes the one stretchy column so the row fills totalWidth.
func FlexColumnWidth(totalWidth, fixedWidth, minWidth int) int {
	return max(minWidth, totalWidth-fixedWidth-rowChrome)
}
