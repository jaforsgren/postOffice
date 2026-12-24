package workflow

import (
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/runstats"
)

// ranStep is a step of iteration that ran from start to finish, offsets from base.
func ranStep(iteration int, status string, base time.Time, start, finish time.Duration) *StepState {
	return &StepState{Iteration: iteration, Status: status, StartedAt: base.Add(start), FinishedAt: base.Add(finish)}
}

func TestIterationOutcomes_SpansEachIterationsSteps(t *testing.T) {
	base := time.Now()
	state := ExecutionState{
		Status:     StatusFailed,
		Iteration:  2,
		Iterations: 2,
		Steps: []*StepState{
			ranStep(1, StatusSuccess, base, 0, 10*time.Millisecond),
			ranStep(1, StatusSuccess, base, 10*time.Millisecond, 30*time.Millisecond),
			ranStep(2, StatusFailed, base, 40*time.Millisecond, 45*time.Millisecond),
			{Iteration: 2, Status: StatusSkipped},
		},
	}

	got := state.IterationOutcomes()

	want := []runstats.Outcome{{Duration: 30 * time.Millisecond}, {Duration: 5 * time.Millisecond, Failed: true}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("IterationOutcomes = %+v, want %+v", got, want)
	}
}

func TestIterationOutcomes_LeavesOutTheUnfinishedIteration(t *testing.T) {
	base := time.Now()
	steps := []*StepState{
		ranStep(1, StatusSuccess, base, 0, 10*time.Millisecond),
		ranStep(2, StatusStopped, base, 20*time.Millisecond, 25*time.Millisecond),
	}

	for name, state := range map[string]ExecutionState{
		"running":   {Status: StatusRunning, Iteration: 2, Iterations: 3, Steps: steps},
		"cancelled": {Status: StatusStopped, Error: ErrRunCancelled.Error(), Iteration: 2, Iterations: 3, Steps: steps},
	} {
		if got := state.IterationOutcomes(); len(got) != 1 || got[0] != (runstats.Outcome{Duration: 10 * time.Millisecond}) {
			t.Errorf("%s: IterationOutcomes = %+v, want only the first iteration", name, got)
		}
	}
}

func TestIterationOutcomes_NoneBeforeTheFirstIterationCompletes(t *testing.T) {
	state := ExecutionState{Status: StatusRunning, Iteration: 1, Iterations: 3}

	if got := state.IterationOutcomes(); got != nil {
		t.Errorf("IterationOutcomes = %+v, want none", got)
	}
}
