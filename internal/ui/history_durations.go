package ui

import (
	"slices"

	"github.com/jaforsgren/postOffice/internal/history"

	"github.com/charmbracelet/lipgloss"
)

// historyMedian is the median duration of one request's runs and how many
// runs it is taken over.
type historyMedian struct {
	milliseconds int64
	samples      int
}

// historyDurationMedians is each request's median duration over its entries, by item ID.
func historyDurationMedians(entries []history.Entry) map[string]historyMedian {
	durations := make(map[string][]int64)
	for _, entry := range entries {
		durations[entry.ItemID] = append(durations[entry.ItemID], entry.Snapshot.DurationMS)
	}
	medians := make(map[string]historyMedian, len(durations))
	for itemID, values := range durations {
		medians[itemID] = historyMedian{milliseconds: medianOf(values), samples: len(values)}
	}
	return medians
}

func medianOf(values []int64) int64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[middle-1] + sorted[middle]) / 2
	}
	return sorted[middle]
}

// durationStyle highlights milliseconds well above the median, once the
// median is taken over enough runs to mean something.
func (median historyMedian) durationStyle(milliseconds int64) lipgloss.Style {
	if median.samples < historyMinMedianSamples || median.milliseconds <= 0 {
		return historyDimStyle
	}
	ratio := float64(milliseconds) / float64(median.milliseconds)
	switch {
	case ratio >= historyVerySlowDurationFactor:
		return historyVerySlowStyle
	case ratio >= historySlowDurationFactor:
		return historySlowStyle
	default:
		return historyDimStyle
	}
}
