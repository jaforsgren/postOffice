package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/jaforsgren/postOffice/internal/logger"
)

func TestLogsView_ShowsTheSessionLogWithErrorsMarked(t *testing.T) {
	if err := logger.Init(""); err != nil {
		t.Fatal(err)
	}
	logger.Log("read %s", "a.json")
	logger.LogError("Save", "a.json", errors.New("disk full"))

	lines := sessionLogLines(testTerminalWidth)
	if len(lines) != 2 || lines[0].Error || !lines[1].Error {
		t.Fatalf("log lines = %+v, want an info line then an error line", lines)
	}

	m := newTestModel(t, withState(ViewCollections))
	m, _ = handleLogsCommand(m, nil)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "read a.json") || !strings.Contains(view, "disk full") {
		t.Errorf("the logs view lacks the entries:\n%s", view)
	}

	m = pressKeys(t, m, runes(keyQuit))
	if m.mode != ViewCollections || m.logView.IsActive() {
		t.Errorf("q should close the logs, got mode %v active %v", m.mode, m.logView.IsActive())
	}
}
