package workflow

import (
	"time"

	"github.com/jaforsgren/postOffice/internal/runstats"
)

// IterationOutcomes is how each completed iteration of the run ended, in
// order: failed when any of its steps failed, lasting from its first step's
// start to its last step's finish (the workflow script's own time between
// steps included, the setup between iterations not). The iteration in
// progress, or the one a cancellation cut short, is left out.
func (s ExecutionState) IterationOutcomes() []runstats.Outcome {
	completed := s.Iteration
	if s.Status == StatusRunning || s.Error == ErrRunCancelled.Error() {
		completed--
	}
	if completed <= 0 {
		return nil
	}

	outcomes := make([]runstats.Outcome, completed)
	starts := make([]time.Time, completed)
	finishes := make([]time.Time, completed)
	for _, ss := range s.Steps {
		index := ss.Iteration - 1
		if index < 0 || index >= completed {
			continue
		}
		if ss.Status == StatusFailed {
			outcomes[index].Failed = true
		}
		if ss.StartedAt.IsZero() {
			continue
		}
		if starts[index].IsZero() || ss.StartedAt.Before(starts[index]) {
			starts[index] = ss.StartedAt
		}
		if ss.FinishedAt.After(finishes[index]) {
			finishes[index] = ss.FinishedAt
		}
	}
	for index := range outcomes {
		if !starts[index].IsZero() {
			outcomes[index].Duration = finishes[index].Sub(starts[index])
		}
	}
	return outcomes
}
