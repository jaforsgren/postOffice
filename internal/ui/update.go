package ui

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/engine"
	"github.com/jaforsgren/postOffice/internal/grpc"
	"github.com/jaforsgren/postOffice/internal/logger"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/script"
	"github.com/jaforsgren/postOffice/internal/session"
	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles msg and schedules the clearing of any status message set while doing so.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	generation := m.statusGeneration
	updated, cmd := m.update(msg)
	next, ok := updated.(Model)
	if !ok {
		return updated, cmd
	}
	if _, isKey := msg.(tea.KeyMsg); isKey {
		next.saveSessionIfChanged(time.Now())
	}
	if next.statusGeneration == generation {
		return next, cmd
	}
	return next, tea.Batch(cmd, scheduleStatusClear(next.statusGeneration))
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case statusClearMsg:
		return m.clearStatus(msg), nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.responseViewport.Width = msg.Width - viewportPadding
		m.infoViewport.Width = msg.Width - viewportPadding
		m.jsonViewport.Width = msg.Width - viewportPadding
		m.workflowViewport.Width = msg.Width - viewportPadding
		return m.resizeViewports(), nil

	case requestFinishedMsg:
		if msg.Cancelled {
			return m.completeCancelledRequest(msg).continueRequestRuns(msg)
		}
		m = m.forgetInFlightRequest(msg.ItemID)
		sending := m.requestExecutions[msg.ItemID]
		m.lastResponse = msg.Response
		m.lastTestResult = msg.TestResult
		m.lastExecutedItemID = msg.ItemID

		status := "Error"
		if msg.Response.Error == nil {
			status = msg.Response.Status
		}
		m.requestExecutions[msg.ItemID] = &RequestExecution{
			Status:     status,
			Timestamp:  time.Now(),
			Duration:   msg.Response.Duration,
			Response:   msg.Response,
			TestResult: msg.TestResult,
		}

		if msg.Collection != nil && msg.TestResult != nil {
			if err := m.parser.SaveCollection(msg.Collection.Info.Name); err != nil {
				m.setStatus(fmt.Sprintf("Warning: failed to save collection variables: %v", err))
			}
			m = m.reloadMergedCollection()
		}

		if msg.Environment != nil && msg.TestResult != nil {
			if err := m.saveScriptEnvironment(msg.Environment); err != nil {
				m.setStatus(fmt.Sprintf("Warning: failed to save environment variables: %v", err))
			}
			m = m.reloadActiveEnvironment()
		}
		m.requestExecutions[msg.ItemID].Inputs = m.completedRequestInputs(sending, msg.Collection)

		if m.mode == ViewVariables {
			m = m.loadVariablesList()
		}

		if msg.Response.Skipped {
			m.setStatus(fmt.Sprintf("Skipped by pre-request script: %s (see console log)", msg.ItemName))
			logger.Log("[REQUEST] SKIPPED %s", msg.ItemName)
		} else if msg.Response.Error != nil {
			m.setError("Request failed: "+msg.ItemName, msg.Response.Error)
		} else {
			statusSuffix := ""
			if msg.IsModified {
				statusSuffix = " [unsaved changes]"
			}
			m.setStatus(fmt.Sprintf("Response: %s - %s (%v)%s", msg.ItemName, msg.Response.Status, msg.Response.Duration, statusSuffix))
			logger.Log("[REQUEST] %s %s (%v)", msg.Response.Status, msg.ItemName, msg.Response.Duration)
		}

		m = m.recordHistory(msg)

		if msg.Replayed && m.mode == ViewHistory {
			m.previousMode = ViewHistory
			m.mode = ViewResponse
		}

		if m.mode == ViewResponse {
			m.configureViewport(&m.responseViewport, strings.Join(m.responseViewLines(), "\n"))
		}

		return m.continueRequestRuns(msg)

	case listenerPolledMsg:
		return m.handleListenerMsg(msg)

	case terminalHandOffMsg:
		return m.handleTerminalHandOff(msg)

	case terminalReleasedMsg:
		return m.handleTerminalReleased()

	case workflowProgressMsg:
		if msg.Sent != nil {
			return m.recordWorkflowRequest(*msg.Sent), waitForWorkflow(m.workflowChan)
		}
		m.workflowState = msg.State
		if m.partialRunBase != nil {
			m.workflowState = workflow.MergePartialRun(*m.partialRunBase, msg.State)
		}
		m = m.refreshWorkflowRunViewport()
		if msg.Done {
			runLabel := fmt.Sprintf("Workflow %q", msg.State.WorkflowName)
			summary := msg.State.Summary.String()
			if iterations := iterationSummaryLine(msg.State); iterations != "" {
				summary += iterationSummarySep + iterations
			}
			if msg.State.Status == workflow.StatusSuccess {
				m.setStatus(fmt.Sprintf("%s completed — %s", runLabel, summary))
			} else {
				errMsg := msg.State.Error
				if errMsg == "" {
					errMsg = msg.State.Status
				}
				m.setStatus(fmt.Sprintf("%s %s: %s — %s", runLabel, msg.State.Status, errMsg, summary))
			}
			m.workflowChan = nil
			m.partialRunBase = nil
			m = m.forgetWorkflowRun().recordWorkflowRun()
			if m.collection != nil {
				for _, ss := range msg.State.Steps {
					if !ss.IsFolder() && ss.LastResponse != nil {
						m.requestExecutions[m.workflowStepItemID(ss.Request)] = &RequestExecution{
							Status:    ss.LastResponse.Status,
							Timestamp: time.Now(),
							Duration:  ss.LastResponse.Duration,
							Response:  ss.LastResponse,
						}
					}
				}
			}
			return m, nil
		}
		return m, waitForWorkflow(m.workflowChan)

	case workflowElapsedTickMsg:
		return m.handleWorkflowElapsedTick(msg)

	case grpcReflectFinishedMsg:
		if msg.Err != nil {
			m.setStatus(fmt.Sprintf("gRPC reflection failed: %v", msg.Err))
			return m, nil
		}
		m.grpcReflectServices = msg.Services
		m.grpcReflectPhase = GRPCPhaseServices
		m.grpcSelectedService = 0
		m.previousMode = ViewEdit
		m.mode = ViewGRPCReflect
		if len(msg.Services) == 0 {
			m.setStatus("No services found via reflection")
			m.mode = ViewEdit
		} else {
			m.setStatus(fmt.Sprintf("Found %d service(s) — navigate with j/k, Enter to select", len(msg.Services)))
		}
		return m, nil

	case requestEditFinishedMsg:
		m = m.applyVimEdit(msg)
		return m, nil

	case scriptsEditFinishedMsg:
		m = m.applyVimScriptsEdit(msg)
		return m, nil

	case requestReportViewFinishedMsg:
		m = m.applyVimRequestReport(msg)
		return m, nil

	case runReportViewFinishedMsg:
		m = m.applyVimRunView(msg)
		return m, nil

	case environmentEditFinishedMsg:
		m = m.applyVimEnvEdit(msg)
		return m, nil

	case workflowEditFinishedMsg:
		m = m.applyVimWorkflowEdit(msg)
		return m, nil

	case bulkEditFinishedMsg:
		m = m.applyVimBulkEdit(msg)
		return m, nil

	case configEditFinishedMsg:
		return m.applyConfigEdit(msg), nil

	case collectionEditFinishedMsg:
		m = m.applyVimCollectionEdit(msg)
		return m, nil

	case dependenciesEditFinishedMsg:
		m = m.applyVimDependenciesEdit(msg)
		return m, nil

	case tea.KeyMsg:
		updated, cmd := m.handleKeyMsg(msg)
		return updated.(Model).recordJump(m), cmd
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if msg.String() == keyInterrupt {
		return handleQuitKey(m)
	}
	if m.isInInputMode() {
		return m.handleInputModeKey(msg)
	}
	if m.pendingPrefix != "" {
		return m.handlePrefixKey(msg)
	}
	if m.isRequestRecordsBoxFocused() && msg.String() == requestRecordsSwitchKey {
		return m.switchRequestRecordsBox(), nil
	}
	if m.mode == ViewRequests && m.splitViewActive && m.splitFocus != splitPaneNone {
		focused, cmd, handled := m.handleSplitFocusKeys(msg)
		if handled {
			return focused, cmd
		}
		m = focused
	}
	if m.mode == ViewGRPCReflect {
		return m.handleGRPCReflectKeys(msg)
	}
	if m.mode == ViewRequestVariables {
		return m.handleRequestVariablesKeys(msg)
	}
	if m.mode == ViewEdit {
		return m.handleEditModeKeys(msg)
	}

	if m.mode == ViewLog {
		return m.handleLogViewKey(msg)
	}

	if m.mode == ViewResponse || m.mode == ViewInfo || m.mode == ViewJSON || m.mode == ViewHelp || m.mode == ViewHistoryDiff || m.mode == ViewListenerMessage {
		key := msg.String()
		if key == "esc" || key == "h" || key == "backspace" || key == "q" {
			return m.handleNormalMode(msg)
		}
		if !isViewportScrollKey(msg) {
			return m.handleNormalMode(msg)
		}

		switch m.mode {
		case ViewResponse:
			m.responseViewport, cmd = m.responseViewport.Update(msg)
		case ViewInfo:
			m.infoViewport, cmd = m.infoViewport.Update(msg)
		case ViewJSON:
			m.jsonViewport, cmd = m.jsonViewport.Update(msg)
		case ViewHelp:
			m.helpViewport, cmd = m.helpViewport.Update(msg)
		case ViewHistoryDiff:
			m.historyDiffViewport, cmd = m.historyDiffViewport.Update(msg)
		case ViewListenerMessage:
			m.listenerMessageViewport, cmd = m.listenerMessageViewport.Update(msg)
		}
		return m, cmd
	}

	return m.handleNormalMode(msg)
}

// isInInputMode reports whether keys go to a prompt or text field instead of the key bindings.
func (m Model) isInInputMode() bool {
	return m.pendingConfirmation != nil || m.commandMode || m.searchMode || m.mode == ViewEdit && m.editFieldMode
}

func (m Model) handleInputModeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case m.pendingConfirmation != nil:
		return m.handleConfirmationKeys(msg)
	case m.commandMode:
		return m.handleCommandMode(msg)
	case m.searchMode:
		return m.handleSearchMode(msg)
	default:
		return m.handleFieldEdit(msg)
	}
}

// runKey sends a request, resends the one on screen or runs a workflow, in
// every view, so one key always means "send".
const runKey = "ctrl+e"

// reflectKey (re)loads a gRPC server's services through reflection.
const reflectKey = "ctrl+f"

const saveResponseKey = "s"

