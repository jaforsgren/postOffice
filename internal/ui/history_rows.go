package ui

import (
	"fmt"
	"slices"
	"time"

	"github.com/jaforsgren/postOffice/internal/history"
)

const (
	historyTodayLabel     = "Today"
	historyYesterdayLabel = "Yesterday"
	historyDayLayout      = "Jan 2"
	historyOtherYearDay   = "Jan 2, 2006"

	historyJustNowLabel    = "just now"
	historyMinutesAgo      = "%dm ago"
	historyClockLayout     = "15:04"
	historyYesterdayLayout = "yesterday 15:04"
	historyThisYearLayout  = "Jan 2 15:04"
	historyOtherYearLayout = "2006-01-02"
)

type historyRowKind int

const (
	historyRowSeparator historyRowKind = iota
	historyRowEntry
	historyRowGroup
)

// historyRow is one line of the history list: a day separator, an entry, or
// in the grouped history a request's group. A group row's entry is the
// group's latest; nested marks an entry listed under its expanded group.
type historyRow struct {
	kind   historyRowKind
	label  string
	entry  history.Entry
	group  historyGroup
	nested bool
}

// historyRowKey identifies a selectable row across reloads.
type historyRowKey struct {
	itemID  string
	savedAt time.Time
	group   bool
}

func (r historyRow) selectable() bool { return r.kind != historyRowSeparator }

func (r historyRow) key() historyRowKey {
	if r.kind == historyRowGroup {
		return historyRowKey{itemID: r.group.itemID, group: true}
	}
	return historyRowKey{itemID: r.entry.ItemID, savedAt: r.entry.Snapshot.SavedAt}
}

// historyRows are the rows the history view lists: grouped by request (see
// groupedHistoryRows), else the visible entries, newest first, under a
// separator for each day, as seen from now.
func (m Model) historyRows(now time.Time) []historyRow {
	if m.historyGrouped {
		return m.groupedHistoryRows()
	}
	var rows []historyRow
	previousDay := ""
	for _, entry := range m.visibleHistoryEntries() {
		if day := historyDayLabel(entry.Snapshot.SavedAt, now); day != previousDay {
			rows = append(rows, historyRow{kind: historyRowSeparator, label: day})
			previousDay = day
		}
		rows = append(rows, historyRow{kind: historyRowEntry, entry: entry})
	}
	return rows
}

// selectableHistoryRows are the indexes of the rows the cursor can stop on;
// requestHistoryCursor indexes them.
func selectableHistoryRows(rows []historyRow) []int {
	var indexes []int
	for i, row := range rows {
		if row.selectable() {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func (m Model) historySelectableCount() int {
	return len(selectableHistoryRows(m.historyRows(time.Now())))
}

func (m Model) selectedHistoryRow() (historyRow, bool) {
	rows := m.historyRows(time.Now())
	selectable := selectableHistoryRows(rows)
	if m.requestHistoryCursor < 0 || m.requestHistoryCursor >= len(selectable) {
		return historyRow{}, false
	}
	return rows[selectable[m.requestHistoryCursor]], true
}

// selectedHistoryEntry is the entry under the cursor.
func (m Model) selectedHistoryEntry() (history.Entry, bool) {
	row, ok := m.selectedHistoryRow()
	if !ok || row.kind != historyRowEntry {
		return history.Entry{}, false
	}
	return row.entry, true
}

// selectHistoryRow moves the cursor onto the row key identifies, if listed.
func (m Model) selectHistoryRow(key historyRowKey) Model {
	rows := m.historyRows(time.Now())
	if i := slices.IndexFunc(selectableHistoryRows(rows), func(row int) bool { return rows[row].key() == key }); i >= 0 {
		m.requestHistoryCursor = i
	}
	return m
}

// historyDayLabel names the day of t as seen from now: Today, Yesterday,
// else its date, with the year when it isn't now's.
func historyDayLabel(t, now time.Time) string {
	t = t.In(now.Location())
	switch {
	case sameDay(t, now):
		return historyTodayLabel
	case sameDay(t, now.AddDate(0, 0, -1)):
		return historyYesterdayLabel
	case t.Year() == now.Year():
		return t.Format(historyDayLayout)
	default:
		return t.Format(historyOtherYearDay)
	}
}

// formatRelativeTime says when t was as seen from now: just now, minutes
// ago within the hour, the time today, yesterday's time, else the date.
func formatRelativeTime(t, now time.Time) string {
	t = t.In(now.Location())
	age := now.Sub(t)
	switch {
	case age >= 0 && age < time.Minute:
		return historyJustNowLabel
	case age >= 0 && age < time.Hour:
		return fmt.Sprintf(historyMinutesAgo, int(age/time.Minute))
	case sameDay(t, now):
		return t.Format(historyClockLayout)
	case sameDay(t, now.AddDate(0, 0, -1)):
		return t.Format(historyYesterdayLayout)
	case t.Year() == now.Year():
		return t.Format(historyThisYearLayout)
	default:
		return t.Format(historyOtherYearLayout)
	}
}

func sameDay(a, b time.Time) bool {
	aYear, aMonth, aDay := a.Date()
	bYear, bMonth, bDay := b.Date()
	return aYear == bYear && aMonth == bMonth && aDay == bDay
}
