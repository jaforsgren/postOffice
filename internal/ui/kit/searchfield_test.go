package kit

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func typeInto(update func(tea.Msg) tea.Cmd, text string) {
	for _, r := range text {
		update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestSearchField_KeepsTheQueryAfterTyping(t *testing.T) {
	f := NewSearchField(FieldStyles{}, "")
	f.Activate()
	typeInto(f.Update, " Error ")
	f.Deactivate()

	if f.Query() != "Error" {
		t.Errorf("query = %q", f.Query())
	}
	if !f.Matches("an error happened") || f.Matches("all good") {
		t.Error("expected a case-insensitive match")
	}
	if view := f.View(3, 17); !strings.Contains(view, "Search: ") || !strings.Contains(view, "3/17") {
		t.Errorf("view = %q", view)
	}
	f.Clear()
	if f.Query() != "" || f.View(0, 0) != "" || f.Matches("error") {
		t.Error("expected a cleared search to match nothing and show nothing")
	}
}

func TestListFilter_MatchesAnyFieldCaseInsensitive(t *testing.T) {
	f := NewListFilter(FieldStyles{}, "")
	f.Activate()
	typeInto(f.Update, "API")

	if !f.Matches("web", "my-api-repo") {
		t.Error("expected match on second field")
	}
	if f.Matches("web", "frontend") {
		t.Error("expected no match")
	}
	if !strings.Contains(f.View(), "Filter: ") {
		t.Errorf("view = %q", f.View())
	}
}

func TestListFilter_EmptyMatchesEverything(t *testing.T) {
	f := NewListFilter(FieldStyles{}, "")
	if !f.Matches("anything") {
		t.Error("expected empty filter to match")
	}
}

func TestListFilter_ClearResetsTextAndDeactivates(t *testing.T) {
	f := NewListFilter(FieldStyles{}, "")
	f.Activate()
	typeInto(f.Update, "abc")

	f.Clear()

	if f.Text() != "" || f.IsActive() || f.View() != "" {
		t.Errorf("expected cleared inactive filter, got text=%q active=%v", f.Text(), f.IsActive())
	}
}
