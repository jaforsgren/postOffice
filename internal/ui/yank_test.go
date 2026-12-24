package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/script"
	"github.com/jaforsgren/postOffice/internal/ui/kit"
)

const yankResponseBody = `{"ok":true}`

func modelWithCursorOn(t *testing.T, name string) Model {
	t.Helper()
	m := createTestModel()
	for i, item := range m.currentItems {
		if item.Name == name {
			m.cursor = i
			return m
		}
	}
	t.Fatalf("no item %q in the requests view", name)
	return m
}

func withExecutedResponse(m Model, name string) Model {
	m.requestExecutions[m.getRequestIdentifierByPath(m.collection.Info.Name, nil, name)] = &RequestExecution{
		Response: &http.Response{
			Status:         "200 OK",
			Body:           yankResponseBody,
			RequestMethod:  "POST",
			RequestURL:     "https://sent.example.com/api/create",
			RequestHeaders: map[string]string{"X-B": "2", "X-A": "1"},
		},
	}
	return m
}

func TestYankText_RequestsViewUsesSelectedRequest(t *testing.T) {
	target, err := modelWithCursorOn(t, formRequestName).currentYankTarget()
	if err != nil {
		t.Fatal(err)
	}

	url, _, _ := target.yankText(yankURLKey)
	if url != "https://example.com/api/create" {
		t.Errorf("expected the request URL, got %q", url)
	}
	curl, label, _ := target.yankText(yankRequestKey)
	if label != "curl" || !strings.Contains(curl, "-X POST") {
		t.Errorf("expected a POST curl, got %q (%s)", curl, label)
	}
	if _, _, err := target.yankText(yankBodyKey); !errors.Is(err, errYankNoResponse) {
		t.Errorf("expected errYankNoResponse before sending, got %v", err)
	}
}

func TestYankText_RequestsViewUsesLatestResponse(t *testing.T) {
	m := withExecutedResponse(modelWithCursorOn(t, formRequestName), formRequestName)
	target, _ := m.currentYankTarget()

	body, _, err := target.yankText(yankBodyKey)
	if err != nil || body != yankResponseBody {
		t.Errorf("expected the response body, got %q (%v)", body, err)
	}
	all, _, _ := target.yankText(yankAllKey)
	if !strings.Contains(all, "REQUEST") || !strings.Contains(all, "RESPONSE") || strings.Contains(all, "\x1b[") {
		t.Errorf("expected a plain request and response report, got %q", all)
	}
}

func TestYankText_ResponseViewUsesSentRequest(t *testing.T) {
	m := withExecutedResponse(modelWithCursorOn(t, formRequestName), formRequestName)
	m.lastResponse = m.requestExecutions[m.getRequestIdentifierByPath(m.collection.Info.Name, nil, formRequestName)].Response
	m.previousMode, m.mode = ViewRequests, ViewResponse
	target, _ := m.currentYankTarget()

	url, _, _ := target.yankText(yankURLKey)
	if url != "https://sent.example.com/api/create" {
		t.Errorf("expected the sent URL, got %q", url)
	}
	curl, _, _ := target.yankText(yankRequestKey)
	if strings.Index(curl, "X-A") > strings.Index(curl, "X-B") {
		t.Errorf("expected headers in sorted order, got %q", curl)
	}
}

func TestYankText_UnknownKey(t *testing.T) {
	target, _ := modelWithCursorOn(t, formRequestName).currentYankTarget()
	if _, _, err := target.yankText("z"); err == nil {
		t.Error("expected an error for an unknown yank")
	}
}

func TestCurrentYankTarget_FolderIsRejected(t *testing.T) {
	if _, err := modelWithCursorOn(t, "Test Folder").currentYankTarget(); !errors.Is(err, errYankNoRequest) {
		t.Errorf("expected errYankNoRequest, got %v", err)
	}
}

func TestCurrentYankTarget_InfoViewOverEnvironmentsIsRejected(t *testing.T) {
	m := modelWithCursorOn(t, formRequestName)
	item := m.currentItems[m.cursor]
	m.currentInfoItem = &item
	m.previousMode, m.mode = ViewEnvironments, ViewInfo

	if _, err := m.currentYankTarget(); !errors.Is(err, errYankNoRequest) {
		t.Errorf("expected errYankNoRequest, got %v", err)
	}
}

func TestMarkdownReport_HasHeadingsAndFencedSnippets(t *testing.T) {
	m := withExecutedResponse(modelWithCursorOn(t, formRequestName), formRequestName)
	target, _ := m.currentYankTarget()

	report, err := target.markdownReport()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# " + formRequestName,
		"## Definition",
		"## Sent request\n\n```http\nPOST https://sent.example.com/api/create\nX-A: 1\nX-B: 2\n```",
		"# " + formRequestName + "\n\n## Response\n\n**Status:** `",
		"```json\n{\n  \"ok\": true\n}\n```",
		"## curl\n\n```bash\ncurl",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("expected the report to contain %q, got:\n%s", want, report)
		}
	}
	if strings.Contains(report, "\x1b[") {
		t.Error("expected no terminal colour codes in the report")
	}
}

