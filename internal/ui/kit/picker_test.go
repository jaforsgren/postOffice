package kit

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const pickerTestNoMatch = "Nothing matches."

func testPicker() *Picker[string] {
	p := NewPicker(PickerStyles{}, PickerConfig[string]{
		Title:       "Find file",
		NoMatch:     pickerTestNoMatch,
		Label:       func(s string) string { return s },
		Detail:      func(s string) string { return "+1 -0" },
		DetailWidth: 5,
	})
	p.SetSize(120, 40)
	return p
}

var pickerTestItems = []string{"internal/ui/app.go", "internal/provider/azuredevops/client.go", "README.md"}

func typeIntoPicker(p *Picker[string], text string) {
	for _, r := range text {
		p.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestPicker_ListsEveryItemWithTheGivenOneSelected(t *testing.T) {
	p := testPicker()
	p.Activate(pickerTestItems, 2)

	if item, index, ok := p.Selected(); !ok || index != 2 || item != "README.md" {
		t.Errorf("selected %q at %d", item, index)
	}
	view := ansi.Strip(p.View())
	for _, want := range []string{"Find file", "3/3", "internal/ui/app.go", "+1 -0"} {
		if !strings.Contains(view, want) {
			t.Errorf("expected %q in:\n%s", want, view)
		}
	}
	if lipgloss.Height(p.View()) != 40 {
		t.Errorf("expected the modal centred in the whole area, got %d rows", lipgloss.Height(p.View()))
	}
}

func TestPicker_FuzzyMatchesPicksAndCancels(t *testing.T) {
	p := testPicker()
	p.Activate(pickerTestItems, 0)

	typeIntoPicker(p, "azcli")
	if _, index, ok := p.Selected(); !ok || index != 1 {
		t.Fatalf("expected the fuzzy match on the client, got %d", index)
	}
	if action, _ := p.HandleKey(tea.KeyMsg{Type: tea.KeyEnter}); action != PickerActionPick {
		t.Error("expected enter to pick")
	}

	typeIntoPicker(p, "zzz")
	if _, _, ok := p.Selected(); ok || !strings.Contains(p.View(), pickerTestNoMatch) {
		t.Error("expected no match")
	}
	if action, _ := p.HandleKey(tea.KeyMsg{Type: tea.KeyEnter}); action != PickerActionNone {
		t.Error("expected enter to do nothing without a match")
	}
	if action, _ := p.HandleKey(tea.KeyMsg{Type: tea.KeyEsc}); action != PickerActionCancel {
		t.Error("expected esc to cancel")
	}
	p.Deactivate()
	if p.IsActive() || p.View() != "" {
		t.Error("expected a closed picker to render nothing")
	}
}

func TestPicker_MovesThroughTheResults(t *testing.T) {
	p := testPicker()
	p.Activate(pickerTestItems, 0)
	typeIntoPicker(p, "in")

	p.HandleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	_, second, _ := p.Selected()
	p.HandleKey(tea.KeyMsg{Type: tea.KeyCtrlP})
	_, first, _ := p.Selected()
	if first == second {
		t.Error("expected ctrl+n and ctrl+p to move between the matches")
	}
}

func TestPicker_IsWideAndKeepsTheEndOfLongLabels(t *testing.T) {
	long := strings.Repeat("deeply/nested/", 12) + "important_file.go"
	p := testPicker()
	p.SetSize(150, 40)
	p.Activate([]string{long}, 0)
	typeIntoPicker(p, "important")

	view := ansi.Strip(p.View())
	if !strings.Contains(view, TruncationMarker) || !strings.Contains(view, "nested/important_file.go") {
		t.Errorf("expected the start cut and the file name kept, got:\n%s", view)
	}
	boxWidth := 0
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "╭") {
			boxWidth = lipgloss.Width(strings.TrimSpace(line))
		}
	}
	if boxWidth != 150*PickerWidthPercent/percentScale {
		t.Errorf("expected the box to take %d%% of the width, got %d", PickerWidthPercent, boxWidth)
	}
}

func TestShiftMatches_FollowsTheCut(t *testing.T) {
	got := shiftMatches([]int{0, 18, 20}, 18)
	if len(got) != 2 || got[0] != 3 || got[1] != 5 {
		t.Errorf("expected cut positions dropped and the rest moved after the marker, got %v", got)
	}
}

func TestHighlightMatches_KeepsTheText(t *testing.T) {
	if got := ansi.Strip(testPicker().highlightMatches("app.go", []int{0, 4}, lipgloss.NewStyle())); got != "app.go" {
		t.Errorf("expected the text unchanged, got %q", got)
	}
}