func (m Model) handleCommandMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.Type {
	case tea.KeyEsc:
		m.commandMode = false
		m.commandInput.SetValue("")
		m.commandInput.Blur()
		m.commandSuggestion = ""
		m.historyIndex = -1
		return m, nil

	case tea.KeyEnter:
		input := strings.TrimSpace(m.commandInput.Value())
		if input != "" {
			if len(m.commandHistory) == 0 || m.commandHistory[len(m.commandHistory)-1] != input {
				m.commandHistory = append(m.commandHistory, input)
			}
		}
		m, cmd = m.executeCommand()
		m.commandMode = false
		m.commandInput.SetValue("")
		m.commandInput.Blur()
		m.commandSuggestion = ""
		m.historyIndex = -1
		return m, cmd

	case tea.KeyUp:
		if len(m.commandHistory) > 0 {
			if m.historyIndex == -1 {
				m.historyIndex = len(m.commandHistory) - 1
			} else if m.historyIndex > 0 {
				m.historyIndex--
			}
			m.commandInput.SetValue(m.commandHistory[m.historyIndex])
			m.commandSuggestion = ""
		}
		return m, nil

	case tea.KeyDown:
		if m.historyIndex >= 0 {
			if m.historyIndex < len(m.commandHistory)-1 {
				m.historyIndex++
				m.commandInput.SetValue(m.commandHistory[m.historyIndex])
			} else {
				m.historyIndex = -1
				m.commandInput.SetValue("")
			}
			m.commandSuggestion = ""
		}
		return m, nil

	case tea.KeyTab:
		if m.commandSuggestion != "" {
			m.commandInput.SetValue(m.commandSuggestion)
			m.commandInput.CursorEnd()
			m.commandSuggestion = ""
		}
		return m, nil

	default:
		m.commandInput, cmd = m.commandInput.Update(msg)
		m.commandSuggestion = m.getCommandSuggestion()
		return m, cmd
	}
}

func (m Model) handleSearchMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.Type {
	case tea.KeyEsc:
		m.searchMode = false
		m.searchInput.Blur()
		m = m.clearSearch()
		m.setStatus("Search cancelled")
		return m, nil

	case tea.KeyEnter:
		m.searchMode = false
		m.searchInput.Blur()
		results := m.searchResultCount()
		m.searchActive = results > 0 && m.searchInput.Value() != ""
		if results > 0 {
			m.setStatus(fmt.Sprintf("Found %d results (press Esc to clear search)", results))
		} else {
			m.setStatus("No results found")
		}
		return m, nil

	default:
		m.searchInput, cmd = m.searchInput.Update(msg)
		m = m.filterItems()
		return m, cmd
	}
}

func (m Model) handleNormalMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.mode == ViewFileBrowser {
		return m.handleFileBrowserKeys(msg)
	}

	// The next key keeps the message but no longer shows it as an error.
	m.statusIsError = false
	newModel, cmd, handled := m.commandRegistry.HandleKey(m, key)
	if handled {
		return newModel, cmd
	}

	return m, nil
}

func handleCommandModeKey(m Model) (Model, tea.Cmd) {
	m.commandMode = true
	m.commandInput.SetValue("")
	return m, m.commandInput.Focus()
}

func (m Model) executeCommand() (Model, tea.Cmd) {
	cmd := strings.TrimSpace(m.commandInput.Value())
	parts := strings.Fields(cmd)

	if len(parts) == 0 {
		return m, nil
	}

	cmdName := parts[0]
	args := []string{}
	if len(parts) > 1 {
		pathStart := strings.Index(cmd, parts[0]) + len(parts[0])
		argStr := strings.TrimSpace(cmd[pathStart:])
		if argStr != "" {
			args = []string{argStr}
		}
	}

	m.statusIsError = false
	return m.commandRegistry.ExecuteCommand(m, cmdName, args)
}

func (m Model) getCommandSuggestion() string {
	input := strings.TrimSpace(m.commandInput.Value())
	if input == "" {
		return ""
	}

	if strings.Contains(input, " ") {
		return getPathSuggestion(input)
	}

	return m.commandRegistry.GetAutocompleteSuggestion(input, m.mode)
}

func (m Model) loadCollectionsList() Model {
	collections := m.parser.ListCollections()
	m.items = collections
	m.cursor = 0
	m.breadcrumb = []string{}
	m.currentItems = []postman.Item{}

	if len(m.items) == 0 {
		m.setStatus("No collections loaded yet. Use :load <path> to load a collection")
	}
	return m
}

const viewportPadding = 8

// isViewportScrollKey reports whether msg scrolls a viewport; all other keys belong to the command registry.
// Every viewport in the TUI uses the default key map.
func isViewportScrollKey(msg tea.KeyMsg) bool {
	keyMap := viewport.DefaultKeyMap()
	return key.Matches(msg,
		keyMap.PageDown, keyMap.PageUp,
		keyMap.HalfPageDown, keyMap.HalfPageUp,
		keyMap.Down, keyMap.Up,
		keyMap.Left, keyMap.Right,
	)
}

