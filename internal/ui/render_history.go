package ui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/history"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	bytesPerKiB = 1024
	bytesPerMiB = bytesPerKiB * 1024

	// historyHeaderLines is the title line plus the blank line below it.
	historyHeaderLines = 2

	historyReplayedMarker = "↻"

	historyHelp = "enter: open | " + runKey + ": replay | " + keyToggleSidePane + ": details | " +
		jumpToHistoryRequestKey + ": jump | " + saveHistoryEntryKey + ": save response | " +
		historyDiffKey + ": diff vs current | " + deleteHistoryEntryKey + ": delete"
)

var (
	historyTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	historyDimStyle      = lipgloss.NewStyle().Foreground(ColorDim)
	historySelectedStyle = InfoStyle.Bold(true)
	historyErrorStyle    = lipgloss.NewStyle().Foreground(ColorErrorDim)
)

func (m Model) renderHistoryView() string {
	if m.historySplitActive {
		return m.renderListWithSidePane(m.buildHistoryListLines, m.buildHistoryDetailLines, m.historyDetailScroll, m.historyDetailBorderColor())
	}
	width := m.width - windowWidthInset
	return m.renderInMainWindow(strings.Join(m.buildHistoryListLines(paneInnerWidth(width), m.mainWindowRows()), "\n"))
}

// buildHistoryListLines lays out the history's heading and the entries that
// fit in height rows, each cut to width so it takes exactly one row.
func (m Model) buildHistoryListLines(width, height int) []string {
	entries := m.visibleHistoryEntries()
	scope := m.requestHistoryScope
	heading := fmt.Sprintf("Request History (%d/%d)", len(entries), history.MaxEntries)
	emptyMessage := "No requests executed yet."
	helpKeys := historyHelp
	if !scope.isAll() {
		heading = fmt.Sprintf("Request History: %s (%d)", scope.itemName, len(entries))
		emptyMessage = fmt.Sprintf("No history for %s.", scope.itemName)
		helpKeys += " | " + allHistoryCommand + ": all requests"
	}
	lines := []string{historyTitleStyle.Render(heading) + " " + historyDimStyle.Render("("+helpKeys+" | esc: back)"), ""}

	if len(entries) == 0 {
		lines = append(lines, historyDimStyle.Render(emptyMessage))
	} else {
		startIdx, endIdx := calculateVisibleWindow(m.requestHistoryCursor, len(entries), height-historyHeaderLines)
		for i := startIdx; i < endIdx; i++ {
			marker := "  "
			if i == m.requestHistoryCursor {
				marker = historySelectedStyle.Render("▶ ")
			}
			lines = append(lines, marker+formatHistoryEntry(entries[i]))
		}
	}

	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, "…")
	}
	return lines
}

func formatHistoryEntry(entry history.Entry) string {
	snapshot := entry.Snapshot
	status := SuccessStyle.Render(snapshot.Status)
	switch {
	case entry.Error != "":
		status = historyErrorStyle.Render("Error")
	case snapshot.StatusCode < 200 || snapshot.StatusCode >= 300:
		status = historyErrorStyle.Render(snapshot.Status)
	}

	environment := "-"
	if entry.EnvironmentName != "" {
		environment = entry.EnvironmentName
	}

	replayed := " "
	if entry.Replayed {
		replayed = historyReplayedMarker
	}

	return fmt.Sprintf("%s %s  %-4s  %s  %s  %s  %s %s",
		replayed,
		snapshot.SavedAt.Format(timestampLayout),
		entry.Protocol,
		status,
		historyDimStyle.Render(fmt.Sprintf("(%dms, %s)", snapshot.DurationMS, formatByteSize(entry.ResponseSize()))),
		historyDimStyle.Render("["+environment+"]"),
		requestStyle.Render(entry.ItemName),
		historyDimStyle.Render(snapshot.RequestMethod+" "+snapshot.RequestURL),
	)
}

// buildHistoryDetailLines is the split view's side pane: the selected
// entry's metadata, then the request it sent and the response it got,
// wrapped to width.
func (m Model) buildHistoryDetailLines(width int) []string {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		return []string{errNoHistoryEntry.Error()}
	}
	lines := append(historyEntryHeaderLines(entry), "")
	lines = append(lines, m.exchangeLines(historyEntryResponse(entry))...)
	return wrapLines(lines, width)
}

// historyEntryHeaderLines name an entry: its request, when and where it ran,
// and whether it was a replay.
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
	if entry.Replayed {
		lines = append(lines, MutedStyle.Render(historyReplayedMarker+" replayed"))
	}
	return lines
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
