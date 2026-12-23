package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNavigationHelp_ListsNavigationBindingsOnly(t *testing.T) {
	registry := NewCommandRegistry()

	help := registry.NavigationHelp(ViewCollections)
	if !strings.Contains(help, "j/k: navigate") || !strings.Contains(help, ":: command") {
		t.Errorf("navigation help lacks the navigation keys: %q", help)
	}
	for _, shortcut := range registry.GetContextualShortcuts(ViewCollections) {
		if strings.Contains(shortcut, "<j/k>") {
			t.Errorf("top bar shortcuts list the navigation key %q", shortcut)
		}
	}
	if shortcuts := strings.Join(registry.GetContextualShortcuts(ViewCollections), " "); !strings.Contains(shortcuts, "<"+keyOpenEditor+">") {
		t.Errorf("top bar shortcuts lack the editor action: %q", shortcuts)
	}
}

func TestHandleKey_SkipsUnavailableBindings(t *testing.T) {
	m := newTestModel(t, withState(ViewRequests))

	_, _, handled := m.commandRegistry.HandleKey(m, splitFocusInKey)
	if handled {
		t.Error("focusing a split pane should not be available while the split view is closed")
	}

	m.splitViewActive = true
	focused, _, handled := m.commandRegistry.HandleKey(m, splitFocusInKey)
	if !handled || focused.splitFocus != splitPaneInfo {
		t.Errorf("expected → to focus the info pane, handled=%v focus=%v", handled, focused.splitFocus)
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