// traverseToDepth walks items along path and returns the items slice at that depth.
// Returns nil if any path segment is not found as a folder.
func traverseToDepth(items []postman.Item, path []string) []postman.Item {
	current := items
	for _, name := range path {
		found := false
		for _, item := range current {
			if item.IsFolder() && item.Name == name {
				current = item.Items
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return current
}

// traverseToDepthPtr walks items along path and returns a pointer to the items slice at
// that depth for mutation. Returns nil if any path segment is not found as a folder.
func traverseToDepthPtr(items *[]postman.Item, path []string) *[]postman.Item {
	current := items
	for _, name := range path {
		found := false
		for i := range *current {
			if (*current)[i].IsFolder() && (*current)[i].Name == name {
				current = &(*current)[i].Items
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return current
}

// viewportWidth is the width full-screen viewports get.
func (m Model) viewportWidth() int {
	return m.width - viewportPadding
}

// configureViewport sizes a viewport to the model's terminal dimensions minus viewportPadding
// and sets its content. vp must be a pointer to a field on the caller's model copy.
// resizeViewports fits the main-window viewports to the layout, which
// changes with the terminal size and when the top bar is toggled.
func (m Model) resizeViewports() Model {
	for _, vp := range []*viewport.Model{&m.responseViewport, &m.infoViewport, &m.jsonViewport, &m.helpViewport, &m.historyDiffViewport, &m.listenerMessageViewport, &m.workflowViewport} {
		vp.Height = m.mainWindowRows()
	}
	m.logView.SetSize(m.width, m.contentHeight())
	return m
}

func (m Model) configureViewport(vp *viewport.Model, content string) {
	vp.Width = m.viewportWidth()
	vp.Height = m.mainWindowRows()
	vp.SetContent(content)
}

// treeFolderKey identifies a folder for expand/collapse tracking: the path to
// its parent joined with its own name.
func treeFolderKey(parentPath []string, name string) string {
	return strings.Join(append(slices.Clone(parentPath), name), "/")
}

// buildTreeView flattens items into a display list, recursing into any folder
// whose treeFolderKey is present in expanded. It returns display strings and,
// in parallel, the folder path each flattened entry actually lives in (which
// differs from the caller's own breadcrumb once a nested folder is expanded).
func (m Model) buildTreeView(items []postman.Item, parentPath []string, depth int, expanded map[string]bool) ([]string, []postman.Item, [][]string) {
	var display []string
	var flat []postman.Item
	var paths [][]string

	indent := strings.Repeat("  ", depth)

	for _, item := range items {
		marker := ""
		isExpandedFolder := false
		if item.IsFolder() {
			isExpandedFolder = expanded[treeFolderKey(parentPath, item.Name)]
			if isExpandedFolder {
				marker = "▾ "
			} else {
				marker = "▸ "
			}
		}

		display = append(display, indent+m.itemDisplayPrefix(item)+marker+item.Name)
		flat = append(flat, item)
		paths = append(paths, slices.Clone(parentPath))

		if isExpandedFolder {
			childPath := append(slices.Clone(parentPath), item.Name)
			childDisplay, childFlat, childPaths := m.buildTreeView(item.Items, childPath, depth+1, expanded)
			display = append(display, childDisplay...)
			flat = append(flat, childFlat...)
			paths = append(paths, childPaths...)
		}
	}

	return display, flat, paths
}

// applyTreeItems rebuilds m.items/m.currentItems/m.currentItemPaths for the
// requests view, flattening any folders under itemsFolderPath that are
// expanded in m.expandedFolders.
func (m Model) applyTreeItems(items []postman.Item, itemsFolderPath []string) Model {
	m = m.ensureSavedWorkflowIDs()
	display, flat, paths := m.buildTreeView(items, itemsFolderPath, 0, m.expandedFolders)
	m.items = display
	m.currentItems = flat
	m.currentItemPaths = paths
	return m
}

// folderPathForIndex returns the real folder path of the entry at index in
// the requests view — which is only different from m.breadcrumb when index
// refers to a row revealed by expanding a nested folder with "z".
func (m Model) folderPathForIndex(index int) []string {
	if m.mode == ViewRequests && index >= 0 && index < len(m.currentItemPaths) {
		return m.currentItemPaths[index]
	}
	return m.breadcrumb
}

func (m Model) folderPathForCursor() []string {
	return m.folderPathForIndex(m.cursor)
}

// toggleExpandAtCursor expands or collapses the folder under the cursor in
// the requests tree view. Requests are left untouched.
func (m Model) toggleExpandAtCursor() Model {
	if m.mode != ViewRequests || m.cursor >= len(m.currentItems) {
		return m
	}
	item := m.currentItems[m.cursor]
	if !item.IsFolder() {
		m.setStatus("Only folders can be expanded")
		return m
	}

	folderPath := m.folderPathForIndex(m.cursor)
	key := treeFolderKey(folderPath, item.Name)
	cursorItem := item.Name

	if m.expandedFolders[key] {
		delete(m.expandedFolders, key)
		m.setStatus(fmt.Sprintf("Collapsed: %s", item.Name))
	} else {
		m.expandedFolders[key] = true
		m.setStatus(fmt.Sprintf("Expanded: %s", item.Name))
	}

	current := m.currentRequestsBase()
	m = m.applyTreeItems(current, m.breadcrumb)

	for i, path := range m.currentItemPaths {
		if i < len(m.currentItems) && m.currentItems[i].Name == cursorItem && slices.Equal(path, folderPath) {
			m.cursor = i
			break
		}
	}
	if m.cursor >= len(m.currentItems) && len(m.currentItems) > 0 {
		m.cursor = len(m.currentItems) - 1
	}

	return m
}

// collectFolderKeys recursively gathers the treeFolderKey of every folder
// under items (whose parent path is parentPath) into keys.
func collectFolderKeys(items []postman.Item, parentPath []string, keys map[string]bool) {
	for _, item := range items {
		if !item.IsFolder() {
			continue
		}
		keys[treeFolderKey(parentPath, item.Name)] = true
		collectFolderKeys(item.Items, append(slices.Clone(parentPath), item.Name), keys)
	}
}

// toggleExpandAllAtCurrentLevel expands every folder in the current requests
// view (recursively, down to leaf requests) if any are collapsed, or
// collapses them all back if every folder is already expanded.
func (m Model) toggleExpandAllAtCurrentLevel() Model {
	if m.mode != ViewRequests || m.collection == nil {
		return m
	}

	base := m.currentRequestsBase()
	allKeys := make(map[string]bool)
	collectFolderKeys(base, m.breadcrumb, allKeys)

	if len(allKeys) == 0 {
		m.setStatus("No folders to expand")
		return m
	}

	allExpanded := true
	for key := range allKeys {
		if !m.expandedFolders[key] {
			allExpanded = false
			break
		}
	}

	if allExpanded {
		for key := range allKeys {
			delete(m.expandedFolders, key)
		}
		m.setStatus("Collapsed all folders")
	} else {
		for key := range allKeys {
			m.expandedFolders[key] = true
		}
		m.setStatus("Expanded all folders")
	}

	m = m.applyTreeItems(base, m.breadcrumb)
	if m.cursor >= len(m.currentItems) {
		m.cursor = 0
	}

	return m
}

// currentRequestsBase returns the one-level item slice for the folder the
// user is browsing (m.breadcrumb), i.e. the un-flattened base that
// applyTreeItems expands from.
func (m Model) currentRequestsBase() []postman.Item {
	if m.collection == nil {
		return nil
	}
	if len(m.breadcrumb) == 0 {
		return m.collection.Items
	}
	base := traverseToDepth(m.collection.Items, m.breadcrumb)
	if base == nil {
		return m.collection.Items
	}
	return base
}

func (m Model) itemDisplayPrefix(item postman.Item) string {
	if item.IsFolder() {
		return "[DIR] "
	}
	if label, ok := m.engine.Label(&item); ok {
		return fmt.Sprintf("[%s] ", label)
	}
	return "[???] "
}

func (m Model) loadRequestsList() Model {
	if m.collection == nil {
		m.items = []string{}
		m.setStatus("No collection loaded")
		return m
	}

	m.breadcrumb = []string{}
	// Forces ensureSavedWorkflowIDs to re-read the workflows directory, picking up files
	// created or removed outside the TUI since the collection was last opened.
	m.savedWorkflowIDsCollection = ""

	folderCount := 0
	requestCount := 0
	otherCount := 0

	for _, item := range m.collection.Items {
		if item.IsFolder() {
			folderCount++
		} else if item.IsRequest() {
			requestCount++
		} else {
			otherCount++
		}
	}
	m = m.applyTreeItems(m.collection.Items, []string{})
	m.cursor = 0

	if len(m.items) == 0 {
		m.setStatus("Collection loaded but contains no items")
	} else {
		m.setStatus(fmt.Sprintf("Loaded %d items (folders: %d, requests: %d, other: %d)",
			len(m.items), folderCount, requestCount, otherCount))
	}
	return m
}

func (m Model) loadCollection(path string) Model {
	collection, err := m.parser.LoadCollection(path)
	if err != nil {
		m.setStatus(fmt.Sprintf("Failed to load collection: %v", err))
		return m
	}

	if err := m.parser.SaveState(); err != nil {
		m.setStatus(fmt.Sprintf("Loaded collection: %s (warning: failed to save state)", collection.Info.Name))
	} else {
		m.setStatus(fmt.Sprintf("Loaded collection: %s", collection.Info.Name))
	}

	m.collection = collection
	m.mergedCollectionActive = false
	m.mode = ViewRequests
	m = m.loadRequestsList()
	return m
}

func (m Model) handleSelection() Model {
	if len(m.items) == 0 || m.cursor >= len(m.items) {
		return m
	}

	switch m.mode {
	case ViewCollections:
		if m.parser.ActiveCollectionCount() >= 2 {
			merged := m.parser.MergedCollection()
			if merged != nil {
				m.collection = merged
				m.mergedCollectionActive = true
				m.mode = ViewRequests
				m = m.loadRequestsList()
				m.setStatus(fmt.Sprintf("Combined view: %d collections merged (edits are saved to each request's own collection)", m.parser.ActiveCollectionCount()))
			}
		} else if m.cursor < len(m.items) {
			collectionName := m.items[m.cursor]
			collection, exists := m.parser.GetCollection(collectionName)
			if exists {
				m.collection = collection
				m.mergedCollectionActive = false
				m.mode = ViewRequests
				m = m.loadRequestsList()
				m.setStatus(fmt.Sprintf("Switched to collection: %s", collectionName))
			} else {
				m.setStatus(fmt.Sprintf("Collection not found: %s", collectionName))
			}
		}

	case ViewRequests:
		if m.cursor < len(m.currentItems) {
			item := m.currentItems[m.cursor]
			if item.IsFolder() {
				m = m.navigateInto(item)
			}
		}
	case ViewResponse:
		m.mode = ViewRequests
		m.setStatus("Returned to request list")

	case ViewEnvironments:
		if m.parser.ActiveEnvironmentCount() >= 1 {
			merged := m.parser.MergedEnvironment()
			if merged != nil {
				m.environment = merged
				m.mergedEnvironmentActive = true
				m.envVarCursor = 0
				m.previousMode = m.mode
				m.mode = ViewInfo

				m.configureViewport(&m.infoViewport, strings.Join(m.buildEnvironmentInfoLines(), "\n"))

				names := strings.Join(m.parser.ActiveEnvironments(), ", ")
				m.setStatus(fmt.Sprintf("Showing active environment(s): %s (q to close)", names))
			}
		} else if m.cursor < len(m.items) {
			envName := m.items[m.cursor]
			environment, exists := m.parser.GetEnvironment(envName)
			if exists {
				m.environment = environment
				m.mergedEnvironmentActive = false
				m.envVarCursor = 0
				m.previousMode = m.mode
				m.mode = ViewInfo

				m.configureViewport(&m.infoViewport, strings.Join(m.buildEnvironmentInfoLines(), "\n"))

				m.setStatus(fmt.Sprintf("Showing environment: %s (q to close)", envName))
			} else {
				m.setStatus(fmt.Sprintf("Environment not found: %s", envName))
			}
		}
	}

	return m
}

// requestToSend is item's request as it would be sent: with its unsaved
// edits and stored path parameters applied. unsaved reports the edits.
func (m Model) requestToSend(item postman.Item, itemID string) (request *postman.Request, unsaved bool) {
	request = item.Request
	if m.isItemModified(itemID) {
		if modifiedReq, exists := m.modifiedRequests[itemID]; exists {
			request = modifiedReq
			unsaved = true
		}
	}
	if stored, ok := m.requestPathParams[itemID]; ok && len(stored) > 0 {
		request = applyPathParamsToReq(request, stored)
	}
	return request, unsaved
}

func (m Model) executeRequest(item postman.Item, folderPath []string) (Model, tea.Cmd) {
	itemID := m.requestItemID(folderPath, item.Name)
	isModified := m.isItemModified(itemID)
	requestToExecute, unsaved := m.requestToSend(item, itemID)
	sendingStatus := "Sending"
	if unsaved {
		sendingStatus = "Sending (unsaved)"
	}

	collection, collectionPath := m.collectionScope(folderPath)
	environment := m.environment
	itemCopy := item
	execution, err := m.engine.Prepare(engine.Call{
		Item:    &itemCopy,
		Request: requestToExecute,
		Scope: script.RequestScope{
			Collection:  collection,
			Environment: environment,
			FolderPath:  slices.Clone(collectionPath),
			Item:        &itemCopy,
		},
	})
	if err != nil {
		m.setStatus(fmt.Sprintf("Cannot execute: %v", err))
		return m, nil
	}
	m.setStatus(fmt.Sprintf("%s: %s %s", sendingStatus, execution.Label(), item.Name))

	m.requestExecutions[itemID] = &RequestExecution{
		Status:     statusSending,
		Timestamp:  time.Now(),
		Duration:   0,
		Response:   nil,
		TestResult: nil,
		Inputs:     sentRequestInputs(requestToExecute, collectionPath),
	}

	environmentName := m.environmentName()

	ctx, cancel := context.WithCancel(context.Background())
	m.inFlightRequests[itemID] = cancel

	return m, func() tea.Msg {
		result := execution.Run(ctx)

		return requestFinishedMsg{
			Cancelled:       result.Cancelled,
			ItemID:          itemID,
			Response:        result.Response,
			TestResult:      result.TestResult,
			Collection:      collection,
			Environment:     environment,
			EnvironmentName: environmentName,
			Protocol:        result.Protocol,
			ItemName:        item.Name,
			CollectionName:  collection.Info.Name,
			IsModified:      isModified,
		}
	}
}

func (m Model) navigateInto(item postman.Item) Model {
	return m.navigateIntoAt(item, m.breadcrumb)
}

// navigateIntoAt navigates into item as if browsing were currently at
// parentPath. This matters when item was reached via the tree-expand view
// ("z"), where item's real parent can be deeper than m.breadcrumb.
func (m Model) navigateIntoAt(item postman.Item, parentPath []string) Model {
	m.breadcrumb = append(append([]string{}, parentPath...), item.Name)
	m = m.applyTreeItems(item.Items, m.breadcrumb)
	m.cursor = 0
	m.searchActive = false
	m.searchInput.SetValue("")
	return m
}

func (m Model) navigateUp() Model {
	if len(m.breadcrumb) == 0 {
		return m
	}

	m.breadcrumb = m.breadcrumb[:len(m.breadcrumb)-1]

	if len(m.breadcrumb) == 0 {
		m = m.loadRequestsList()
	} else {
		current := traverseToDepth(m.collection.Items, m.breadcrumb)
		if current == nil {
			current = m.collection.Items
		}
		m = m.applyTreeItems(current, m.breadcrumb)
		m.cursor = 0
	}

	m.searchActive = false
	m.searchInput.SetValue("")
	return m
}

func (m Model) refreshCurrentView() Model {
	if m.collection == nil {
		return m
	}
	m.syncMergedCollection()

	if m.viewingFavorites {
		return m.applyFavoritesView()
	}

	m = m.applyTreeItems(m.currentRequestsBase(), m.breadcrumb)
	return m
}

// favoriteItemIDs returns the sorted list of favorited item IDs, suitable for
// persisting — sorted so repeated saves produce a stable diff.
func favoriteItemIDs(favorites map[string]bool) []string {
	ids := make([]string, 0, len(favorites))
	for id, on := range favorites {
		if on {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// collectFavoriteItems walks the current collection depth-first and returns
// every favorited request together with its real folder path (needed so
// execute/edit/etc. work exactly as they would browsing that folder directly).
func (m Model) collectFavoriteItems() ([]postman.Item, [][]string) {
	if m.collection == nil {
		return nil, nil
	}

	var items []postman.Item
	var paths [][]string

	var walk func(nodes []postman.Item, parentPath []string)
	walk = func(nodes []postman.Item, parentPath []string) {
		for _, item := range nodes {
			if item.IsRequest() {
				if m.favorites[m.requestItemID(parentPath, item.Name)] {
					items = append(items, item)
					paths = append(paths, slices.Clone(parentPath))
				}
			}
			if item.IsFolder() {
				walk(item.Items, append(slices.Clone(parentPath), item.Name))
			}
		}
	}
	walk(m.collection.Items, nil)

	return items, paths
}

// applyFavoritesView rebuilds m.items/currentItems/currentItemPaths as a flat
// list of every favorited request in the current collection. Because
// currentItemPaths already carries each row's real folder path independent of
// m.breadcrumb (the same mechanism the tree-expand view relies on), every
// existing ViewRequests interaction — execute, edit, script edit, duplicate,
// delete — works against these rows unmodified.
func (m Model) applyFavoritesView() Model {
	items, paths := m.collectFavoriteItems()

	display := make([]string, len(items))
	for i, item := range items {
		label := item.Name
		if len(paths[i]) > 0 {
			label = strings.Join(paths[i], " / ") + " / " + item.Name
		}
		display[i] = m.itemDisplayPrefix(item) + label
	}

	m.items = display
	m.currentItems = items
	m.currentItemPaths = paths

	if m.cursor >= len(m.currentItems) {
		if len(m.currentItems) > 0 {
			m.cursor = len(m.currentItems) - 1
		} else {
			m.cursor = 0
		}
	}

	return m
}

// enterFavoritesView switches ViewRequests into showing every favorited
// request in the current collection as a flat list.
func (m Model) enterFavoritesView() (Model, tea.Cmd) {
	if m.collection == nil {
		m.setStatus("No collection loaded")
		return m, nil
	}
	items, _ := m.collectFavoriteItems()
	if len(items) == 0 {
		m.setStatus("No favorited requests — press f on a request to favorite it")
		return m, nil
	}

	m.favoritesReturnCursor = m.cursor
	m.viewingFavorites = true
	m.mode = ViewRequests
	m.cursor = 0
	m = m.applyFavoritesView()
	m.setStatus(fmt.Sprintf("Favorites (%d) — f to unfavorite, esc to close", len(items)))
	return m, nil
}

// exitFavoritesView leaves the favorites list and restores the real folder
// the user was browsing before entering it (m.breadcrumb is never touched
// while viewingFavorites is true, so it's still accurate).
func (m Model) exitFavoritesView() Model {
	m.viewingFavorites = false
	m = m.applyTreeItems(m.currentRequestsBase(), m.breadcrumb)
	if m.favoritesReturnCursor < len(m.currentItems) {
		m.cursor = m.favoritesReturnCursor
	} else {
		m.cursor = 0
	}
	m.setStatus("Closed favorites view")
	return m
}

// toggleFavoriteAtCursor favorites/unfavorites the request under the cursor
// in ViewRequests (whether browsing normally or already inside the favorites
// list) and persists the full favorites set to disk.
func (m Model) toggleFavoriteAtCursor() (Model, tea.Cmd) {
	if m.mode != ViewRequests || m.collection == nil || m.cursor >= len(m.currentItems) {
		return m, nil
	}
	item := m.currentItems[m.cursor]
	if !item.IsRequest() {
		m.setStatus("Can only favorite requests, not folders")
		return m, nil
	}

	itemID := m.requestItemID(m.folderPathForCursor(), item.Name)
	if m.favorites == nil {
		m.favorites = make(map[string]bool)
	}

	if m.favorites[itemID] {
		delete(m.favorites, itemID)
		m.setStatus(fmt.Sprintf("Unfavorited: %s", item.Name))
	} else {
		m.favorites[itemID] = true
		m.setStatus(fmt.Sprintf("Favorited: %s", item.Name))
	}

	if err := postman.SaveFavorites(favoriteItemIDs(m.favorites)); err != nil {
		m.setStatus(fmt.Sprintf("%s (failed to persist: %v)", m.statusMessage, err))
	}

	if m.viewingFavorites {
		m = m.applyFavoritesView()
	}

	return m, nil
}

func (m Model) searchItemsRecursive(items []postman.Item, query string, parentPath string) ([]string, []postman.Item, []int) {
	var displayItems []string
	var foundItems []postman.Item
	var indices []int
	query = strings.ToLower(query)

	for idx, item := range items {
		itemName := strings.ToLower(item.Name)
		fullPath := parentPath
		if fullPath != "" {
			fullPath += " / "
		}
		fullPath += item.Name

		matches := strings.Contains(itemName, query)

		if item.IsFolder() {
			subDisplay, subItems, _ := m.searchItemsRecursive(item.Items, query, fullPath)
			if len(subDisplay) > 0 {
				displayItems = append(displayItems, subDisplay...)
				foundItems = append(foundItems, subItems...)
				for range subDisplay {
					indices = append(indices, idx)
				}
			}
			if matches {
				displayItems = append(displayItems, m.itemDisplayPrefix(item)+fullPath)
				foundItems = append(foundItems, item)
				indices = append(indices, idx)
			}
		} else if item.IsRequest() && matches {
			displayItems = append(displayItems, m.itemDisplayPrefix(item)+fullPath)
			foundItems = append(foundItems, item)
			indices = append(indices, idx)
		}
	}

	return displayItems, foundItems, indices
}

func (m Model) filterItems() Model {
	searchQuery := m.searchInput.Value()
	if m.mode == ViewListeners {
		m.listenerQuery = strings.ToLower(searchQuery)
		return m.followLatestListenedMessage()
	}
	if m.mode == ViewHistory {
		m.historyQuery = strings.ToLower(searchQuery)
		m.requestHistoryCursor = 0
		return m
	}
	if searchQuery == "" {
		m.items = m.allItems
		m.currentItems = m.allCurrentItems
		m.variables = m.allVariables
		if m.mode == ViewWorkflows {
			m = m.searchWorkflowTree("")
		}
		m.filteredItems = []string{}
		m.filteredIndices = []int{}
		m.cursor = 0
		return m
	}

	query := strings.ToLower(searchQuery)

	if m.mode == ViewCollections || m.mode == ViewEnvironments {
		m.filteredItems = []string{}
		m.filteredIndices = []int{}
		for idx, item := range m.allItems {
			if strings.Contains(strings.ToLower(item), query) {
				m.filteredItems = append(m.filteredItems, item)
				m.filteredIndices = append(m.filteredIndices, idx)
			}
		}
		m.items = m.filteredItems
	} else if m.mode == ViewRequests {
		if m.collection != nil {
			displayItems, foundItems, indices := m.searchItemsRecursive(m.collection.Items, searchQuery, "")
			m.filteredItems = displayItems
			m.currentItems = foundItems
			m.filteredIndices = indices
			m.items = m.filteredItems
		}
	} else if m.mode == ViewVariables {
		m.variables = filterVariables(m.allVariables, query)
		m.items = variableKeys(m.variables)
	} else if m.mode == ViewWorkflows {
		m = m.searchWorkflowTree(query)
	}

	m.cursor = 0
	return m
}

func (m Model) loadEnvironmentsList() Model {
	environments := m.parser.ListEnvironments()
	m.items = environments
	m.cursor = 0
	m.breadcrumb = []string{}
	m.currentItems = []postman.Item{}

	if len(m.items) == 0 {
		m.setStatus("No environments loaded yet. Use :loadenv <path> to load an environment")
	}
	return m
}

func (m Model) loadEnvironment(path string) Model {
	environment, err := m.parser.LoadEnvironment(path)
	if err != nil {
		m.setStatus(fmt.Sprintf("Failed to load environment: %v", err))
		return m
	}

	if err := m.parser.SaveState(); err != nil {
		m.setStatus(fmt.Sprintf("Loaded environment: %s (warning: failed to save state)", environment.Name))
	} else {
		m.setStatus(fmt.Sprintf("Loaded environment: %s", environment.Name))
	}

	m.environment = environment
	m.mergedEnvironmentActive = false
	m.mode = ViewEnvironments
	m = m.loadEnvironmentsList()
	return m
}

func (m Model) loadVariablesList() Model {
	m.variables = m.variablesAt(m.breadcrumb)
	m.items = variableKeys(m.variables)

	m.cursor = 0
	m.breadcrumb = []string{}
	m.currentItems = []postman.Item{}

	if len(m.items) == 0 {
		m.setStatus("No variables defined. Load a collection or environment with variables.")
	} else {
		m.setStatus(fmt.Sprintf("Showing %d variables", len(m.variables)))
	}
	return m
}

// isViewingMergedCollection reports whether m.collection is the synthetic
// combined tree built by Parser.MergedCollection rather than a real loaded
// collection. Edits in it go to the collection owning each path (see
// owningCollectionName).
func (m Model) isViewingMergedCollection() bool {
	return m.mergedCollectionActive && m.collection != nil
}

// isViewingMergedEnvironment reports whether m.environment is the synthetic
// result of Parser.MergedEnvironment rather than a real loaded environment.
func (m Model) isViewingMergedEnvironment() bool {
	return m.mergedEnvironmentActive && m.environment != nil
}

func (m Model) enterEditMode(item postman.Item, folderPath []string) Model {
	if !item.IsRequest() || item.Request == nil {
		m.setStatus("Cannot edit: not a request")
		return m
	}

	m.editRequest = item.Request.Clone()
	m.editRequestSnapshot = item.Request.Clone()
	m.editItemName = item.Name
	m.editOriginalName = item.Name
	m.editFieldCursor = 0
	m.editFieldMode = false
	m.editItemPath = append([]string{}, folderPath...)
	m.previousMode = m.mode
	m.mode = ViewEdit

	// Load stored path params for this item, or initialize empty
	itemID := m.requestItemID(folderPath, item.Name)
	m.pathParams = make(map[string]string)
	if stored, ok := m.requestPathParams[itemID]; ok {
		for k, v := range stored {
			m.pathParams[k] = v
		}
	}
	m = m.startFieldCompletion()

	if item.IsGRPC() {
		endpoint, service, method, tls := parseGRPCURL(item.Request.URL.Raw)
		m.grpcEditEndpoint = endpoint
		m.grpcEditTLS = tls
		if service != "" && method != "" {
			m.grpcEditMethod = service + "/" + method
		} else if service != "" {
			m.grpcEditMethod = service
		} else {
			m.grpcEditMethod = ""
		}
		m.editType = EditTypeGRPCRequest
		m.setStatus("Edit gRPC request: j/k navigate, Enter edit field, Ctrl+F reflect, :w save")
	} else {
		m.editType = EditTypeRequest
		m.setStatus("Edit mode: Use j/k to navigate, Enter to edit field, :w to save, :wq to save & exit")
	}

	return m
}

func (m Model) saveEdit() (Model, error) {
	if m.editType == EditTypeNone {
		m.setStatus("Nothing to save")
		return m, nil
	}

	switch m.editType {
	case EditTypeRequest, EditTypeGRPCRequest:
		if m.collection == nil {
			err := fmt.Errorf("no collection loaded")
			m.setStatus("Error: " + err.Error())
			return m, err
		}

		if m.editIsNewItem {
			items := traverseToDepthPtr(&m.collection.Items, m.editItemPath)
			if items == nil {
				err := fmt.Errorf("failed to find folder in collection")
				m.setStatus("Error: " + err.Error())
				return m, err
			}
			*items = append(*items, postman.Item{
				Name:    m.editItemName,
				Request: m.editRequest,
			})
			m.editIsNewItem = false
			m.editOriginalName = m.editItemName
		} else if !m.updateRequestInCollection(m.editItemPath, m.editOriginalName, m.editItemName, m.editRequest) {
			err := fmt.Errorf("failed to update request in collection")
			m.setStatus("Error: " + err.Error())
			return m, err
		}

		itemID := m.requestItemID(m.editItemPath, m.editOriginalName)
		m.modifiedRequests[itemID] = m.editRequest
		m.modifiedItems[itemID] = true
		m.markCollectionModified(m.editItemPath)
		m = m.saveCurrentPathParams()

		if err := m.saveOwningCollection(m.editItemPath); err != nil {
			m.setStatus(fmt.Sprintf("Failed to save collection: %v", err))
			return m, err
		}

		m.setStatus("Saved changes to collection file")
		delete(m.modifiedItems, itemID)
		if len(m.modifiedItems) == 0 {
			delete(m.modifiedCollections, m.owningCollectionName(m.editItemPath))
		}
	}

	return m, nil
}

// editStateChanged reports whether the request being edited differs from the
// one edit mode was entered with.
func (m Model) editStateChanged() bool {
	return m.editItemName != m.editOriginalName || !reflect.DeepEqual(m.editRequest, m.editRequestSnapshot)
}

func (m Model) saveAllModifiedRequests() (Model, error) {
	if len(m.modifiedCollections) == 0 {
		m.setStatus("No unsaved changes")
		return m, nil
	}

	savedCount := 0
	var errs []string

	m.syncMergedCollection()
	for collectionName := range m.modifiedCollections {
		if err := m.saveCollectionUndoable(collectionName); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", collectionName, err))
		} else {
			savedCount++
		}
	}

	if len(errs) > 0 {
		msg := fmt.Sprintf("Saved %d collections, %d errors: %s", savedCount, len(errs), strings.Join(errs, "; "))
		m.setStatus(msg)
		return m, fmt.Errorf("%s", msg)
	}

	m.setStatus(fmt.Sprintf("Saved %d collection(s) to file", savedCount))
	m.modifiedCollections = make(map[string]bool)
	m.modifiedItems = make(map[string]bool)
	return m, nil
}

func (m Model) handleEditModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.requestTypeSelectionMode {
		return m.handleRequestTypeSelectionKeys(msg)
	}
	switch msg.String() {
	case "esc":
		if m.editIsNewItem {
			m.editIsNewItem = false
			m.mode = m.previousMode
			m.editType = EditTypeNone
			m.editFieldMode = false
			m = m.refreshCurrentView()
			m.setStatus("New request discarded")
			return m, nil
		}

		if !m.editStateChanged() {
			m = m.saveCurrentPathParams()
			m.mode = m.previousMode
			m.editType = EditTypeNone
			m.editFieldMode = false
			m = m.refreshCurrentView()
			m.setStatus("No changes")
			return m, nil
		}

		if !m.updateRequestInCollection(m.editItemPath, m.editOriginalName, m.editItemName, m.editRequest) {
			m.setStatus("Error: Failed to update request in collection")
			return m, nil
		}

		itemID := m.requestItemID(m.editItemPath, m.editOriginalName)
		m.modifiedRequests[itemID] = m.editRequest
		m.modifiedItems[itemID] = true
		m.markCollectionModified(m.editItemPath)
		m = m.saveCurrentPathParams()
		m.mode = m.previousMode
		m.editType = EditTypeNone
		m.editFieldMode = false
		m = m.refreshCurrentView()
		m.setStatus("Changes saved to memory (use :w to write to file)")
		return m, nil

	case ":":
		m.commandMode = true
		m.commandInput.SetValue("")
		return m, m.commandInput.Focus()

	case "j", "down":
		fieldCount := m.getEditFieldCount()
		if m.editFieldCursor < fieldCount-1 {
			m.editFieldCursor++
		}
		return m, nil

	case "k", "up":
		if m.editFieldCursor > 0 {
			m.editFieldCursor--
		}
		return m, nil

	case keyOpenEditor:
		return m.openVimForEditState()

	case requestVariablesKey:
		return handleRequestVariablesKey(m)

	case reflectKey:
		if m.editType == EditTypeGRPCRequest {
			return m.startGRPCReflection()
		}
		return m, nil

	case "enter":
		// TLS field is a boolean toggle, not a text field.
		if m.editType == EditTypeGRPCRequest && m.editFieldCursor == grpcFieldInjectDefaults {
			m.editRequest.InjectDefaults = !m.editRequest.InjectDefaults
			m.setStatus(fmt.Sprintf("Inject defaults %s (use :w to save)", onOffLabel(m.editRequest.InjectDefaults)))
			return m, nil
		}
		if m.editType == EditTypeGRPCRequest && m.editFieldCursor == grpcFieldTLS {
			m.grpcEditTLS = !m.grpcEditTLS
			m.editRequest.URL.Raw = m.buildGRPCURL()
			tlsLabel := "Disabled (insecure)"
			if m.grpcEditTLS {
				tlsLabel = "Enabled"
			}
			if len(m.grpcReflectServices) > 0 && m.grpcEditEndpoint != "" {
				m.setStatus(fmt.Sprintf("TLS %s — reloading reflection…", tlsLabel))
				return m.startGRPCReflection()
			}
			m.setStatus(fmt.Sprintf("TLS %s (use :w to save)", tlsLabel))
			return m, nil
		}

		m.editFieldMode = true
		fieldValue := m.getCurrentFieldValue()
		fieldNames := m.editFieldNames()
		fieldName := fieldNames[m.editFieldCursor]

		isMultiLine := false
		if m.editType == EditTypeGRPCRequest {
			isMultiLine = m.editFieldCursor >= 3
		} else if m.editType == EditTypeRequest {
			headersIdx, _ := m.requestFieldIndices()
			isMultiLine = m.editFieldCursor >= headersIdx
		}

		if isMultiLine {
			m.editFieldTextArea.SetValue(fieldValue)
			m.editFieldTextArea.Focus()
			m.setStatus(fmt.Sprintf("Editing %s... (Ctrl+S to save, Esc to cancel)", fieldName))
			return m, m.editFieldTextArea.Focus()
		} else {
			m.editFieldInput.SetValue(fieldValue)
			m.editFieldInput.Focus()
			m.setStatus(fmt.Sprintf("Editing %s... (Enter to save, Tab for {{var}}, Esc to cancel)", fieldName))
			return m, m.editFieldInput.Focus()
		}
	}

	return m, nil
}

func (m Model) startGRPCReflection() (Model, tea.Cmd) {
	if m.grpcEditEndpoint == "" {
		m.setStatus("Set the Endpoint field before reflecting")
		return m, nil
	}
	m.setStatus("Connecting to gRPC server…")
	endpoint := m.grpcEditEndpoint
	tlsEnabled := m.grpcEditTLS

	return m, func() tea.Msg {
		client, err := grpc.NewClient(endpoint, tlsEnabled)
		if err != nil {
			return grpcReflectFinishedMsg{Err: err}
		}
		defer client.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		services, err := client.ListServices(ctx)
		return grpcReflectFinishedMsg{Services: services, Err: err}
	}
}

func (m Model) handleGRPCReflectKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case reflectKey:
		if m.grpcEditEndpoint != "" {
			m.setStatus("Reloading reflection…")
			return m.startGRPCReflection()
		}
		return m, nil

	case "esc":
		if m.grpcReflectPhase == GRPCPhaseMethods {
			m.grpcReflectPhase = GRPCPhaseServices
			m.setStatus("Navigate services with j/k, Enter to view methods, Esc to return to edit")
			return m, nil
		}
		m.mode = ViewEdit
		m.setStatus("Returned to edit mode")
		return m, nil

	case "j", "down":
		if m.grpcReflectPhase == GRPCPhaseServices {
			if m.grpcSelectedService < len(m.grpcReflectServices)-1 {
				m.grpcSelectedService++
			}
		} else {
			svc := m.grpcReflectServices[m.grpcSelectedService]
			if m.cursor < len(svc.Methods)-1 {
				m.cursor++
			}
		}
		return m, nil

	case "k", "up":
		if m.grpcReflectPhase == GRPCPhaseServices {
			if m.grpcSelectedService > 0 {
				m.grpcSelectedService--
			}
		} else {
			if m.cursor > 0 {
				m.cursor--
			}
		}
		return m, nil

	case "enter":
		if m.grpcReflectPhase == GRPCPhaseServices {
			if len(m.grpcReflectServices) == 0 || m.grpcSelectedService >= len(m.grpcReflectServices) {
				return m, nil
			}
			m.grpcReflectPhase = GRPCPhaseMethods
			m.cursor = 0
			svc := m.grpcReflectServices[m.grpcSelectedService]
			m.setStatus(fmt.Sprintf("%s — %d method(s), Enter to use, Esc to go back", svc.Name, len(svc.Methods)))
			return m, nil
		}

		// Phase 1: select a method
		if m.grpcSelectedService >= len(m.grpcReflectServices) {
			return m, nil
		}
		svc := m.grpcReflectServices[m.grpcSelectedService]
		if m.cursor >= len(svc.Methods) {
			return m, nil
		}
		selected := svc.Methods[m.cursor]
		m.grpcEditMethod = selected.FullMethod
		m.editRequest.URL.Raw = m.buildGRPCURL()
		if m.editRequest.Body == nil {
			m.editRequest.Body = &postman.Body{Mode: postman.BodyModeRaw}
		}
		m.editRequest.Body.Raw = selected.InputTemplate
		m.mode = ViewEdit
		m.setStatus("Method selected — edit message body, then :w to save")
		return m, nil
	}

	return m, nil
}

func (m Model) handleRequestTypeSelectionKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.requestTypeSelectionMode = false
		m.mode = m.previousMode
		m.setStatus("Add request cancelled")
		return m, nil

	case "j", "down":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}

	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}

	case "enter":
		if m.cursor < len(m.items) {
			requestType := m.items[m.cursor]
			m.requestTypeSelectionMode = false
			m = m.enterNewItemEditMode(requestType)
		}
	}

	return m, nil
}

func (m Model) enterNewItemEditMode(requestType string) Model {
	var req *postman.Request
	var editType EditType

	switch requestType {
	case "gRPC":
		req = &postman.Request{
			Method: "GRPC",
			URL:    postman.URL{Raw: "grpc://"},
			Header: []postman.Header{},
			Body:   &postman.Body{Mode: postman.BodyModeRaw, Raw: "{}"},
		}
		editType = EditTypeGRPCRequest
	case "Service Bus (ASB)":
		req = &postman.Request{
			Method: "POST",
			URL:    postman.URL{Raw: "asb://"},
			Header: []postman.Header{},
			Body:   &postman.Body{Mode: postman.BodyModeRaw, Raw: "{}"},
		}
		editType = EditTypeRequest
	case "AMQP":
		req = &postman.Request{
			Method: "POST",
			URL:    postman.URL{Raw: "amqp://"},
			Header: []postman.Header{},
			Body:   &postman.Body{Mode: postman.BodyModeRaw, Raw: "{}"},
		}
		editType = EditTypeRequest
	case requestTypeBash:
		req = &postman.Request{
			Method: postman.MethodBash,
			URL:    postman.URL{Raw: postman.SchemeBash},
			Header: []postman.Header{},
			Body:   &postman.Body{Mode: postman.BodyModeRaw, Raw: bashRequestTemplate},
		}
		editType = EditTypeRequest
	default: // HTTP
		req = &postman.Request{
			Method: "GET",
			URL:    postman.URL{Raw: "https://"},
			Header: []postman.Header{},
		}
		editType = EditTypeRequest
	}

	m.editRequest = req.Clone()
	m.editItemName = "New Request"
	m.editOriginalName = ""
	m.editFieldCursor = 0
	m.editFieldMode = false
	m.editItemPath = append([]string{}, m.breadcrumb...)
	m.editType = editType
	m.editIsNewItem = true
	m.previousMode = ViewRequests
	m.mode = ViewEdit
	m.pathParams = make(map[string]string)
	m = m.startFieldCompletion()

	if editType == EditTypeGRPCRequest {
		m.grpcEditEndpoint = ""
		m.grpcEditMethod = ""
		m.grpcEditTLS = false
		m.setStatus("New gRPC request: set fields, :w to save, Esc to discard")
	} else {
		m.setStatus("New request: set fields, :w to save, Esc to discard")
	}

	return m
}

func (m Model) handleFieldEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	isMultiLineField := false
	if m.editType == EditTypeGRPCRequest {
		isMultiLineField = m.editFieldCursor == 3 || m.editFieldCursor == 4
	} else if m.editType == EditTypeRequest && m.editRequest != nil {
		headersIdx, bodyIdx := m.requestFieldIndices()
		isMultiLineField = m.editFieldCursor == headersIdx || m.editFieldCursor == bodyIdx
	}

	switch msg.Type {
	case tea.KeyEsc:
		// Commit whatever is in the field before exiting edit mode.
		if isMultiLineField && m.editRequest != nil {
			headersIdx, bodyIdx := m.requestFieldIndices()
			switch m.editType {
			case EditTypeRequest:
				switch m.editFieldCursor {
				case headersIdx:
					m.editRequest.Header = m.parseHeaders(m.editFieldTextArea.Value())
				case bodyIdx:
					if m.editRequest.Body == nil {
						m.editRequest.Body = &postman.Body{}
					}
					m.editRequest.Body.Raw = m.editFieldTextArea.Value()
				}
			case EditTypeGRPCRequest:
				switch m.editFieldCursor {
				case 3:
					m.editRequest.Header = m.parseHeaders(m.editFieldTextArea.Value())
				case 4:
					if m.editRequest.Body == nil {
						m.editRequest.Body = &postman.Body{Mode: postman.BodyModeRaw}
					}
					m.editRequest.Body.Raw = m.editFieldTextArea.Value()
				}
			}
			m.editFieldTextArea.Blur()
			m.editFieldTextArea.SetValue("")
		} else if !isMultiLineField && m.editRequest != nil {
			headersIdx, _ := m.requestFieldIndices()
			switch m.editType {
			case EditTypeRequest:
				switch m.editFieldCursor {
				case 0:
					m.editItemName = m.editFieldInput.Value()
				case 1:
					m.editRequest.Method = m.editFieldInput.Value()
				case 2:
					m.editRequest.URL.Raw = m.editFieldInput.Value()
				default:
					params := postman.ExtractPathParams(m.editRequest.URL)
					paramIdx := m.editFieldCursor - 3
					if paramIdx >= 0 && paramIdx < len(params) && m.editFieldCursor < headersIdx {
						m.pathParams[params[paramIdx]] = m.editFieldInput.Value()
					}
				}
			case EditTypeGRPCRequest:
				switch m.editFieldCursor {
				case 0:
					m.editItemName = m.editFieldInput.Value()
				case 1:
					m.grpcEditEndpoint = m.editFieldInput.Value()
					m.editRequest.URL.Raw = m.buildGRPCURL()
				case 2:
					m.grpcEditMethod = m.editFieldInput.Value()
					m.editRequest.URL.Raw = m.buildGRPCURL()
				}
			}
			m.editFieldInput.Blur()
			m.editFieldInput.SetValue("")
		}
		m.editFieldMode = false
		m.fieldCompletion = fieldCompletion{}
		m.setStatus("Field updated (use :w to save to file)")
		return m, nil

	case tea.KeyCtrlS:
		if isMultiLineField && m.editRequest != nil {
			headersIdx, bodyIdx := m.requestFieldIndices()
			switch m.editType {
			case EditTypeRequest:
				switch m.editFieldCursor {
				case headersIdx:
					m.editRequest.Header = m.parseHeaders(m.editFieldTextArea.Value())
				case bodyIdx:
					if m.editRequest.Body == nil {
						m.editRequest.Body = &postman.Body{}
					}
					m.editRequest.Body.Raw = m.editFieldTextArea.Value()
				}
			case EditTypeGRPCRequest:
				switch m.editFieldCursor {
				case 3:
					m.editRequest.Header = m.parseHeaders(m.editFieldTextArea.Value())
				case 4:
					if m.editRequest.Body == nil {
						m.editRequest.Body = &postman.Body{Mode: postman.BodyModeRaw}
					}
					m.editRequest.Body.Raw = m.editFieldTextArea.Value()
				}
			}
			m.editFieldMode = false
			m.fieldCompletion = fieldCompletion{}
			m.editFieldTextArea.Blur()
			m.setStatus("Field updated (use :w to save to file)")
			return m, nil
		}
		return m, nil

	case tea.KeyTab:
		if m.fieldCompletion.active() {
			if isMultiLineField {
				m.editFieldTextArea.SetValue(m.fieldCompletion.cycle(m.editFieldTextArea.Value()))
			} else {
				m.editFieldInput.SetValue(m.fieldCompletion.cycle(m.editFieldInput.Value()))
				m.editFieldInput.CursorEnd()
			}
		}
		return m, nil

	case tea.KeyEnter:
		if !isMultiLineField && m.editRequest != nil {
			switch m.editType {
			case EditTypeRequest:
				headersIdx, _ := m.requestFieldIndices()
				switch m.editFieldCursor {
				case 0:
					m.editItemName = m.editFieldInput.Value()
				case 1:
					m.editRequest.Method = m.editFieldInput.Value()
				case 2:
					m.editRequest.URL.Raw = m.editFieldInput.Value()
				default:
					params := postman.ExtractPathParams(m.editRequest.URL)
					paramIdx := m.editFieldCursor - 3
					if paramIdx >= 0 && paramIdx < len(params) && m.editFieldCursor < headersIdx {
						m.pathParams[params[paramIdx]] = m.editFieldInput.Value()
					}
				}
			case EditTypeGRPCRequest:
				switch m.editFieldCursor {
				case 0:
					m.editItemName = m.editFieldInput.Value()
				case 1:
					m.grpcEditEndpoint = m.editFieldInput.Value()
					m.editRequest.URL.Raw = m.buildGRPCURL()
				case 2:
					m.grpcEditMethod = m.editFieldInput.Value()
					m.editRequest.URL.Raw = m.buildGRPCURL()
				}
			}
			m.editFieldMode = false
			m.fieldCompletion = fieldCompletion{}
			m.editFieldInput.Blur()
			m.setStatus("Field updated (use :w to save to file)")
			return m, nil
		}
		m.editFieldTextArea, cmd = m.editFieldTextArea.Update(msg)
		return m, cmd

	default:
		if isMultiLineField {
			m.editFieldTextArea, cmd = m.editFieldTextArea.Update(msg)
			m.fieldCompletion = m.completeField(m.editFieldTextArea.Value())
		} else {
			m.editFieldInput, cmd = m.editFieldInput.Update(msg)
			m.fieldCompletion = m.completeField(m.editFieldInput.Value())
		}
		return m, cmd
	}
}

