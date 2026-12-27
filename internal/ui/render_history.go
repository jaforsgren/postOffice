package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	bytesPerKiB = 1024
	bytesPerMiB = bytesPerKiB * 1024

	millisecondsPerSecond = 1000

	// historyHeaderLines is the title line plus the blank line below it.
	historyHeaderLines = 2

	historyCursorMarker   = "▶ "
	historyNoCursor       = "  "
	historyReplayedMarker = "↻"
	historyWorkflowMarker = "»"
	historyPinnedMarker   = "⚑"
	historyExpandedGroup  = "▾"
	historyFoldedGroup    = "▸"
	// historyNestedIndent sets an expanded group's entries off from the groups.
	historyNestedIndent  = "  "
	historyNoFlag        = " "
	historySeparatorRule = "──"
	historyNoEnvironment = "-"
	historyErrorStatus   = "Error"
	historyTruncation    = "…"

	historyHelp = "enter: open | " + runKey + ": replay | " +
		keyFilter + ": search | " + historyFilterKey + ": filter | " +
		jumpToHistoryRequestKey + ": jump | " + saveHistoryEntryKey + ": save response | " +
		spaceShortHelp + ": mark | " + historyDiffKey + ": diff (marked or current) | " + pinHistoryEntryKey + ": pin | " +
		historyGroupKey + ": group | " + deleteHistoryEntryKey + ": delete | " + clearHistoryKey + ": clear"
)

// History list column widths, in cells. The name column takes what the
// others leave, between its minimum and maximum; the URL column only shows
// when at least its minimum is left after that.
const (
	historyColumnGap        = 2
	historyFlagsWidth       = 3
	historyTimeWidth        = 15
	historyStatusWidth      = 12
	historyProtocolWidth    = 8
	historyDurationWidth    = 7
	historySizeWidth        = 7
	historyEnvironmentWidth = 16
	historyMinNameWidth     = 12
	historyMaxNameWidth     = 32
	historyMinURLWidth      = 16
)

// A duration this many times its request's median is slow, or very slow;
// medians need historyMinMedianSamples runs of the request to count.
const (
	historySlowDurationFactor     = 1.5
	historyVerySlowDurationFactor = 3.0
	historyMinMedianSamples       = 3
)

var (
	historyTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	historyDimStyle      = lipgloss.NewStyle().Foreground(ColorDim)
	historySelectedStyle = InfoStyle.Bold(true)
	historyErrorStyle    = lipgloss.NewStyle().Foreground(ColorErrorDim)
	historySlowStyle     = AccentStyle
	historyMarkStyle     = lipgloss.NewStyle().Foreground(ColorSpecial).Bold(true)
	historyPinStyle      = WarningStyle
	historyVerySlowStyle = lipgloss.NewStyle().Foreground(ColorError)
)

func (m Model) renderHistoryView() string {
	if m.historySplitActive {
		return m.renderListWithSidePane(m.buildHistoryListLines, m.buildHistoryDetailLines, m.historyDetailScroll, m.historyDetailBorderColor())
	}
	width := m.width - windowWidthInset
	return m.renderInMainWindow(strings.Join(m.buildHistoryListLines(paneInnerWidth(width), m.mainWindowRows()), "\n"))
}

// buildHistoryListLines lays out the history's heading and the rows that
// fit in height rows, each cut to width so it takes exactly one row.
func (m Model) buildHistoryListLines(width, height int) []string {
	now := time.Now()
	lines := []string{m.historyHeading() + " " + historyDimStyle.Render("("+m.historyHelpKeys()+" | esc: back)"), ""}

	rows := m.historyRows(now)
	if len(rows) == 0 {
		lines = append(lines, historyDimStyle.Render(m.historyEmptyMessage()))
	} else {
		cursorRow := 0
		if selectable := selectableHistoryRows(rows); m.requestHistoryCursor < len(selectable) {
			cursorRow = selectable[m.requestHistoryCursor]
		}
		columns := historyColumnsFor(width)
		medians := historyDurationMedians(m.requestHistory.Entries())
		startIdx, endIdx := calculateVisibleWindow(cursorRow, len(rows), height-historyHeaderLines)
		for i := startIdx; i < endIdx; i++ {
			marker := historyNoCursor
			if i == cursorRow {
				marker = historySelectedStyle.Render(historyCursorMarker)
			}
			lines = append(lines, marker+m.formatHistoryRow(rows[i], columns, medians, now))
		}
	}

	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, historyTruncation)
	}
	return lines
}

