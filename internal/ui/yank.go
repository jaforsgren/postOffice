package ui

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/jaforsgren/postOffice/internal/ui/kit"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
)

const (
	yankAllKey     = "a"
	yankBodyKey    = "b"
	yankRequestKey = "r"
	yankURLKey     = "y"
)

const yankPendingMessage = "yank: a request+response · b body · r curl/grpcurl · y url"

var (
	errYankNoRequest  = errors.New("select a request to copy")
	errYankNoResponse = errors.New("no response yet: send the request first")
)

var errNothingToOpen = errors.New("nothing to open: select a request")

// yankTarget is what a yank copies from. request is what yr/yy copy: the
// request as sent when a response view is open, else the selected request
// resolved with its variables. definition is the collection item, when known.
type yankTarget struct {
	request    postman.Item
	vars       []postman.VariableSource
	definition *postman.Item
	response   *http.Response
	// stepLogs is the workflow step run's log output when the target is a
	// workflow step; nil for requests run from the requests view.
	stepLogs []string
	model    Model
}

func (m Model) currentYankTarget() (yankTarget, error) {
	switch m.mode {
	case ViewResponse:
		if m.lastResponse == nil {
			if m.responsePanelItem != nil {
				return m.definitionYankTarget(*m.responsePanelItem), nil
			}
			return yankTarget{}, errYankNoResponse
		}
		return m.responseYankTarget(m.lastResponse, m.responsePanelItem), nil
	case ViewHistory:
		entry, ok := m.selectedHistoryEntry()
		if !ok {
			return yankTarget{}, errNoHistoryEntry
		}
		m.lastTestResult = nil
		return m.responseYankTarget(historyEntryResponse(entry), nil), nil
	case ViewInfo:
		if m.previousMode == ViewWorkflows && m.currentInfoItem != nil && m.currentInfoItem.IsRequest() {
			return m.workflowStepYankTarget(*m.currentInfoItem), nil
		}
		showsRequestInfo := m.previousMode == ViewRequests || m.previousMode == ViewWorkflows
		if !showsRequestInfo || m.currentInfoItem == nil || !m.currentInfoItem.IsRequest() {
			return yankTarget{}, errYankNoRequest
		}
		return m.definitionYankTarget(*m.currentInfoItem), nil
	}

	item, ok := m.selectedItem()
	if !ok || !item.IsRequest() {
		return yankTarget{}, errYankNoRequest
	}
	return m.definitionYankTarget(item), nil
}

// responseYankTarget targets the request response records as sent and
// response itself, with definition the collection item when known.
func (m Model) responseYankTarget(response *http.Response, definition *postman.Item) yankTarget {
	target := yankTarget{
		request:    sentRequestItem(response),
		response:   response,
		definition: definition,
		model:      m,
	}
	target.model.lastResponse = response
	return target
}

// definitionYankTarget targets a collection request and its latest response.
func (m Model) definitionYankTarget(item postman.Item) yankTarget {
	target := yankTarget{
		request:    item,
		vars:       m.variablesAt(m.requestsViewFolderPath()),
		definition: &item,
		model:      m,
	}
	if execution, exists := m.requestExecutions[m.requestsViewItemID(item)]; exists && execution.Response != nil {
		target.response = execution.Response
		target.model.lastResponse = execution.Response
		target.model.lastTestResult = execution.TestResult
	}
	return target
}

// workflowStepYankTarget targets the selected workflow step's request with
// its variables, and the response and logs of the step's latest run.
func (m Model) workflowStepYankTarget(item postman.Item) yankTarget {
	target := yankTarget{definition: &item, request: item, model: m}
	if step, ok := m.selectedWorkflowStep(); ok {
		if _, folderPath, err := m.resolveStepItem(step.Request); err == nil {
			target.vars = m.variablesAt(m.workflowViewPath(folderPath))
		}
		if ss := m.selectedRunStepState(); ss != nil {
			target.stepLogs = m.stepRunLogs(ss)
		}
	}
	// The step logs already hold the run's test results and console output.
	target.model.lastTestResult = nil
	target.response, _ = m.selectedStepResponse()
	target.model.lastResponse = target.response
	return target
}

// requestsViewFolderPath is the cursor's folder path in the requests view,
// also from the Info and Response views opened on top of it.
func (m Model) requestsViewFolderPath() []string {
	requestsView := m
	requestsView.mode = ViewRequests
	return requestsView.folderPathForCursor()
}

func (m Model) requestsViewItemID(item postman.Item) string {
	return m.requestItemID(m.requestsViewFolderPath(), item.Name)
}