func (m Model) getRequestIdentifierByPath(collectionName string, breadcrumb []string, requestName string) string {
	path := strings.Join(breadcrumb, "/")
	if path != "" {
		return collectionName + "/" + path + "/" + requestName
	}
	return collectionName + "/" + requestName
}

func (m Model) isItemModified(itemID string) bool {
	return m.modifiedItems[itemID]
}

func (m Model) getEditFieldCount() int {
	switch m.editType {
	case EditTypeRequest:
		if m.editRequest != nil {
			return 5 + len(postman.ExtractPathParams(m.editRequest.URL))
		}
		return 5
	case EditTypeGRPCRequest:
		return len(grpcEditFieldNames)
	default:
		return 0
	}
}

func (m Model) editFieldNames() []string {
	if m.editType == EditTypeGRPCRequest {
		return grpcEditFieldNames
	}
	names := []string{"Name", "Method", "URL"}
	if m.editRequest != nil {
		for _, name := range postman.ExtractPathParams(m.editRequest.URL) {
			names = append(names, ":"+name)
		}
	}
	names = append(names, "Headers", "Body")
	return names
}

func (m Model) requestFieldIndices() (headersIdx, bodyIdx int) {
	pathParamCount := 0
	if m.editRequest != nil {
		pathParamCount = len(postman.ExtractPathParams(m.editRequest.URL))
	}
	return 3 + pathParamCount, 4 + pathParamCount
}