// historyHeading names what the history lists: its scope, count, filter and search.
func (m Model) historyHeading() string {
	count := len(m.visibleHistoryEntries())
	heading := fmt.Sprintf("Request History (%d/%d)", count, history.MaxEntries)
	if scope := m.requestHistoryScope; !scope.isAll() {
		heading = fmt.Sprintf("Request History: %s (%d)", scope.itemName, count)
	}
	if m.historyFilter.kind != historyFilterAll {
		heading += " · filter: " + m.historyFilter.String()
	}
	if m.historyQuery != "" {
		heading += fmt.Sprintf(" · search %q", m.historyQuery)
	}
	return historyTitleStyle.Render(heading)
}

func (m Model) historyHelpKeys() string {
	help := historyHelp + " | " + historyDetailsHelp
	if m.requestRecordsOpen {
		// first, so the narrower box doesn't cut it off
		help = historySwitchHelp + " | " + historyHelp
	}
	if m.requestHistoryScope.isAll() {
		return help
	}
	return help + " | " + allHistoryCommand + ": all requests"
}

func (m Model) historyEmptyMessage() string {
	switch {
	case len(m.scopedHistoryEntries()) > 0:
		return "No entries match the filter or search."
	case !m.requestHistoryScope.isAll():
		return fmt.Sprintf("No history for %s.", m.requestHistoryScope.itemName)
	default:
		return "No requests executed yet."
	}
}

func (m Model) formatHistoryRow(row historyRow, columns historyColumns, medians map[string]historyMedian, now time.Time) string {
	if row.kind == historyRowSeparator {
		return MutedStyle.Render(historySeparatorRule + " " + row.label + " " + historySeparatorRule)
	}
	if row.kind == historyRowGroup {
		return m.formatHistoryGroup(row.group, columns)
	}
	indent := ""
	if row.nested {
		indent = historyNestedIndent
	}
	return indent + m.historyEntryFlags(row.entry) + " " + formatHistoryEntry(row.entry, columns, medians, now)
}

// historyEntryFlags marks pinned entries, the marked entry and replayed or workflow entries.
func (m Model) historyEntryFlags(entry history.Entry) string {
	flags := []string{historyNoFlag, historyNoFlag, historyNoFlag}
	if entry.Pinned {
		flags[0] = historyPinStyle.Render(historyPinnedMarker)
	}
	if m.isHistoryMarked(entry) {
		flags[1] = historyMarkStyle.Render(historyMarkMarker)
	}
	// a replay re-sends an entry outside any workflow, so the two never share the slot
	switch {
	case entry.Replayed:
		flags[2] = historyReplayedMarker
	case entry.Workflow != "":
		flags[2] = historyWorkflowMarker
	}
	return strings.Join(flags, "")
}

