package ui

import (
	"strings"
	"testing"

	"github.com/jaforsgren/postOffice/internal/configdir"
	"github.com/jaforsgren/postOffice/internal/engine"
	"github.com/jaforsgren/postOffice/internal/history"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const (
	stepRecordsWorkflowName = "TEST run"
	stepRecordsRequestPath  = "policies/TEST/cleanup"
)

var saveStepResponseKeyMsg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(saveResponseKey)}

// stepRecordsTestModel is the workflows tree with the cursor on the cleanup step, its saved
// responses kept in a scratch config directory.
func stepRecordsTestModel(t *testing.T) Model {
	t.Helper()
	t.Setenv(configdir.EnvVar, t.TempDir())
	m := workflowTreeTestModel(t)
	m, _ = pressKey(m, treeExpandKeyMsg)
	return cursorOnTreeRow(t, m, "cleanup")
}

// sendStepRequest delivers the report of the cleanup step sending its request during a run.
func sendStepRequest(m Model) Model {
	m.workflowState.WorkflowName = stepRecordsWorkflowName
	m.workflowChan = make(chan workflowProgressMsg)
	updated, _ := m.Update(workflowProgressMsg{Sent: &workflow.SentRequest{
		RequestPath: stepRecordsRequestPath,
		ItemName:    "cleanup",
		Result: engine.Result{
			Protocol: history.ProtocolHTTP,
			Response: &internalhttp.Response{StatusCode: 200, Status: "200 OK", RequestMethod: "GET"},
		},
	}})
	return updated.(Model)
}

func TestWorkflowSentRequest_IsRecordedInHistoryUnderItsWorkflow(t *testing.T) {
	m := sendStepRequest(stepRecordsTestModel(t))

	entries := m.requestHistory.Entries()
	if len(entries) != 1 {
		t.Fatalf("history = %d entries, want 1", len(entries))
	}
	entry := entries[0]
	if entry.ItemID != m.workflowStepItemID(stepRecordsRequestPath) || entry.Workflow != stepRecordsWorkflowName {
		t.Errorf("entry = %q from workflow %q, want %q from %q", entry.ItemID, entry.Workflow, m.workflowStepItemID(stepRecordsRequestPath), stepRecordsWorkflowName)
	}
	if flags := ansi.Strip(m.historyEntryFlags(entry)); !strings.Contains(flags, historyWorkflowMarker) {
		t.Errorf("flags = %q, want the workflow marker", flags)
	}
	if lines := ansi.Strip(strings.Join(historyEntryHeaderLines(entry), "\n")); !strings.Contains(lines, stepRecordsWorkflowName) {
		t.Errorf("details miss the workflow:\n%s", lines)
	}
}

func TestStepRequestRecords_ShowStepRequestAndReturnToWorkflows(t *testing.T) {
	m := sendStepRequest(stepRecordsTestModel(t))

	m, _ = pressKey(m, requestRecordsKey)

	if m.mode != ViewHistory || !m.requestRecordsOpen || m.requestHistoryScope.itemName != "cleanup" {
		t.Fatalf("mode = %v, open = %v, scope = %q; want cleanup's records", m.mode, m.requestRecordsOpen, m.requestHistoryScope.itemName)
	}
	if got := len(m.visibleHistoryEntries()); got != 1 {
		t.Errorf("visible history = %d, want the step's run", got)
	}

	m, _ = pressKey(m, requestRecordsEscKey)
	if m.mode != ViewWorkflows {
		t.Errorf("mode = %v after esc, want ViewWorkflows", m.mode)
	}
}

func TestSaveStepResponse_SavesStepsLatestResponse(t *testing.T) {
	m := stepRecordsTestModel(t)
	itemID := m.workflowStepItemID(stepRecordsRequestPath)
	m.requestExecutions[itemID] = &RequestExecution{Response: &internalhttp.Response{StatusCode: 201, Status: "201 Created"}}

	m, _ = pressKey(m, saveStepResponseKeyMsg)

	saved, err := m.parser.GetSavedResponses(itemID)
	if err != nil || len(saved) != 1 || saved[0].Status != "201 Created" {
		t.Errorf("saved = %v (%v), want the step's 201 response", saved, err)
	}
}

func TestSaveStepResponse_WithoutResponseExplains(t *testing.T) {
	m := stepRecordsTestModel(t)

	m, _ = pressKey(m, saveStepResponseKeyMsg)

	if saved, _ := m.parser.GetSavedResponses(m.workflowStepItemID(stepRecordsRequestPath)); len(saved) != 0 {
		t.Errorf("saved = %v, want nothing", saved)
	}
	if !strings.Contains(m.statusMessage, "No response") {
		t.Errorf("status = %q, want why nothing was saved", m.statusMessage)
	}
}

func TestStepRecordKeys_OnFolderStepExplain(t *testing.T) {
	for _, key := range []tea.KeyMsg{requestRecordsKey, saveStepResponseKeyMsg} {
		m := cursorOnTreeRow(t, stepRecordsTestModel(t), "invite")

		m, _ = pressKey(m, key)

		if m.mode != ViewWorkflows || m.statusMessage != errNoStepRequest.Error() {
			t.Errorf("%s: mode = %v, status = %q; want %q in Workflows", key, m.mode, m.statusMessage, errNoStepRequest)
		}
	}
}