func (m Model) buildGRPCURL() string {
	scheme := "grpc"
	if m.grpcEditTLS {
		scheme = "grpcs"
	}
	if m.grpcEditMethod != "" {
		return scheme + "://" + m.grpcEditEndpoint + "/" + m.grpcEditMethod
	}
	return scheme + "://" + m.grpcEditEndpoint
}

// splitRequestItemID splits an item ID (see getRequestIdentifierByPath) into
// its collection, folder path and request name. ok is false when itemID has
// no request name.
func splitRequestItemID(itemID string) (collectionName string, folderPath []string, requestName string, ok bool) {
	parts := strings.Split(itemID, "/")
	if len(parts) < 2 {
		return "", nil, "", false
	}
	return parts[0], parts[1 : len(parts)-1], parts[len(parts)-1], true
}

func (m Model) navigateToChangedRequest(itemID string) Model {
	collectionName, folderPath, requestName, ok := splitRequestItemID(itemID)
	if !ok {
		m.setStatus("Invalid request ID")
		return m
	}

	m, found := m.showCollectionFolder(collectionName, folderPath)
	if !found {
		m.setStatus(fmt.Sprintf("Collection not found: %s", collectionName))
		return m
	}

	for i, item := range m.currentItems {
		if item.Name == requestName {
			m.cursor = i
			m.setStatus(fmt.Sprintf("Navigated to: %s", requestName))
			return m
		}
	}

	m.setStatus(fmt.Sprintf("Request not found: %s", requestName))
	return m
}

