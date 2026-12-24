// Package runstats summarises runs repeated in a row: how many completed,
// passed and failed, and the spread of their durations.
package runstats

import "time"

// Outcome is how one run of a repeated run ended.
type Outcome struct {
	Duration time.Duration
	Failed   bool
}

// Summary totals the outcomes of a repeated run. Min, Avg and Max are zero
// until a run completes.
type Summary struct {
	Planned   int
	Completed int
	Passed    int
	Failed    int
	Min       time.Duration
	Avg       time.Duration
	Max       time.Duration
}