func TestMarkdownReport_ScriptsAndTestsAsSnippets(t *testing.T) {
	m := withExecutedResponse(modelWithCursorOn(t, formRequestName), formRequestName)
	m.currentItems[m.cursor].Events = []postman.Event{{Listen: "test", Script: postman.Script{Exec: []string{"pm.test('ok', () => {})"}}}}
	itemID := m.getRequestIdentifierByPath(m.collection.Info.Name, nil, formRequestName)
	m.requestExecutions[itemID].TestResult = &script.TestResult{
		Tests:       []script.Test{{Name: "ok", Passed: true}, {Name: "has id", Error: "expected id"}},
		ConsoleLogs: []string{"hello"},
	}
	target, _ := m.currentYankTarget()

	report, _ := target.markdownReport()

	for _, want := range []string{
		"### Test script\n\n```javascript\npm.test('ok', () => {})\n```",
		"## Tests (1/2 passed)",
		testPassedMarker + "ok",
		testFailedMarker + "has id\n  - expected id",
		"## Console\n\n```text\nhello\n```",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("expected the report to contain %q, got:\n%s", want, report)
		}
	}
}

func TestMarkdownReport_SectionOrder(t *testing.T) {
	m := withExecutedResponse(modelWithCursorOn(t, formRequestName), formRequestName)
	m.currentItems[m.cursor].Events = []postman.Event{{Listen: "test", Script: postman.Script{Exec: []string{"pm.test('ok', () => {})"}}}}
	itemID := m.getRequestIdentifierByPath(m.collection.Info.Name, nil, formRequestName)
	m.requestExecutions[itemID].TestResult = &script.TestResult{Tests: []script.Test{{Name: "ok", Passed: true}}}
	target, _ := m.currentYankTarget()

	report, _ := target.markdownReport()

	order := []string{"## Response", "## Tests", sectionBreak, "## Sent request", "## Definition", "## curl", "### Test script"}
	last := -1
	for _, heading := range order {
		index := strings.Index(report, heading)
		if index <= last {
			t.Fatalf("expected %q after the previous section, got:\n%s", heading, report)
		}
		last = index
	}
	definition := report[strings.Index(report, "## Definition"):strings.Index(report, "## curl")]
	if strings.Contains(definition, "### Headers") || strings.Contains(definition, "### Body") {
		t.Errorf("expected the sent request alone to show headers and body, got:\n%s", definition)
	}
}

func TestMarkdownReport_UnsentRequestShowsItsDefinition(t *testing.T) {
	m := modelWithCursorOn(t, formRequestName)
	target, _ := m.currentYankTarget()

	report, _ := target.markdownReport()

	if !strings.Contains(report, "**URL:**") || strings.Contains(report, "## Response") {
		t.Errorf("expected only the definition, got:\n%s", report)
	}
}

func TestMarkdownReport_NothingToOpen(t *testing.T) {
	if _, err := (yankTarget{}).markdownReport(); !errors.Is(err, errNothingToOpen) {
		t.Errorf("expected errNothingToOpen, got %v", err)
	}
}

func TestFencedBlock_OutgrowsBackticksInContent(t *testing.T) {
	block := fencedBlock(langText, "a ``` b")

	if block[0] != "````"+langText || block[2] != "````" {
		t.Errorf("expected a four-backtick fence, got %q", block)
	}
}

func TestBodyBlock_PicksLanguage(t *testing.T) {
	cases := map[string]string{`{"a":1}`: langJSON, "<a/>": langXML, "plain": langText}
	for body, lang := range cases {
		if got := bodyBlock(body)[0]; got != markdownFence+lang {
			t.Errorf("body %q: expected fence %q, got %q", body, markdownFence+lang, got)
		}
	}
}

func TestYankPrefix_WaitsForSecondKey(t *testing.T) {
	m := modelWithCursorOn(t, formRequestName)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(keyYank)})
	m = updated.(Model)
	if m.pendingPrefix != keyYank {
		t.Fatal("expected a pending yank")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.pendingPrefix == keyYank {
		t.Error("expected esc to cancel the yank")
	}
}

func TestCopyToClipboard_UsesTheSharedStatusText(t *testing.T) {
	var copied []string
	previous := kit.CopyToClipboard
	kit.CopyToClipboard = func(text string) error {
		copied = append(copied, text)
		return nil
	}
	t.Cleanup(func() { kit.CopyToClipboard = previous })

	m := createTestModel().copyToClipboard("body", "the URL")

	if len(copied) != 1 || copied[0] != "body" {
		t.Errorf("copied %v, want the text once", copied)
	}
	if m.statusMessage != kit.CopiedMessage("the URL") {
		t.Errorf("status = %q, want %q", m.statusMessage, kit.CopiedMessage("the URL"))
	}
}