func (m Model) showChangeDiff(itemID string) Model {
	modifiedReq, hasModified := m.modifiedRequests[itemID]
	if !hasModified {
		m.setStatus("No modified request found")
		return m
	}

	collectionName, folderPath, requestName, ok := splitRequestItemID(itemID)
	if !ok {
		m.setStatus("Invalid request ID")
		return m
	}

	collection, exists := m.parser.GetCollection(collectionName)
	if !exists {
		m.setStatus("Collection not found")
		return m
	}

	originalReq := m.findOriginalRequest(collection.Items, folderPath, requestName)
	if originalReq == nil {
		m.setStatus("Original request not found")
		return m
	}

	m.previousMode = ViewChanges
	m.mode = ViewInfo
	m.currentInfoItem = &postman.Item{
		Name:    "Diff: " + requestName,
		Request: modifiedReq,
	}

	m.configureViewport(&m.infoViewport, strings.Join(m.buildItemInfoLines(), "\n"))

	m.setStatus("Showing diff (original → modified) (q to close)")

	return m
}

func (m Model) findOriginalRequest(items []postman.Item, folderPath []string, requestName string) *postman.Request {
	current := traverseToDepth(items, folderPath)
	if current == nil {
		return nil
	}

	for _, item := range current {
		if item.IsRequest() && item.Name == requestName {
			return item.Request
		}
	}

	return nil
}

func (m Model) getCurrentFieldValue() string {
	if m.editRequest == nil {
		return ""
	}
	switch m.editType {
	case EditTypeRequest:
		headersIdx, bodyIdx := m.requestFieldIndices()
		switch m.editFieldCursor {
		case 0:
			return m.editItemName
		case 1:
			return m.editRequest.Method
		case 2:
			return m.editRequest.URL.Raw
		case headersIdx:
			return headersToText(m.editRequest.Header)
		case bodyIdx:
			if m.editRequest.Body != nil {
				return m.editRequest.Body.Raw
			}
		default:
			params := postman.ExtractPathParams(m.editRequest.URL)
			paramIdx := m.editFieldCursor - 3
			if paramIdx >= 0 && paramIdx < len(params) {
				return m.pathParams[params[paramIdx]]
			}
		}
	case EditTypeGRPCRequest:
		switch m.editFieldCursor {
		case 0:
			return m.editItemName
		case 1:
			return m.grpcEditEndpoint
		case 2:
			return m.grpcEditMethod
		case 3:
			return headersToText(m.editRequest.Header)
		case 4:
			if m.editRequest.Body != nil {
				return m.editRequest.Body.Raw
			}
		case grpcFieldTLS:
			if m.grpcEditTLS {
				return "Enabled"
			}
			return "Disabled (insecure)"
		case grpcFieldInjectDefaults:
			return onOffLabel(m.editRequest.InjectDefaults)
		}
	}
	return ""
}

func headersToText(headers []postman.Header) string {
	if len(headers) == 0 {
		return ""
	}
	var lines []string
	for _, h := range headers {
		lines = append(lines, h.Key+": "+h.Value)
	}
	return strings.Join(lines, "\n")
}

func (m Model) parseHeaders(text string) []postman.Header {
	if text == "" {
		return []postman.Header{}
	}

	var headers []postman.Header
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if key != "" {
				headers = append(headers, postman.Header{
					Key:   key,
					Value: value,
				})
			}
		}
	}
	return headers
}

