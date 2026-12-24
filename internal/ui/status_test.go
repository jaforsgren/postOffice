package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/logger"
)

func TestStatusClear_IgnoresAnOlderMessagesTick(t *testing.T) {
	m := newTestModel(t)
	m.setStatus("first")
	stale := statusClearMsg{generation: m.statusGeneration}
	m.setStatus("second")

	m = m.clearStatus(stale)
	if m.statusMessage != "second" {
		t.Errorf("a stale tick cleared %q", m.statusMessage)
	}

	m = m.clearStatus(statusClearMsg{generation: m.statusGeneration})
	if m.statusMessage != "" {
		t.Errorf("the current tick left %q", m.statusMessage)
	}
}

func TestSetError_LogsAndShowsTheError(t *testing.T) {
	m := newTestModel(t)
	m.setError("Save", errors.New("disk full"))

	if !m.statusIsError || m.statusMessage != "Save: disk full" {
		t.Errorf("status %q (error %v), want the error shown", m.statusMessage, m.statusIsError)
	}
	logs := logger.GetLogs()
	if last := logs[len(logs)-1]; last.Level != logger.LevelError || !strings.Contains(last.Message, "disk full") {
		t.Errorf("last log entry %+v, want the error", last)
	}
}

func TestUpdate_SchedulesTheClearingOfANewStatus(t *testing.T) {
	scheduled := -1
	original := scheduleStatusClear
	scheduleStatusClear = func(generation int) tea.Cmd {
		scheduled = generation
		return nil
	}
	t.Cleanup(func() { scheduleStatusClear = original })

	m := newTestModel(t, withState(ViewCollections))
	updated, _ := m.Update(runes(keyToggleTopBar))

	if got := updated.(Model).statusGeneration; scheduled != got {
		t.Errorf("scheduled a clear for generation %d, want %d", scheduled, got)
	}
}
