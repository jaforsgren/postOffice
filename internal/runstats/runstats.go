package runstats

import "time"

// Summarize totals the outcomes of the runs completed out of planned.
func Summarize(planned int, outcomes []Outcome) Summary {
	summary := Summary{Planned: planned, Completed: len(outcomes)}
	if len(outcomes) == 0 {
		return summary
	}
	summary.Min = outcomes[0].Duration
	var total time.Duration
	for _, outcome := range outcomes {
		if outcome.Failed {
			summary.Failed++
		} else {
			summary.Passed++
		}
		total += outcome.Duration
		summary.Min = min(summary.Min, outcome.Duration)
		summary.Max = max(summary.Max, outcome.Duration)
	}
	summary.Avg = total / time.Duration(len(outcomes))
	return summary
}
