package ui

import (
	"testing"

	"github.com/jaforsgren/postOffice/internal/history"
)

const (
	testTerminalWidth  = 160
	testTerminalHeight = 50
)

type testModelOption func(*Model)

// withState opens the model in state.
func withState(state ViewState) testModelOption {
	return func(m *Model) { m.mode = state }
}

// newTestModel is a model with an empty parser and in-memory history, in a temp HOME and a fixed
// terminal size, so tests never read or write the real config.
func newTestModel(t *testing.T, opts ...testModelOption) Model {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	m := NewModel(createMockParser(), history.NewStore(""))
	m.width, m.height = testTerminalWidth, testTerminalHeight
	for _, opt := range opts {
		opt(&m)
	}
	return m
}