// sentRequestItem rebuilds the request a response records as having been sent.
func sentRequestItem(response *http.Response) postman.Item {
	request := &postman.Request{
		Method: response.RequestMethod,
		URL:    postman.URL{Raw: response.RequestURL},
	}
	for _, key := range slices.Sorted(maps.Keys(response.RequestHeaders)) {
		request.Header = append(request.Header, postman.Header{Key: key, Value: response.RequestHeaders[key]})
	}
	if response.RequestBody != "" {
		request.Body = &postman.Body{Mode: "raw", Raw: response.RequestBody}
	}
	return postman.Item{Request: request}
}

func (t yankTarget) url() string {
	return postman.ResolveVariables(t.request.Request.URL.Raw, t.vars)
}

func (t yankTarget) curl() (string, string) {
	if t.request.IsGRPC() {
		return buildGRPCCurlCommand(t.request, t.vars), "grpcurl"
	}
	return buildCurlCommand(t.request.Request, t.vars), "curl"
}

// exchangeReport is the request as sent, the response, test results and
// console logs as plain text, as the response view shows them.
func (t yankTarget) exchangeReport() string {
	return plainText(t.model.buildResponseLines())
}

func plainText(lines []string) string {
	return ansi.Strip(strings.Join(lines, "\n")) + "\n"
}

// yankText returns the text the yank key copies and a label for the status line.
func (t yankTarget) yankText(key string) (string, string, error) {
	switch key {
	case yankURLKey:
		return t.url(), "URL", nil
	case yankRequestKey:
		text, kind := t.curl()
		return text, kind, nil
	case yankBodyKey:
		if t.response == nil {
			return "", "", errYankNoResponse
		}
		return t.response.Body, "response body", nil
	case yankAllKey:
		if t.response == nil {
			return "", "", errYankNoResponse
		}
		return t.exchangeReport(), "request and response", nil
	}
	return "", "", fmt.Errorf("unknown yank %q (%s)", keyYank+key, yankPendingMessage)
}

// handleYankPrefixKey starts a vim-style two-key yank: the next key picks what is copied, esc
// cancels.
func handleYankPrefixKey(m Model) (Model, tea.Cmd) {
	m.pendingPrefix = keyYank
	m.setStatus(yankPendingMessage)
	return m, nil
}

func (m Model) yank(key string) Model {
	target, err := m.currentYankTarget()
	if err != nil {
		return m.copyFailed(err)
	}
	text, label, err := target.yankText(key)
	if err != nil {
		return m.copyFailed(err)
	}
	return m.copyToClipboard(text, label)
}

// copyToClipboard reports "Copied <what>" once the text is on the clipboard, or why it is not.
func (m Model) copyToClipboard(text, what string) Model {
	if err := kit.CopyToClipboard(text); err != nil {
		return m.copyFailed(err)
	}
	m.setStatus(kit.CopiedMessage(what))
	return m
}

func (m Model) copyFailed(err error) Model {
	m.setError("Copy failed", err)
	return m
}

// requestReportViewFinishedMsg is sent when the editor showing a read-only
// report exits. Label names the report in the status line.
type requestReportViewFinishedMsg struct {
	TempFile string
	Label    string
	Err      error
}

const requestReportLabel = "request report"

// handleOpenRequestReportKey shows the request info, the exchange and its
// logs as Markdown in the editor, for searching and copying through large
// bodies. It is a snapshot: edits are discarded.
func handleOpenRequestReportKey(m Model) (Model, tea.Cmd) {
	target, err := m.currentYankTarget()
	if err != nil {
		m.setStatus(err.Error())
		return m, nil
	}
	report, err := target.markdownReport()
	if err != nil {
		m.setStatus(err.Error())
		return m, nil
	}

	return m.openReadOnlyReport(requestReportFilePattern, report, requestReportLabel)
}

// openReadOnlyReport shows content in the editor from a temp file matching
// pattern, removed when the editor exits.
func (m Model) openReadOnlyReport(pattern, content, label string) (Model, tea.Cmd) {
	tempFilePath, err := writeTempFile(pattern, content)
	if err != nil {
		m.setStatus(err.Error())
		return m, nil
	}
	return m, kit.OpenInEditor(tempFilePath, func(err error) tea.Msg {
		return requestReportViewFinishedMsg{TempFile: tempFilePath, Label: label, Err: err}
	})
}

func (m Model) applyVimRequestReport(msg requestReportViewFinishedMsg) Model {
	os.Remove(msg.TempFile)
	if msg.Err != nil {
		m.setStatus(fmt.Sprintf("Editor error: %v", msg.Err))
		return m
	}
	m.setStatus("Closed " + msg.Label)
	return m
}
