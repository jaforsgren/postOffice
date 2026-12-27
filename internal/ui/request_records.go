package ui

import (
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/postman"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// The request records view shows one request's history and its saved responses as two
// stacked boxes. The focused box is the mode: ViewHistory or ViewSavedResponses.
const (
	// requestRecordsSwitchKey takes the history's details pane key, which the boxes leave no room for.
	requestRecordsSwitchKey = keyToggleSidePane

	requestRecordsTitle = "History & Saved Responses"

	// savedResponsesHeaderLines is the title line plus the blank line below it.
	savedResponsesHeaderLines = 2

	// commentSavedResponseKey notes a saved response like choiceNoteKey notes a variable choice.
	commentSavedResponseKey = choiceNoteKey
	commentCommandName      = "comment"
	commentCommandAlias     = "cm"

	savedResponsesHelp = keyEnter + ": view | " + commentSavedResponseKey + ": comment | " + keyDelete + ": delete | " +
		requestRecordsSwitchKey + ": history | esc: back"
	historySwitchHelp  = requestRecordsSwitchKey + ": saved responses"
	historyDetailsHelp = keyToggleSidePane + ": details"
)

var errNoStepRequest = errors.New("select a request step: a folder step sends no request of its own")

// handleRequestRecordsKey opens the selected request's history and saved responses.
func handleRequestRecordsKey(m Model) (Model, tea.Cmd) {
	item, ok := m.selectedItem()
	if !ok || !item.IsRequest() {
		m.setStatus("Select a request to view its history and saved responses")
		return m, nil
	}
	return m.openRequestRecords(m.requestItemID(m.folderPathForCursor(), item.Name), item.Name), nil
}

// handleStepRequestRecordsKey opens the history and saved responses of the selected step's request.
func handleStepRequestRecordsKey(m Model) (Model, tea.Cmd) {
	step, ok := m.selectedWorkflowStep()
	if !ok || step.IsFolder() {
		return m, m.setStatus(errNoStepRequest.Error())
	}
	return m.openRequestRecords(m.workflowStepItemID(step.Request), postman.ItemPathName(step.Request)), nil
}

// handleSaveStepResponseKey saves the selected step's latest response as a saved response of its request.
func handleSaveStepResponseKey(m Model) (Model, tea.Cmd) {
	step, ok := m.selectedWorkflowStep()
	if !ok || step.IsFolder() {
		return m, m.setStatus(errNoStepRequest.Error())
	}
	response, _ := m.selectedStepResponse()
	if response == nil {
		return m, m.setStatus("No response to save: the step hasn't sent its request")
	}
	return m.saveResponse(m.workflowStepItemID(step.Request), newSavedResponse(response, time.Now())), nil
}

// openRequestRecords shows the history and saved responses of the request itemID names.
func (m Model) openRequestRecords(itemID, itemName string) Model {
	responses, err := m.parser.GetSavedResponses(itemID)
	if err != nil {
		m.setError("Load saved responses", err)
		return m
	}

	m, _ = m.openScopedRequestHistory(requestHistoryScope{itemID: itemID, itemName: itemName})
	m.requestRecordsOpen = true
	m.historySplitActive = false
	m.savedResponses = responses
	m.savedResponseItemID = itemID
	m.savedResponseCursor = 0
	m.setStatus(fmt.Sprintf("%s · %d saved response(s)", m.historyCountStatus(), len(responses)))
	return m
}

func (m Model) isRequestRecordsBoxFocused() bool {
	return m.requestRecordsOpen && (m.mode == ViewHistory || m.mode == ViewSavedResponses)
}

func (m Model) isHistorySidePaneAvailable() bool {
	return !m.requestRecordsOpen
}

// switchRequestRecordsBox moves focus to the other box.
func (m Model) switchRequestRecordsBox() Model {
	if m.mode == ViewHistory {
		m.mode = ViewSavedResponses
		m.setStatus(fmt.Sprintf("%d saved response(s)", len(m.savedResponses)))
		return m
	}
	m.mode = ViewHistory
	m.setStatus(m.historyCountStatus())
	return m
}

// closeRequestRecords returns to where the history or the request records were opened from.
func (m Model) closeRequestRecords() Model {
	m.requestRecordsOpen = false
	m.mode = m.historyReturnMode
	if m.mode == viewUnset {
		m.mode = ViewRequests
	}
	return m
}

func (m Model) renderRequestRecordsView() string {
	layout := m.calculateRequestSplitLayout()
	width := m.width - windowWidthInset
	innerWidth := paneInnerWidth(width)

	historyBox := renderSplitPane(
		strings.Join(m.buildHistoryListLines(innerWidth, paneInnerHeight(layout.infoHeight)), "\n"),
		width, layout.infoHeight, m.requestRecordsBorderColor(ViewHistory),
	)
	savedBox := renderSplitPane(
		strings.Join(m.buildSavedResponseLines(innerWidth, paneInnerHeight(layout.responseHeight)), "\n"),
		width, layout.responseHeight, m.requestRecordsBorderColor(ViewSavedResponses),
	)
	return lipgloss.JoinVertical(lipgloss.Left, historyBox, savedBox)
}

func (m Model) requestRecordsBorderColor(box ViewState) lipgloss.Color {
	if m.mode == box {
		return ColorFocus
	}
	return ColorWindow
}

// buildSavedResponseLines lays out the saved responses' heading and the rows that fit in
// height rows, each cut to width so it takes exactly one row.
func (m Model) buildSavedResponseLines(width, height int) []string {
	heading := historyTitleStyle.Render(fmt.Sprintf("Saved Responses: %s (%d)", m.requestHistoryScope.itemName, len(m.savedResponses)))
	lines := []string{heading + " " + historyDimStyle.Render("("+savedResponsesHelp+")"), ""}

	if len(m.savedResponses) == 0 {
		lines = append(lines, historyDimStyle.Render("No saved responses for this request."))
	}
	startIdx, endIdx := calculateVisibleWindow(m.savedResponseCursor, len(m.savedResponses), height-savedResponsesHeaderLines)
	for i := startIdx; i < endIdx; i++ {
		saved := m.savedResponses[i]
		statusStyle := SuccessStyle
		if saved.StatusCode < nethttp.StatusOK || saved.StatusCode >= nethttp.StatusMultipleChoices {
			statusStyle = historyErrorStyle
		}
		marker := historyNoCursor
		if i == m.savedResponseCursor {
			marker = historySelectedStyle.Render(historyCursorMarker)
		}
		cells := []string{
			saved.SavedAt.Format(timestampLayout),
			statusStyle.Render(fitColumn(saved.Status, historyStatusWidth)),
			historyDimStyle.Render(fitColumn(formatHistoryDuration(saved.DurationMS), historyDurationWidth)),
		}
		if saved.Comment != "" {
			cells = append(cells, historyDimStyle.Render(notePrefix+saved.Comment))
		}
		cells = append(cells, historyDimStyle.Render(saved.RequestMethod+" "+saved.RequestURL))
		lines = append(lines, marker+strings.Join(cells, strings.Repeat(" ", historyColumnGap)))
	}

	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, historyTruncation)
	}
	return lines
}