// formatHistoryGroup is a request's group row: its run count, latest
// status, pass rate and the durations of its latest runs.
func (m Model) formatHistoryGroup(group historyGroup, columns historyColumns) string {
	fold := historyFoldedGroup
	if m.historyExpandedGroups[group.itemID] {
		fold = historyExpandedGroup
	}
	latest := group.entries[0]
	statusText, statusStyle := latest.Snapshot.Status, SuccessStyle
	if !latest.Succeeded() {
		statusStyle = historyErrorStyle
	}
	if latest.Error != "" {
		statusText = historyErrorStatus
	}
	cells := []string{
		fitColumn(fold, historyFlagsWidth) + " " + requestStyle.Render(fitColumn(group.itemName, columns.nameWidth)),
		historyDimStyle.Render(fmt.Sprintf("%d run(s)", len(group.entries))),
		statusStyle.Render(fitColumn(statusText, historyStatusWidth)),
		historyDimStyle.Render(fmt.Sprintf("%d%% pass", group.passRate())),
		InfoStyle.Render(sparkline(group.recentDurations())),
	}
	return strings.Join(cells, strings.Repeat(" ", historyColumnGap))
}

// historyColumns are the optional columns that fit and the widths of the
// name and URL columns (0 hides the URL).
type historyColumns struct {
	protocol, duration, size, environment bool
	nameWidth, urlWidth                   int
}

// historyColumnsFor picks the columns that fit width: time, status and name
// always show; duration, protocol, size and environment join in that order
// while the name keeps its minimum width; the URL takes what is left over.
func historyColumnsFor(width int) historyColumns {
	used := lipgloss.Width(historyCursorMarker) + historyFlagsWidth + 1 +
		historyTimeWidth + historyColumnGap + historyStatusWidth + historyColumnGap
	fits := func(columnWidth int) bool {
		if used+columnWidth+historyColumnGap+historyMinNameWidth > width {
			return false
		}
		used += columnWidth + historyColumnGap
		return true
	}

	var columns historyColumns
	columns.duration = fits(historyDurationWidth)
	columns.protocol = fits(historyProtocolWidth)
	columns.size = fits(historySizeWidth)
	columns.environment = fits(historyEnvironmentWidth)
	columns.nameWidth = min(max(width-used, historyMinNameWidth), historyMaxNameWidth)
	if left := width - used - columns.nameWidth - historyColumnGap; left >= historyMinURLWidth {
		columns.urlWidth = left
	}
	return columns
}

func formatHistoryEntry(entry history.Entry, columns historyColumns, medians map[string]historyMedian, now time.Time) string {
	snapshot := entry.Snapshot
	statusText, statusStyle := snapshot.Status, SuccessStyle
	if !entry.Succeeded() {
		statusStyle = historyErrorStyle
	}
	if entry.Error != "" {
		statusText = historyErrorStatus
	}
	environment := entry.EnvironmentName
	if environment == "" {
		environment = historyNoEnvironment
	}

	cells := []string{
		fitColumn(formatRelativeTime(snapshot.SavedAt, now), historyTimeWidth),
		statusStyle.Render(fitColumn(statusText, historyStatusWidth)),
	}
	if columns.protocol {
		cells = append(cells, historyDimStyle.Render(fitColumn(string(entry.Protocol), historyProtocolWidth)))
	}
	cells = append(cells, requestStyle.Render(fitColumn(entry.ItemName, columns.nameWidth)))
	if columns.duration {
		durationStyle := medians[entry.ItemID].durationStyle(snapshot.DurationMS)
		cells = append(cells, durationStyle.Render(fitColumn(formatHistoryDuration(snapshot.DurationMS), historyDurationWidth)))
	}
	if columns.size {
		cells = append(cells, historyDimStyle.Render(fitColumn(formatByteSize(entry.ResponseSize()), historySizeWidth)))
	}
	if columns.environment {
		cells = append(cells, historyDimStyle.Render(fitColumn(environment, historyEnvironmentWidth)))
	}
	if columns.urlWidth > 0 {
		cells = append(cells, historyDimStyle.Render(ansi.Truncate(snapshot.RequestMethod+" "+snapshot.RequestURL, columns.urlWidth, historyTruncation)))
	}
	return strings.Join(cells, strings.Repeat(" ", historyColumnGap))
}

// fitColumn cuts text to width and pads it to exactly width cells.
func fitColumn(text string, width int) string {
	text = ansi.Truncate(text, width, historyTruncation)
	return text + strings.Repeat(" ", max(width-lipgloss.Width(text), 0))
}