func (m Model) updateRequestInCollection(path []string, originalName string, newName string, updatedRequest *postman.Request) bool {
	if m.collection == nil || updatedRequest == nil {
		return false
	}

	items := traverseToDepthPtr(&m.collection.Items, path)
	if items == nil {
		return false
	}

	for i := range *items {
		if (*items)[i].IsRequest() && (*items)[i].Name == originalName {
			(*items)[i].Name = newName
			(*items)[i].Request = updatedRequest
			return true
		}
	}

	return false
}

// insertItemAtCursor inserts item after the current cursor position (or at the end when
// search is active or the list is empty), saves the collection, and refreshes the view.
func (m Model) insertItemAtCursor(item postman.Item) Model {
	if m.collection == nil {
		m.setStatus("No collection loaded")
		return m
	}

	if m.isCombinedRoot(m.breadcrumb) {
		return m.blockCombinedRootEdit()
	}

	items := traverseToDepthPtr(&m.collection.Items, m.breadcrumb)
	if items == nil {
		m.setStatus("Error: Could not find folder")
		return m
	}

	insertIdx := len(*items)
	if !m.searchActive && m.cursor < len(*items) {
		insertIdx = m.cursor + 1
	}

	*items = append(*items, postman.Item{})
	copy((*items)[insertIdx+1:], (*items)[insertIdx:])
	(*items)[insertIdx] = item

	m.markCollectionModified(m.breadcrumb)

	if err := m.saveOwningCollection(m.breadcrumb); err != nil {
		m.setStatus(fmt.Sprintf("Added %q but failed to save: %v", item.Name, err))
		return m
	}

	m = m.refreshCurrentView()
	m.cursor = insertIdx
	m.setStatus(fmt.Sprintf("Added: %s", item.Name))
	return m
}

func (m Model) duplicateRequest(item postman.Item, folderPath []string) Model {
	if m.collection == nil || !item.IsRequest() || item.Request == nil {
		m.setStatus("Error: Cannot duplicate request")
		return m
	}

	duplicatedItem := postman.Item{
		Name:        item.Name + " (copy)",
		Request:     item.Request.Clone(),
		Description: item.Description,
	}

	items := traverseToDepthPtr(&m.collection.Items, folderPath)
	if items == nil {
		m.setStatus("Error: Could not find folder in breadcrumb")
		return m
	}

	*items = append(*items, duplicatedItem)

	m.markCollectionModified(folderPath)

	if err := m.saveOwningCollection(folderPath); err != nil {
		m.setStatus(fmt.Sprintf("Failed to save collection: %v", err))
		return m
	}

	m = m.refreshCurrentView()
	m.cursor = len(m.currentItems) - 1
	m.setStatus(fmt.Sprintf("Duplicated request: %s", duplicatedItem.Name))

	return m
}

func (m Model) deleteRequest(item postman.Item, folderPath []string) Model {
	if m.collection == nil || !item.IsRequest() {
		m.setStatus("Error: Cannot delete request")
		return m
	}

	items := traverseToDepthPtr(&m.collection.Items, folderPath)
	if items == nil {
		m.setStatus("Error: Could not find folder in breadcrumb")
		return m
	}

	for i := range *items {
		if (*items)[i].Name == item.Name && (*items)[i].IsRequest() {
			*items = append((*items)[:i], (*items)[i+1:]...)
			break
		}
	}

	m.markCollectionModified(folderPath)

	if err := m.saveOwningCollection(folderPath); err != nil {
		m.setStatus(fmt.Sprintf("Failed to save collection: %v", err))
		return m
	}

	m = m.refreshCurrentView()
	if m.cursor >= len(m.currentItems) && m.cursor > 0 {
		m.cursor = len(m.currentItems) - 1
	}
	m.setStatus(fmt.Sprintf("Deleted request: %s", item.Name))

	return m
}

// captureSession is the session to save: where the TUI is and what it shows.
func (m Model) captureSession() postman.Session {
	collectionName := ""
	if m.collection != nil && !m.isViewingMergedCollection() {
		collectionName = m.collection.Info.Name
	}

	environmentName := ""
	if m.environment != nil && !m.isViewingMergedEnvironment() {
		environmentName = m.environment.Name
	}

	tui := postman.Session{
		Common:          session.Common{View: sessionViewName(m.mode), TopBarHidden: m.topBarHidden},
		CollectionName:  collectionName,
		EnvironmentName: environmentName,
		CombinedView:    m.isViewingMergedCollection(),
		Breadcrumb:      m.breadcrumb,
		Watches:         m.watchedRequests(),
	}
	if key := m.selectedSessionKey(); key != "" {
		tui.Select(tui.View, key)
	}

	return tui
}

// saveSession writes the session, remembering it so an unchanged one is not written again.
func (m *Model) saveSession() {
	captured := m.captureSession()
	if err := m.parser.SaveSession(captured); err != nil {
		return
	}
	m.savedSession = captured
	m.sessionSavedAt = time.Now()
}

// saveSessionIfChanged saves a changed view or selection, at most once per sessionSaveInterval so
// holding j does not write the file on every row. Quitting always saves the final state.
func (m *Model) saveSessionIfChanged(now time.Time) {
	if now.Sub(m.sessionSavedAt) < sessionSaveInterval {
		return
	}
	if reflect.DeepEqual(m.captureSession(), m.savedSession) {
		return
	}
	m.saveSession()
}

// restoreSession reopens the previous session's view and resumes its
// watches. The command waits for the listeners it started.
func (m Model) restoreSession() (Model, tea.Cmd) {
	saved, err := m.parser.LoadSession()
	if err != nil || (saved.View == "" && saved.LegacyMode == nil) {
		m.setStatus("No previous session found")
		return m, nil
	}
	return m.restoreSessionView(&saved).resumeListeners(saved.Watches)
}

// restoreSessionView restores session in the shared order: view, then
// selection, then the top bar.
func (m Model) restoreSessionView(session *postman.Session) Model {
	m = m.restoreSessionPlace(session)
	m.topBarHidden = session.TopBarHidden
	return m
}

// restoreSessionPlace reopens the collection, environment, view and selection
// session recorded.
func (m Model) restoreSessionPlace(session *postman.Session) Model {

	collectionRestored := true
	if session.CombinedView {
		if merged := m.parser.MergedCollection(); merged != nil {
			m.collection = merged
			m.mergedCollectionActive = true
		} else {
			collectionRestored = false
		}
	} else if session.CollectionName != "" {
		if collection, exists := m.parser.GetCollection(session.CollectionName); exists {
			m.collection = collection
		} else {
			collectionRestored = false
		}
	}

	if session.EnvironmentName != "" {
		if environment, exists := m.parser.GetEnvironment(session.EnvironmentName); exists {
			m.environment = environment
		}
	}

	// Active environments (marked with space, persisted across sessions) take
	// precedence over the single last-viewed environment above.
	if merged := m.parser.MergedEnvironment(); merged != nil {
		m.environment = merged
		m.mergedEnvironmentActive = true
	}

	m.mode = restorableSessionMode(savedViewState(session), m.collection != nil)
	m.breadcrumb = session.Breadcrumb

	switch m.mode {
	case ViewCollections:
		m = m.loadCollectionsList()
	case ViewRequests:
		if len(session.Breadcrumb) == 0 {
			m = m.loadRequestsList()
		} else {
			current := traverseToDepth(m.collection.Items, session.Breadcrumb)
			if current == nil {
				m.setStatus("Could not restore folder path")
				m = m.loadRequestsList()
				return m
			}
			m.breadcrumb = session.Breadcrumb
			m = m.applyTreeItems(current, m.breadcrumb)
		}
	case ViewEnvironments:
		m = m.loadEnvironmentsList()
	case ViewVariables:
		m = m.loadVariablesList()
	}
	m = m.restoreSessionSelection(session)

	if collectionRestored {
		m.setStatus("Session restored")
	} else {
		m.setStatus("Session restored (previous collection not found)")
	}
	return m
}

// restorableSessionMode maps the saved view onto one restoreSessionView can
// rebuild. Overlay views (Info, Response, History, …) depend on transient
// state that isn't persisted, so they reopen the requests list beneath them;
// without a collection (renamed/removed, or no active collections left for the
// combined view) the collections list is shown instead of an empty screen.
func restorableSessionMode(saved ViewState, hasCollection bool) ViewState {
	switch saved {
	case ViewCollections, ViewEnvironments, ViewVariables:
		return saved
	}
	if hasCollection {
		return ViewRequests
	}
	return ViewCollections
}

func (m Model) saveActiveWorkflow() (Model, error) {
	if m.collection == nil {
		return m, fmt.Errorf("no collection loaded")
	}
	collectionPath, exists := m.parser.GetCollectionPath(m.workflowCollectionName())
	if !exists {
		return m, fmt.Errorf("collection path not found")
	}
	wfPath := workflow.WorkflowPath(collectionPath, m.activeWorkflow.ID)
	return m, workflow.SaveWorkflow(m.activeWorkflow, wfPath)
}

func (m Model) findItemByPath(path []string, itemName string) *postman.Item {
	if m.collection == nil {
		return nil
	}

	current := traverseToDepth(m.collection.Items, path)
	if current == nil {
		return nil
	}

	for i := range current {
		if current[i].Name == itemName {
			return &current[i]
		}
	}
	return nil
}

// activateWorkflow makes wf the active workflow of the collection the workflow
// commands are scoped to now, so its folder steps keep resolving there however
// the scope changes later (the combined view rescopes to the cursor).
func (m Model) activateWorkflow(wf *workflow.Workflow) Model {
	m.activeWorkflow = wf
	m.activeWorkflowCollection = m.workflowCollectionName()
	if m.isViewingMergedCollection() {
		m.combinedWorkflowCollection = m.activeWorkflowCollection
	}
	return m.showLatestWorkflowRun()
}

// startWorkflowPartial runs a contiguous range of steps [fromIdx, toIdx] without the workflow's script logic.
func (m Model) startWorkflowPartial(wf *workflow.Workflow, fromIdx, toIdx int) (Model, tea.Cmd) {
	var rangeDesc string
	switch {
	case fromIdx == toIdx:
		rangeDesc = fmt.Sprintf("step: %s", wf.Steps[fromIdx].ID)
	case fromIdx == 0:
		rangeDesc = fmt.Sprintf("up to: %s", wf.Steps[toIdx].ID)
	default:
		rangeDesc = fmt.Sprintf("from: %s", wf.Steps[fromIdx].ID)
	}
	runLabel := fmt.Sprintf("%s (%s)", wf.Name, rangeDesc)
	return m.runWorkflowPart(wf, workflow.PartialScript(wf.Steps, fromIdx, toIdx), runLabel)
}

// runWorkflowPart runs part of wf with script. The steps it does not run keep
// their results from wf's previous run, and folder steps take their sub-steps'
// status (see workflow.MergePartialRun), so a step run alone inside a
// sub-workflow shows its folder steps running.
func (m Model) runWorkflowPart(wf *workflow.Workflow, script, runLabel string) (Model, tea.Cmd) {
	previous := m.workflowState
	ranBefore := m.activeWorkflow == wf && previous.WorkflowID == wf.ID && len(previous.Steps) > 0
	m, cmd := m.runWorkflowScript(wf, script, runLabel)
	if cmd == nil {
		return m, cmd
	}
	base := workflow.ExecutionState{}
	if ranBefore {
		m.workflowState = previous
		base = previous
	}
	m.partialRunBase = &base
	return m, cmd
}

// resolveStepItem finds the postman.Item for a workflow step by traversing the collection.
func (m Model) resolveStepItem(requestPath string) (*postman.Item, []string, error) {
	return resolveItemPath(m.workflowCollection(), requestPath)
}

