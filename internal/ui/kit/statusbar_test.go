package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestStatusBar_RendersMessageOverHelpInItsHeight(t *testing.T) {
	bar := NewStatusBar(StatusBarStyles{})
	bar.SetWidth(20)
	bar.SetMessage(strings.Repeat("long message ", 5), true)

	view := bar.View(strings.Repeat("help ", 10))
	if got := lipgloss.Height(view); got != StatusBarHeight {
		t.Fatalf("height = %d, want %d", got, StatusBarHeight)
	}
	for _, line := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(line); w > 20 {
			t.Errorf("line %q is %d wide", line, w)
		}
	}
	if !bar.IsError() || !strings.HasPrefix(bar.Message(), "long message") {
		t.Errorf("message = %q, error = %v", bar.Message(), bar.IsError())
	}
}

func TestStatusBar_ClearMessage(t *testing.T) {
	bar := NewStatusBar(StatusBarStyles{})
	bar.SetMessage("boom", true)
	bar.ClearMessage()
	if bar.Message() != "" || bar.IsError() {
		t.Errorf("message = %q, error = %v", bar.Message(), bar.IsError())
	}
}

func TestStatusBar_ClearIfCurrentSparesANewerMessage(t *testing.T) {
	bar := NewStatusBar(StatusBarStyles{})
	bar.SetMessage("first", false)
	first := bar.Generation()
	bar.SetMessage("second", false)

	bar.ClearIfCurrent(first)
	if bar.Message() != "second" {
		t.Errorf("a stale clear wiped %q", bar.Message())
	}
	bar.ClearIfCurrent(bar.Generation())
	if bar.Message() != "" {
		t.Errorf("message = %q, want it cleared", bar.Message())
	}
}