func formatHistoryDuration(milliseconds int64) string {
	if milliseconds < millisecondsPerSecond {
		return fmt.Sprintf("%dms", milliseconds)
	}
	return fmt.Sprintf("%.1fs", float64(milliseconds)/millisecondsPerSecond)
}

// buildHistoryDetailLines is the split view's side pane: the selected
// entry's metadata, then the request it sent and the response it got,
// wrapped to width.
func (m Model) buildHistoryDetailLines(width int) []string {
	row, ok := m.selectedHistoryRow()
	if !ok {
		return []string{errNoHistoryEntry.Error()}
	}
	entry := row.entry
	var lines []string
	if row.kind == historyRowGroup {
		lines = append(historyGroupHeaderLines(row.group), "", historyTitleStyle.Render("Latest run"))
	}
	lines = append(append(lines, historyEntryHeaderLines(entry)...), "")
	lines = append(lines, m.exchangeLines(historyEntryResponse(entry))...)
	return wrapLines(lines, width)
}

// historyEntryHeaderLines name an entry: its request, when and where it ran,
// its test results, and whether it was a replay or is pinned.
func historyEntryHeaderLines(entry history.Entry) []string {
	environment := entry.EnvironmentName
	if environment == "" {
		environment = "no environment"
	}
	lines := []string{
		historyTitleStyle.Render(entry.ItemName),
		MutedStyle.Render(entry.ItemID),
		MutedStyle.Render(fmt.Sprintf("%s · %s · %s", entry.Protocol, environment, entry.Snapshot.SavedAt.Format(timestampLayout))),
	}
	if entry.CollectionName != "" {
		lines = append(lines, MutedStyle.Render("Collection: "+entry.CollectionName))
	}
	if tests := entry.Tests; tests != nil {
		testsStyle := SuccessStyle
		if tests.Failed > 0 {
			testsStyle = historyErrorStyle
		}
		lines = append(lines, testsStyle.Render(fmt.Sprintf("Tests: %d passed, %d failed", tests.Passed, tests.Failed)))
	}
	if entry.Replayed {
		lines = append(lines, MutedStyle.Render(historyReplayedMarker+" replayed"))
	}
	if entry.Workflow != "" {
		lines = append(lines, MutedStyle.Render(historyWorkflowMarker+" workflow "+entry.Workflow))
	}
	if entry.Pinned {
		lines = append(lines, historyPinStyle.Render(historyPinnedMarker+" pinned"))
	}
	return lines
}

// historyGroupHeaderLines sum up a request's group: runs, pass rate, median
// duration and the durations of its latest runs.
func historyGroupHeaderLines(group historyGroup) []string {
	durations := group.recentDurations()
	return []string{
		historyTitleStyle.Render(group.itemName),
		MutedStyle.Render(group.itemID),
		fmt.Sprintf("%d run(s) · %d%% pass · median %s", len(group.entries), group.passRate(), formatHistoryDuration(medianOf(durations))),
		InfoStyle.Render(sparkline(durations)) + " " + MutedStyle.Render(fmt.Sprintf("latest %d run(s), oldest first", len(durations))),
	}
}

func (m Model) historyDetailBorderColor() lipgloss.Color {
	if entry, ok := m.selectedHistoryEntry(); ok {
		return responseBorderColor(historyEntryResponse(entry))
	}
	return ColorPopup
}

func formatByteSize(size int) string {
	switch {
	case size >= bytesPerMiB:
		return fmt.Sprintf("%.1fMB", float64(size)/bytesPerMiB)
	case size >= bytesPerKiB:
		return fmt.Sprintf("%.1fKB", float64(size)/bytesPerKiB)
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func (m Model) renderHistoryDiffView() string {
	return m.renderInMainWindow(m.historyDiffViewport.View())
}
