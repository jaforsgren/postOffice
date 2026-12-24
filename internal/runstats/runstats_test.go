package runstats

import (
	"testing"
	"time"
)

func TestSummarize_CountsOutcomesAndDurationSpread(t *testing.T) {
	outcomes := []Outcome{
		{Duration: 30 * time.Millisecond},
		{Duration: 10 * time.Millisecond, Failed: true},
		{Duration: 20 * time.Millisecond},
	}

	got := Summarize(5, outcomes)

	want := Summary{
		Planned:   5,
		Completed: 3,
		Passed:    2,
		Failed:    1,
		Min:       10 * time.Millisecond,
		Avg:       20 * time.Millisecond,
		Max:       30 * time.Millisecond,
	}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestSummarize_NothingCompleted(t *testing.T) {
	got := Summarize(3, nil)

	if got != (Summary{Planned: 3}) {
		t.Errorf("Summarize = %+v, want only the planned count", got)
	}
}