var errNoSavedResponse = errors.New("no saved response selected")

func (m Model) selectedSavedResponse() (postman.SavedResponse, bool) {
	if m.mode != ViewSavedResponses || m.savedResponseCursor >= len(m.savedResponses) {
		return postman.SavedResponse{}, false
	}
	return m.savedResponses[m.savedResponseCursor], true
}

// savedResponseCommentSuffix is the comment of saved as it follows a status message.
func savedResponseCommentSuffix(saved postman.SavedResponse) string {
	if saved.Comment == "" {
		return ""
	}
	return "  " + notePrefix + saved.Comment
}

// handleCommentSavedResponseKey opens the command bar on :comment with the current comment to edit.
func handleCommentSavedResponseKey(m Model) (Model, tea.Cmd) {
	saved, ok := m.selectedSavedResponse()
	if !ok {
		return m, m.setStatus(errNoSavedResponse.Error())
	}
	m.commandMode = true
	m.commandInput.SetValue(commentCommandName + " " + saved.Comment)
	m.commandInput.CursorEnd()
	return m, m.commandInput.Focus()
}

func handleCommentCommand(m Model, args []string) (Model, tea.Cmd) {
	if _, ok := m.selectedSavedResponse(); !ok {
		return m, m.setStatus(errNoSavedResponse.Error())
	}
	comment := strings.TrimSpace(strings.Join(args, " "))
	if err := m.parser.SetSavedResponseComment(m.savedResponseItemID, m.savedResponseCursor, comment); err != nil {
		return m, m.setError("Comment saved response", err)
	}
	m.savedResponses[m.savedResponseCursor].Comment = comment
	if comment == "" {
		return m, m.setStatus("Comment removed")
	}
	return m, m.setStatus("Commented: " + comment)
}
