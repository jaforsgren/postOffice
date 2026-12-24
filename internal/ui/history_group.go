package ui

import (
	"fmt"
	"slices"

	"github.com/jaforsgren/postOffice/internal/history"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	// historyGroupKey groups the history by request and expandHistoryGroupKey
	// lists a group's entries, like Z and z fold the requests and workflows trees.
	historyGroupKey       = expandAllFoldersKey
	expandHistoryGroupKey = expandFolderKey
	pinHistoryEntryKey    = "p"
	clearHistoryKey       = "D"

	// historySparklineRuns is how many of a request's latest runs its sparkline shows.
	historySparklineRuns = 16
	percent              = 100
)

// sparklineLevels draw a value from the lowest to the highest of its series.
var sparklineLevels = []rune("▁▂▃▄▅▆▇█")

// historyGroup is one request's visible entries, newest first.
type historyGroup struct {
	itemID   string
	itemName string
	entries  []history.Entry
}

// passRate is the percentage of the group's entries that succeeded.
func (g historyGroup) passRate() int {
	passed := 0
	for _, entry := range g.entries {
		if entry.Succeeded() {
			passed++
		}
	}
	return passed * percent / len(g.entries)
}

// recentDurations are the durations of the group's latest runs, oldest first.
func (g historyGroup) recentDurations() []int64 {
	recent := g.entries[:min(len(g.entries), historySparklineRuns)]
	durations := make([]int64, len(recent))
	for i, entry := range recent {
		durations[len(recent)-1-i] = entry.Snapshot.DurationMS
	}
	return durations
}

// historyGroups groups entries (newest first) by request, the most recently
// run request first.
func historyGroups(entries []history.Entry) []historyGroup {
	var groups []historyGroup
	for _, entry := range entries {
		i := slices.IndexFunc(groups, func(group historyGroup) bool { return group.itemID == entry.ItemID })
		if i < 0 {
			groups = append(groups, historyGroup{itemID: entry.ItemID, itemName: entry.ItemName})
			i = len(groups) - 1
		}
		groups[i].entries = append(groups[i].entries, entry)
	}
	return groups
}

// groupedHistoryRows lists a row per request with the visible entries of
// the expanded ones beneath it.
func (m Model) groupedHistoryRows() []historyRow {
	var rows []historyRow
	for _, group := range historyGroups(m.visibleHistoryEntries()) {
		rows = append(rows, historyRow{kind: historyRowGroup, group: group, entry: group.entries[0]})
		if !m.historyExpandedGroups[group.itemID] {
			continue
		}
		for _, entry := range group.entries {
			rows = append(rows, historyRow{kind: historyRowEntry, entry: entry, nested: true})
		}
	}
	return rows
}

// sparkline draws values as bars scaled from their lowest to their highest.
func sparkline(values []int64) string {
	if len(values) == 0 {
		return ""
	}
	lowest, highest := slices.Min(values), slices.Max(values)
	bars := make([]rune, len(values))
	for i, value := range values {
		level := 0
		if highest > lowest {
			level = int((value - lowest) * int64(len(sparklineLevels)-1) / (highest - lowest))
		}
		bars[i] = sparklineLevels[level]
	}
	return string(bars)
}

// handleToggleHistoryGroupsKey switches between the entries and one row per
// request, keeping the cursor on the selected request.
func handleToggleHistoryGroupsKey(m Model) (Model, tea.Cmd) {
	selected, hadSelection := m.selectedHistoryRow()
	m.historyGrouped = !m.historyGrouped
	m.requestHistoryCursor = 0
	m.historyDetailScroll = 0
	if hadSelection {
		key := selected.key()
		if m.historyGrouped && !m.historyExpandedGroups[selected.entry.ItemID] {
			key = historyRowKey{itemID: selected.entry.ItemID, group: true}
		}
		if !m.historyGrouped && selected.kind == historyRowGroup {
			key = historyRow{kind: historyRowEntry, entry: selected.entry}.key()
		}
		m = m.selectHistoryRow(key)
	}
	m.setStatus("Showing every entry")
	if m.historyGrouped {
		m.setStatus(fmt.Sprintf("Grouped by request: %s lists a group's entries", expandHistoryGroupKey))
	}
	return m, nil
}

// handleToggleHistoryGroupKey lists the selected group's entries, or folds
// the group the selected row is in.
func handleToggleHistoryGroupKey(m Model) (Model, tea.Cmd) {
	row, ok := m.selectedHistoryRow()
	if !m.historyGrouped || !ok {
		m.setStatus(fmt.Sprintf("%s groups the history by request first", historyGroupKey))
		return m, nil
	}
	itemID := row.entry.ItemID
	m.historyExpandedGroups[itemID] = !m.historyExpandedGroups[itemID]
	if !m.historyExpandedGroups[itemID] {
		delete(m.historyExpandedGroups, itemID)
	}
	return m.selectHistoryRow(historyRowKey{itemID: itemID, group: true}), nil
}

func handlePinHistoryEntryKey(m Model) (Model, tea.Cmd) {
	entry, ok := m.selectedHistoryEntry()
	if !ok {
		m.setStatus(errNoHistoryEntry.Error())
		return m, nil
	}
	pinned := !entry.Pinned
	if _, err := m.requestHistory.SetPinned(entry, pinned); err != nil {
		m.setError("Pin failed", err)
		return m, nil
	}
	m.setStatus("Unpinned " + entry.ItemName)
	if pinned {
		m.setStatus(fmt.Sprintf("Pinned %s: kept beyond the %d most recent entries", entry.ItemName, history.MaxEntries))
	}
	return m, nil
}

// handleClearHistoryKey deletes every listed entry except pinned ones, after
// a confirmation. The entries are captured now, so requests finishing while
// the prompt is open are kept.
func handleClearHistoryKey(m Model) (Model, tea.Cmd) {
	targets := slices.DeleteFunc(m.visibleHistoryEntries(), func(entry history.Entry) bool { return entry.Pinned })
	if len(targets) == 0 {
		m.setStatus("Nothing to clear: pinned entries are kept")
		return m, nil
	}
	subject := fmt.Sprintf("%d listed history entries (pinned ones are kept)", len(targets))
	return m.confirmDeletion(subject, func(m Model) (Model, tea.Cmd) {
		removed, err := m.requestHistory.ClearUnpinned(targets)
		if err != nil {
			m.setError("Clear failed", err)
			return m, nil
		}
		if m.historyMark != nil && slices.ContainsFunc(targets, m.historyMark.Same) {
			m.historyMark = nil
		}
		m = m.clampHistoryCursor()
		m.setStatus(fmt.Sprintf("Cleared %d history entries", removed))
		return m, nil
	}), nil
}
