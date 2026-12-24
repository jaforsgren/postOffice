package kit

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestCommandBar_TypesAfterThePrefix(t *testing.T) {
	bar := NewCommandBar(CommandBarStyles{})
	bar.SetWidth(40)
	bar.Activate()
	bar.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pr")})

	if bar.Value() != ":pr" || bar.Input() != "pr" {
		t.Errorf("value = %q, input = %q", bar.Value(), bar.Input())
	}
	bar.Deactivate()
	if bar.IsActive() || bar.Value() != "" {
		t.Errorf("deactivated bar kept %q", bar.Value())
	}
}

func TestCommandBar_CompletionIsShownAndAccepted(t *testing.T) {
	bar := NewCommandBar(CommandBarStyles{})
	bar.SetWidth(40)
	bar.Activate()
	bar.SetInput("pi")
	bar.SetCompletion("pipelines")

	if !strings.Contains(bar.View(), "pelines") {
		t.Errorf("view %q lacks the rest of the completion", bar.View())
	}
	if !bar.AcceptCompletion() || bar.Input() != "pipelines" {
		t.Errorf("input after accepting = %q", bar.Input())
	}
	if bar.AcceptCompletion() {
		t.Error("accepted a completion twice")
	}
}

func TestCommandBar_KeepsItsRowWhileInactive(t *testing.T) {
	bar := NewCommandBar(CommandBarStyles{})
	bar.SetWidth(40)
	if got := lipgloss.Height(bar.View()); got != CommandBarHeight {
		t.Errorf("height = %d, want %d", got, CommandBarHeight)
	}
}
