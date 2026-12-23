package tui

import (
	"strings"

	"github.com/jaforsgren/postOffice/internal/postman"
)

const (
	requestPanelNotSentMessage = "Not sent yet: " + runKey + " to send"
	requestPanelStatusMessage  = "Request info (" + runKey + " send, s save response, y copy, " + keyOpenReadOnly + " editor, q close)"
)

// openRequestPanel shows a request's definition and its latest exchange in
// one view. It is the Response view, so resend, save, copy and open in
// editor all work there.
func (m Model) openRequestPanel(item postman.Item) Model {
	itemID := m.requestItemID(m.folderPathForCursor(), item.Name)
	m.lastResponse, m.lastTestResult = nil, nil
	if execution, exists := m.requestExecutions[itemID]; exists {
		m.lastResponse = execution.Response
		m.lastTestResult = execution.TestResult
	}
	m.lastExecutedItemID = itemID
	m.responsePanelItem = &item
	m.viewingSavedResponse = false
	m.scrollOffset = 0
	m.previousMode = m.mode
	m.mode = ModeResponse

	m.configureViewport(&m.responseViewport, strings.Join(m.responseViewLines(), "\n"))
	m.statusMessage = requestPanelStatusMessage
	return m
}

// responseViewLines is the Response view's content: the exchange (response
// first), followed by the request's definition when the view was opened on
// a request.
func (m Model) responseViewLines() []string {
	if m.responsePanelItem == nil {
		return m.buildResponseLines()
	}

	lines := []string{subtleStyle.Render(requestPanelNotSentMessage)}
	if m.lastResponse != nil {
		lines = m.buildResponseLines()
	}

	infoModel := m
	infoModel.currentInfoItem = m.responsePanelItem
	infoModel.breadcrumb = m.requestsViewFolderPath()
	lines = append(lines, "")
	lines = append(lines, infoModel.unresolvedVariablesLines(m.responsePanelItem.Request, infoModel.breadcrumb)...)
	return append(lines, infoModel.buildItemDetailLines(m.viewportWidth())...)
}