// resolveItemPath finds the item at requestPath ("Folder/Request") in collection
// and returns it with its folder path.
func resolveItemPath(collection *postman.Collection, requestPath string) (*postman.Item, []string, error) {
	if collection == nil {
		return nil, nil, fmt.Errorf("no collection loaded")
	}
	parts := postman.SplitItemPath(requestPath)
	if len(parts) == 0 {
		return nil, nil, fmt.Errorf("empty request path")
	}

	folderPath := parts[:len(parts)-1]
	itemName := parts[len(parts)-1]

	current := collection.Items
	for _, folder := range folderPath {
		found := false
		for i := range current {
			if current[i].Name == folder {
				current = current[i].Items
				found = true
				break
			}
		}
		if !found {
			return nil, nil, fmt.Errorf("folder %q not found", folder)
		}
	}

	for i := range current {
		if current[i].Name == itemName {
			return &current[i], folderPath, nil
		}
	}
	return nil, nil, fmt.Errorf("request %q not found in collection", itemName)
}

// editWorkflowStepRequest navigates to the step's underlying request and enters edit mode.
func (m Model) editWorkflowStepRequest() (Model, tea.Cmd) {
	step, ok := m.selectedWorkflowStep()
	if !ok {
		m.setStatus("No step selected")
		return m, nil
	}
	item, folderPath, err := m.resolveStepItem(step.Target())
	if err != nil {
		m.setStatus(fmt.Sprintf("Cannot find request %q: %v", step.Target(), err))
		return m, nil
	}
	if !item.IsRequest() {
		m.setStatus(fmt.Sprintf("%q is a folder, not a request", step.Target()))
		return m, nil
	}

	// Set breadcrumb so saveEdit() can locate the item in the collection.
	m.breadcrumb = m.workflowViewPath(folderPath)
	m.previousMode = ViewWorkflows
	m = m.enterEditMode(*item, m.breadcrumb)
	return m, nil
}

// showWorkflowStepInfo opens the Info view for the step's underlying request.
func (m Model) showWorkflowStepInfo() (Model, tea.Cmd) {
	step, ok := m.selectedWorkflowStep()
	if !ok {
		m.setStatus("No step selected")
		return m, nil
	}
	item, folderPath, err := m.resolveStepItem(step.Target())
	if err != nil {
		m.setStatus(fmt.Sprintf("Cannot find %q: %v", step.Target(), err))
		return m, nil
	}

	m.currentInfoItem = item
	m.previousMode = ViewWorkflows
	m.mode = ViewInfo

	// The info sections resolve variables and dependencies at the breadcrumb,
	// which points at the requests view, not at the step's request.
	stepInfoModel := m
	stepInfoModel.breadcrumb = m.workflowViewPath(folderPath)
	lines := stepInfoModel.buildItemInfoLines()
	if ss := m.selectedRunStepState(); ss != nil {
		lines = append(lines, "")
		lines = append(lines, m.stepLogLines(ss)...)
		lines = append(lines, "")
		lines = append(lines, stepExchangeLines(m, ss)...)
	}
	m.configureViewport(&m.infoViewport, strings.Join(lines, "\n"))
	m.setStatus(fmt.Sprintf("Inspecting: %s  (esc to return to workflow)", step.Target()))
	return m, nil
}

// openWorkflowStep opens a request step's response; a folder step sends no
// response of its own, so it opens its info and logs, where a failure that
// happened before any of its requests ran (an empty folder, a failed
// pre-script) is reported.
func (m Model) openWorkflowStep() (Model, tea.Cmd) {
	if step, ok := m.selectedWorkflowStep(); ok && step.IsFolder() {
		return m.showWorkflowStepInfo()
	}
	return m.showWorkflowStepResponse()
}

// showWorkflowStepResponse opens the Response view for the step's last executed response.
func (m Model) showWorkflowStepResponse() (Model, tea.Cmd) {
	step, ok := m.selectedWorkflowStep()
	if !ok {
		m.setStatus("No step selected")
		return m, nil
	}
	if m.collection == nil {
		m.setStatus("No collection loaded")
		return m, nil
	}

	response, execution := m.selectedStepResponse()
	if response == nil {
		m.setStatus("No response for this step. Run the workflow first.")
		return m, nil
	}

	m.lastResponse = response
	m.lastTestResult = nil
	if execution != nil {
		m.lastTestResult = execution.TestResult
	}
	m.lastExecutedItemID = m.workflowStepItemID(step.Request)
	m.responsePanelItem = nil
	m.previousMode = ViewWorkflows
	m.mode = ViewResponse

	m.configureViewport(&m.responseViewport, strings.Join(m.responseViewLines(), "\n"))
	m.setStatus(fmt.Sprintf("Response for %s (esc to return, %s to resend the step)", step.ID, runKey))
	return m, nil
}

// handleDeleteWorkflowStepKey asks before deleting the selected step; without one,
// deleteWorkflowStep reports why nothing can be deleted.
func handleDeleteWorkflowStepKey(m Model) (Model, tea.Cmd) {
	index, err := m.selectedTopLevelStepIndex()
	if err != nil {
		return m.deleteWorkflowStep()
	}
	step := m.activeWorkflow.Steps[index]
	return m.confirmDeletion(fmt.Sprintf("step %q", step.ID), Model.deleteWorkflowStep), nil
}

// deleteWorkflowStep removes the currently selected step and saves the workflow.
func (m Model) deleteWorkflowStep() (Model, tea.Cmd) {
	if m.activeWorkflow == nil || len(m.activeWorkflow.Steps) == 0 {
		m.setStatus("No step to delete")
		return m, nil
	}
	index, err := m.selectedTopLevelStepIndex()
	if err != nil {
		m.setStatus(fmt.Sprintf("Cannot delete step: %v", err))
		return m, nil
	}
	if m.collection == nil {
		m.setStatus("No collection loaded")
		return m, nil
	}

	deletedID := m.activeWorkflow.Steps[index].ID
	m.activeWorkflow.Steps = append(
		m.activeWorkflow.Steps[:index],
		m.activeWorkflow.Steps[index+1:]...,
	)

	m.workflowCursor = min(m.workflowCursor, max(len(m.workflowTreeRows())-1, 0))

	if m, err = m.saveActiveWorkflow(); err != nil {
		m.setStatus(fmt.Sprintf("Deleted step %q but failed to save: %v", deletedID, err))
		return m, nil
	}

	m.setStatus(fmt.Sprintf("Deleted step %q", deletedID))
	return m, nil
}

func (m Model) startWorkflow(wf *workflow.Workflow) (Model, tea.Cmd) {
	return m.runWorkflowScript(wf, wf.Script, "workflow: "+wf.Name)
}

// runWorkflowScript runs wf's steps with script in place of wf's own. wf stays
// the active workflow unchanged, so a partial run never replaces the full
// script that later runs and saves use.
func (m Model) runWorkflowScript(wf *workflow.Workflow, script, runLabel string) (Model, tea.Cmd) {
	if m.workflowCollection() == nil {
		m.setStatus("Load a collection first")
		return m, nil
	}
	if m.workflowChan != nil {
		m.setStatus("Workflow already running")
		return m, nil
	}

	m = m.activateWorkflow(wf)
	m.workflowRunKey = m.workflowRunKeyOf(wf, m.activeWorkflowCollection)
	m.partialRunBase = nil
	m.workflowState = workflow.ExecutionState{
		WorkflowID:   wf.ID,
		WorkflowName: wf.Name,
		Status:       workflow.StatusPending,
		StepIndex:    make(map[string]*workflow.StepState),
	}
	for _, s := range wf.Steps {
		ss := &workflow.StepState{ID: s.ID, Request: s.Request, Status: workflow.StatusPending}
		m.workflowState.Steps = append(m.workflowState.Steps, ss)
		m.workflowState.StepIndex[s.ID] = ss
	}

	environment, opts, err := m.runConfig()
	if err != nil {
		m.setError("Cannot run "+runLabel, err)
		return m, nil
	}

	if m.mode != ViewWorkflows {
		m.previousMode = m.mode
		m.mode = ViewWorkflows
	}
	m = m.revealWorkflowInTree(wf)
	m.setStatus("Running " + runLabel)
	if !m.runSettings.isDefault() {
		m.setStatus(m.statusMessage + " (" + m.runSettings.describe() + ")")
	}

	runWf := *wf
	runWf.Script = script
	return m.launchRun(environment, func(ctx context.Context, runner *workflow.Runner, onChange func(workflow.ExecutionState)) workflow.ExecutionState {
		return runner.Run(ctx, &runWf, opts, onChange)
	})
}

// launchRun runs a workflow against environment in a goroutine, streaming
// state snapshots to the TUI until it finishes.
func (m Model) launchRun(environment *postman.Environment, run workflowRun) (Model, tea.Cmd) {
	progressChan := make(chan workflowProgressMsg, workflowProgressBuffer)
	m.workflowChan = progressChan

	runner := workflow.NewRunner(m.workflowCollection(), environment, m.runEngine).
		WithFolderWorkflows(m.folderWorkflowSource(m.workflowCollectionName())).
		WithSentRequests(func(sent workflow.SentRequest) { progressChan <- workflowProgressMsg{Sent: &sent} })
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelWorkflowRun = cancel
	m.abortWorkflowStep = runner.Abort
	m.workflowRunGeneration++

	return m, tea.Batch(
		func() tea.Msg {
			streamWorkflowRun(ctx, runner, run, progressChan)
			return nil
		},
		waitForWorkflow(progressChan),
		tickWorkflowElapsed(m.workflowRunGeneration),
	)
}

// streamWorkflowRun runs run, sending each state snapshot and then the final
// state on progress. The final state must queue behind the snapshots: reported
// any other way it can overtake them, and a stale snapshot (steps still
// running) then lands after the run is done.
func streamWorkflowRun(ctx context.Context, runner *workflow.Runner, run workflowRun, progress chan<- workflowProgressMsg) {
	finalState := run(ctx, runner, func(state workflow.ExecutionState) {
		progress <- workflowProgressMsg{State: state}
	})
	progress <- workflowProgressMsg{State: finalState, Done: true}
}

func splitLines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

// saveCurrentPathParams persists the current edit session path params into requestPathParams.
func (m Model) saveCurrentPathParams() Model {
	if len(m.pathParams) == 0 {
		return m
	}
	itemID := m.requestItemID(m.editItemPath, m.editOriginalName)
	if m.requestPathParams == nil {
		m.requestPathParams = make(map[string]map[string]string)
	}
	stored := make(map[string]string)
	for k, v := range m.pathParams {
		if v != "" {
			stored[k] = v
		}
	}
	if len(stored) > 0 {
		m.requestPathParams[itemID] = stored
	}
	return m
}

// detectVarPrefix checks if value contains an unclosed {{ and returns the partial name after it.
func detectVarPrefix(value string) (prefix string, active bool) {
	idx := strings.LastIndex(value, "{{")
	if idx == -1 {
		return "", false
	}
	afterOpen := value[idx+2:]
	if strings.Contains(afterOpen, "}}") {
		return "", false
	}
	return afterOpen, true
}

// applyPathParamsToReq returns a copy of req with :paramName replaced by stored values.
func applyPathParamsToReq(req *postman.Request, params map[string]string) *postman.Request {
	if req == nil || len(params) == 0 {
		return req
	}
	modified := req.Clone()
	for name, value := range params {
		if value == "" {
			continue
		}
		modified.URL.Raw = strings.ReplaceAll(modified.URL.Raw, ":"+name, value)
		for i, seg := range modified.URL.Path {
			if seg == ":"+name {
				modified.URL.Path[i] = value
			}
		}
	}
	return modified
}
