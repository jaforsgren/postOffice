package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/configdir"
	"github.com/jaforsgren/postOffice/internal/postman"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	requestRecordsKey    = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keySavedResponse)}
	requestRecordsTabKey = tea.KeyMsg{Type: tea.KeyTab}
	requestRecordsEscKey = tea.KeyMsg{Type: tea.KeyEsc}
)

// openRequestRecordsModel opens the request records of the first request, which has one
// history entry, one saved response and another request's history entry beside it.
func openRequestRecordsModel(t *testing.T) (Model, string) {
	t.Helper()
	t.Setenv(configdir.EnvVar, t.TempDir())
	m, item := selectFirstRequest(t, sizedTestModel())
	itemID := m.requestItemID(m.folderPathForCursor(), item.Name)
	_ = m.requestHistory.Add(historyEntryForItem(itemID, 0))
	_ = m.requestHistory.Add(historyEntryForItem("other", time.Second))
	if err := m.parser.SaveResponse(itemID, postman.SavedResponse{Status: "201 Created", StatusCode: 201, RequestMethod: "POST"}); err != nil {
		t.Fatal(err)
	}
	m, _ = pressKey(m, requestRecordsKey)
	return m, itemID
}

func TestRequestRecords_OpensHistoryAndSavedResponsesOfSelectedRequest(t *testing.T) {
	m, itemID := openRequestRecordsModel(t)

	if m.mode != ViewHistory || !m.requestRecordsOpen {
		t.Fatalf("mode = %v, open = %v; want the history box focused", m.mode, m.requestRecordsOpen)
	}
	if entries := m.visibleHistoryEntries(); len(entries) != 1 || entries[0].ItemID != itemID {
		t.Errorf("visible history = %v, want only %q", entries, itemID)
	}
	if len(m.savedResponses) != 1 {
		t.Errorf("saved responses = %d, want 1", len(m.savedResponses))
	}
	view := m.View()
	for _, want := range []string{"Request History:", "Saved Responses:", "201 Created", historySwitchHelp} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, historyDetailsHelp) {
		t.Errorf("view offers the details pane, which tab no longer toggles:\n%s", view)
	}
}

func TestRequestRecords_TabSwitchesBoxes(t *testing.T) {
	m, _ := openRequestRecordsModel(t)

	m, _ = pressKey(m, requestRecordsTabKey)
	if m.mode != ViewSavedResponses {
		t.Fatalf("mode = %v after tab, want ViewSavedResponses", m.mode)
	}
	if m.historySplitActive {
		t.Error("tab toggled the history details pane")
	}

	m, _ = pressKey(m, requestRecordsTabKey)
	if m.mode != ViewHistory {
		t.Errorf("mode = %v after second tab, want ViewHistory", m.mode)
	}
}

func TestRequestRecords_EnterOnSavedResponseReturnsToSavedBox(t *testing.T) {
	m, _ := openRequestRecordsModel(t)
	m, _ = pressKey(m, requestRecordsTabKey)

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.mode != ViewResponse || m.lastResponse.Status != "201 Created" {
		t.Fatalf("mode = %v, response = %v; want the saved response", m.mode, m.lastResponse)
	}

	m, _ = pressKey(m, requestRecordsEscKey)
	if m.mode != ViewSavedResponses || !m.requestRecordsOpen {
		t.Errorf("mode = %v, open = %v; want back in the saved box", m.mode, m.requestRecordsOpen)
	}
}

func TestRequestRecords_EscFromEitherBoxClosesBoth(t *testing.T) {
	for _, focusSaved := range []bool{false, true} {
		m, _ := openRequestRecordsModel(t)
		if focusSaved {
			m, _ = pressKey(m, requestRecordsTabKey)
		}

		m, _ = pressKey(m, requestRecordsEscKey)

		if m.mode != ViewRequests || m.requestRecordsOpen {
			t.Errorf("saved focused %v: mode = %v, open = %v; want the requests view", focusSaved, m.mode, m.requestRecordsOpen)
		}
	}
}

func TestRequestRecords_HistoryOpenedAfterwardsIsStandalone(t *testing.T) {
	m, _ := openRequestRecordsModel(t)
	m, _ = pressKey(m, requestRecordsEscKey)

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyCtrlY})
	if m.requestRecordsOpen {
		t.Fatal("ctrl+y opened the request records")
	}

	m, _ = pressKey(m, requestRecordsTabKey)
	if m.mode != ViewHistory || !m.historySplitActive {
		t.Errorf("mode = %v, split = %v; want tab to toggle the details pane", m.mode, m.historySplitActive)
	}
}

