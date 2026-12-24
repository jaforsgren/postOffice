package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNavigationHelp_ListsNavigationBindingsOnly(t *testing.T) {
	m := newTestModel(t, withState(ViewCollections))

	help := m.commandRegistry.NavigationHelp(ViewCollections)
	if !strings.Contains(help, "j/k: navigate") || !strings.Contains(help, ":: command") {
		t.Errorf("navigation help lacks the navigation keys: %q", help)
	}
	shortcuts := strings.Join(formatShortcuts(m.commandRegistry.GetContextualShortcuts(m)), " ")
	if strings.Contains(shortcuts, "<j/k>") {
		t.Errorf("top bar shortcuts list the navigation keys: %q", shortcuts)
	}
	if !strings.Contains(shortcuts, "<"+keyOpenEditor+">") {
		t.Errorf("top bar shortcuts lack the editor action: %q", shortcuts)
	}
}

func TestGetContextualShortcuts_ListsAvailableBindingsOnly(t *testing.T) {
	m := newTestModel(t, withState(ViewWorkflows))
	scrollKey := "<" + workflowPreviewDownKey + ">"

	if shortcuts := strings.Join(formatShortcuts(m.commandRegistry.GetContextualShortcuts(m)), " "); strings.Contains(shortcuts, scrollKey) {
		t.Errorf("side pane scrolling listed while the pane is closed: %q", shortcuts)
	}

	m.workflowPreviewOpen = true
	if shortcuts := strings.Join(formatShortcuts(m.commandRegistry.GetContextualShortcuts(m)), " "); !strings.Contains(shortcuts, scrollKey) {
		t.Errorf("side pane scrolling missing while the pane is open: %q", shortcuts)
	}
}

func TestResolve_FindsCommandsByAlias(t *testing.T) {
	registry := NewCommandRegistry()
	command, ok := registry.Resolve("q")
	if !ok || command.Name != "quit" {
		t.Errorf("Resolve(q) = %v, %v; want the quit command", command, ok)
	}
	if _, ok := registry.Resolve("no-such-command"); ok {
		t.Error("Resolve found an unknown command")
	}
}

func TestInputMode_KeepsKeysFromTheBindings(t *testing.T) {
	m := newTestModel(t, withState(ViewCollections))
	m.searchMode = true
	if !m.isInInputMode() {
		t.Fatal("search should be an input mode")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keyToggleTopBar)})
	if got := updated.(Model); got.topBarHidden != m.topBarHidden {
		t.Error("typing the top bar key into the search toggled the top bar")
	}
}

func TestColon_OpensCommandModeThroughTheRegistry(t *testing.T) {
	m := newTestModel(t, withState(ViewHelp))
	m = pressKeys(t, m, runes(":"))
	if !m.commandMode {
		t.Error("expected : to open command mode from help")
	}
}