func TestRequestRecords_SavedResponseOfListedRequestJoinsSavedBox(t *testing.T) {
	m, itemID := openRequestRecordsModel(t)

	m = m.saveResponse("other", postman.SavedResponse{Status: "200 OK"})
	if len(m.savedResponses) != 1 {
		t.Fatalf("saved responses = %d after saving another request's, want 1", len(m.savedResponses))
	}

	m = m.saveResponse(itemID, postman.SavedResponse{Status: "200 OK"})
	if len(m.savedResponses) != 2 {
		t.Errorf("saved responses = %d, want 2", len(m.savedResponses))
	}
}

func TestRequestRecords_OnFolderKeepsRequestsView(t *testing.T) {
	m := sizedTestModel()
	for i, item := range m.currentItems {
		if item.IsFolder() {
			m.cursor = i
			break
		}
	}

	m, _ = pressKey(m, requestRecordsKey)

	if m.mode != ViewRequests || m.requestRecordsOpen {
		t.Errorf("mode = %v, open = %v; want the requests view", m.mode, m.requestRecordsOpen)
	}
}

func TestRequestRecords_FillsTerminalWithEitherBoxFocused(t *testing.T) {
	m, _ := openRequestRecordsModel(t)
	m.width, m.height = layoutTestWidth, layoutTestHeight

	for _, focused := range []ViewState{ViewHistory, ViewSavedResponses} {
		m.mode = focused
		lines := strings.Split(m.View(), "\n")
		if len(lines) != m.height {
			t.Errorf("%v focused: %d rows, want %d", focused, len(lines), m.height)
		}
		for i, line := range lines {
			if width := lipgloss.Width(line); width > m.width {
				t.Errorf("%v focused: row %d is %d wide, want at most %d", focused, i, width, m.width)
				break
			}
		}
	}
}

func typeCommandInput(t *testing.T, m Model, text string) Model {
	t.Helper()
	m.commandInput.SetValue(text)
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	return m
}

func TestSavedResponseComment_KeyPrefillsCommandBarWithCurrentComment(t *testing.T) {
	m, _ := openRequestRecordsModel(t)
	m, _ = pressKey(m, requestRecordsTabKey)
	m.savedResponses[0].Comment = "happy path"

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(commentSavedResponseKey)})

	if !m.commandMode || m.commandInput.Value() != commentCommandName+" happy path" {
		t.Errorf("command mode = %v, input = %q; want :%s with the comment", m.commandMode, m.commandInput.Value(), commentCommandName)
	}
}

func TestSavedResponseComment_SavesShowsAndRemovesComment(t *testing.T) {
	m, itemID := openRequestRecordsModel(t)
	m, _ = pressKey(m, requestRecordsTabKey)
	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(commentSavedResponseKey)})

	m = typeCommandInput(t, m, commentCommandName+" created with  defaults")

	stored, _ := m.parser.GetSavedResponses(itemID)
	if stored[0].Comment != "created with  defaults" || m.savedResponses[0].Comment != stored[0].Comment {
		t.Fatalf("stored = %q, listed = %q; want the typed comment", stored[0].Comment, m.savedResponses[0].Comment)
	}
	if view := m.View(); !strings.Contains(view, notePrefix+"created with  defaults") {
		t.Errorf("saved box missing the comment:\n%s", view)
	}

	m, _ = pressKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(commentSavedResponseKey)})
	m = typeCommandInput(t, m, commentCommandName+" ")

	stored, _ = m.parser.GetSavedResponses(itemID)
	if stored[0].Comment != "" || m.savedResponses[0].Comment != "" {
		t.Errorf("stored = %q, listed = %q; want the comment removed", stored[0].Comment, m.savedResponses[0].Comment)
	}
}

func TestSavedResponseComment_OutsideSavedBoxChangesNothing(t *testing.T) {
	m, itemID := openRequestRecordsModel(t)

	m, _ = m.commandRegistry.ExecuteCommand(m, commentCommandName, []string{"stray"})

	stored, _ := m.parser.GetSavedResponses(itemID)
	if stored[0].Comment != "" || m.statusMessage != errNoSavedResponse.Error() {
		t.Errorf("stored = %q, status = %q; want no comment and %q", stored[0].Comment, m.statusMessage, errNoSavedResponse)
	}
}
