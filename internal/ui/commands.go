package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CommandHandler func(Model, []string) (Model, tea.Cmd)

type KeyHandler func(Model) (Model, tea.Cmd)

type Command struct {
	Name        string
	Aliases     []string
	Description string
	ShortHelp   string
	Handler     CommandHandler
	AvailableIn []ViewState
}

type KeyBinding struct {
	Keys        []string
	Description string
	ShortHelp   string
	Handler     KeyHandler
	AvailableIn []ViewState
	// Navigation bindings are listed in the status bar help line instead of the top bar shortcuts.
	Navigation bool
	// Repeatable bindings are what repeatLastActionKey repeats, like Vim's ".".
	Repeatable bool
	// Available, when set, must also hold for the binding to handle its keys; otherwise the key
	// falls through to the next binding.
	Available func(Model) bool
}

const helpSeparator = " | "

type CommandRegistry struct {
	commands    map[string]*Command
	keyBindings []*KeyBinding
}

func NewCommandRegistry() *CommandRegistry {
	registry := &CommandRegistry{
		commands:    make(map[string]*Command),
		keyBindings: []*KeyBinding{},
	}
	registry.registerCommands()
	registry.registerKeyBindings()
	return registry
}

func (cr *CommandRegistry) registerCommands() {
	commands := []*Command{
		{
			Name:        "collections",
			Aliases:     []string{"c", "col"},
			Description: "Switch to collections view",
			ShortHelp:   ":c",
			Handler:     handleCollectionsCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "requests",
			Aliases:     []string{"r", "req", "request"},
			Description: "Switch to requests view",
			ShortHelp:   ":r",
			Handler:     handleRequestsCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "load",
			Aliases:     []string{"l"},
			Description: "Load a collection from file path",
			ShortHelp:   ":l",
			Handler:     handleLoadCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "loadenv",
			Aliases:     []string{"le", "env-load"},
			Description: "Load an environment from file path",
			ShortHelp:   ":le",
			Handler:     handleLoadEnvCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "environments",
			Aliases:     []string{"e", "env", "envs"},
			Description: "Switch to environments view",
			ShortHelp:   ":e",
			Handler:     handleEnvironmentsCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "variables",
			Aliases:     []string{"v", "var", "vars"},
			Description: "Show all variables",
			ShortHelp:   ":v",
			Handler:     handleVariablesCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "cvars",
			Aliases:     []string{"cv"},
			Description: "Edit the current collection's own variables",
			ShortHelp:   ":cv",
			Handler:     handleCollectionVariablesCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "info",
			Aliases:     []string{"i"},
			Description: "Show info for selected item",
			ShortHelp:   ":i",
			Handler:     handleInfoCommand,
			AvailableIn: []ViewState{ViewRequests, ViewCollections},
		},
		{
			Name:        "edit",
			Aliases:     []string{},
			Description: "Edit selected request",
			ShortHelp:   ":edit",
			Handler:     handleEditCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "edit-script",
			Aliases:     []string{"es"},
			Description: "Edit scripts for selected request",
			ShortHelp:   ":es",
			Handler:     handleEditScriptCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "write",
			Aliases:     []string{"w"},
			Description: "Save changes",
			ShortHelp:   ":w",
			Handler:     handleWriteCommand,
			AvailableIn: []ViewState{ViewEdit},
		},
		{
			Name:        "wq",
			Aliases:     []string{},
			Description: "Save changes and quit application",
			ShortHelp:   ":wq",
			Handler:     handleWriteQuitCommand,
			AvailableIn: []ViewState{ViewEdit, ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "changes",
			Aliases:     []string{"ch"},
			Description: "Show unsaved changes",
			ShortHelp:   ":changes",
			Handler:     handleChangesCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "session",
			Aliases:     []string{"restore"},
			Description: "Restore the last session (collection, folder, cursor)",
			ShortHelp:   ":session",
			Handler:     handleSessionCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "duplicate",
			Aliases:     []string{"dup"},
			Description: "Duplicate selected request",
			ShortHelp:   ":dup",
			Handler:     handleDuplicateCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "delete",
			Aliases:     []string{"del"},
			Description: "Delete selected request",
			ShortHelp:   ":del",
			Handler:     handleDeleteCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "quit",
			Aliases:     []string{"q", "exit"},
			Description: "Quit application",
			ShortHelp:   ":q",
			Handler:     handleQuitCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewResponse, ViewInfo, ViewEnvironments, ViewVariables, ViewEdit, ViewWorkflows, ViewWorkflowRun},
		},
		{
			Name:        "help",
			Aliases:     []string{"h", "?"},
			Description: "Show help",
			ShortHelp:   ":h",
			Handler:     handleHelpCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewResponse, ViewInfo, ViewEnvironments, ViewVariables, ViewEdit},
		},
		{
			Name:        "debug",
			Aliases:     []string{"d"},
			Description: "Show debug information",
			ShortHelp:   ":d",
			Handler:     handleDebugCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Name:        "logs",
			Aliases:     []string{"log"},
			Description: "Show session logs",
			ShortHelp:   ":logs",
			Handler:     handleLogsCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewResponse, ViewInfo, ViewJSON},
		},
		{
			Name:        "runopts",
			Aliases:     []string{"ro"},
			Description: "Run options for workflow/folder runs: stop on|off, iterations <n>, env <name>|active, data <file>|off, reset",
			ShortHelp:   ":runopts",
			Handler:     handleRunOptsCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewWorkflowRun},
		},
		{
			Name:        "history",
			Aliases:     []string{"hist", "hi"},
			Description: "Show history of all requests (replay, diff, delete)",
			ShortHelp:   ":hist",
			Handler:     handleHistoryCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewResponse, ViewHistory},
		},
		{
			Name:        "listeners",
			Aliases:     []string{"lis"},
			Description: "Show messages seen by PEEK listeners (" + toggleListenerKey + " watches a request)",
			ShortHelp:   ":lis",
			Handler:     handleListenersCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewResponse, ViewHistory, ViewListeners},
		},
		{
			Name:        "dependencies",
			Aliases:     []string{"deps"},
			Description: "Show the selected request's dependency graph",
			ShortHelp:   ":deps",
			Handler:     handleDependencyGraphCommand,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Name:        "timing",
			Aliases:     []string{"t"},
			Description: "Show timing breakdown of the response",
			ShortHelp:   ":t",
			Handler:     handleTimingCommand,
			AvailableIn: []ViewState{ViewResponse},
		},
		{
			Name:        "wf",
			Aliases:     []string{"workflow", "workflows"},
			Description: "Manage and run workflows (:wf [run|new] <name>)",
			ShortHelp:   ":wf",
			Handler:     handleWorkflowCommand,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewWorkflowRun},
		},
	}

	for _, cmd := range commands {
		cr.commands[cmd.Name] = cmd
		for _, alias := range cmd.Aliases {
			cr.commands[alias] = cmd
		}
	}
}

func (cr *CommandRegistry) registerKeyBindings() {
	cr.keyBindings = []*KeyBinding{
		{
			Keys:        []string{"q"},
			Description: "quit",
			ShortHelp:   "q",
			Handler:     handleQuitKey,
			AvailableIn: []ViewState{ViewCollections},
			Navigation:  true,
		},
		{
			Keys:        []string{"q"},
			Description: "back",
			ShortHelp:   "q",
			Handler:     handleBackOutKey,
			AvailableIn: []ViewState{ViewRequests, ViewEnvironments, ViewVariables},
			Navigation:  true,
		},
		{
			Keys:        []string{"ctrl+v"},
			Description: "Paste curl as request",
			ShortHelp:   "ctrl+v",
			Handler:     handlePasteCurlKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{"enter"},
			Description: "select",
			ShortHelp:   "enter",
			Handler:     handleEnterKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewResponse, ViewEnvironments, ViewChanges, ViewWorkflows, ViewSavedResponses},
			Navigation:  true,
		},
		{
			Keys:        []string{" "},
			Description: "toggle active (merge several, enter shows them combined)",
			ShortHelp:   "space",
			Handler:     handleToggleActiveCollectionKey,
			AvailableIn: []ViewState{ViewCollections},
			Navigation:  true,
		},
		{
			Keys:        []string{" "},
			Description: "toggle active (merge several, enter shows them combined)",
			ShortHelp:   "space",
			Handler:     handleToggleActiveEnvironmentKey,
			AvailableIn: []ViewState{ViewEnvironments},
			Navigation:  true,
		},
		{
			Keys:        []string{"enter"},
			Description: "replay",
			ShortHelp:   "enter",
			Handler:     Model.replayHistoryEntry,
			AvailableIn: []ViewState{ViewHistory},
			Navigation:  true,
		},
		{
			Keys:        []string{"enter"},
			Description: "inspect",
			ShortHelp:   "enter",
			Handler:     Model.showListenedMessage,
			AvailableIn: []ViewState{ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{toggleListenerKey},
			Description: "Watch PEEK request or folder (start/stop)",
			ShortHelp:   toggleListenerKey,
			Handler:     handleToggleListenerKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{runKey},
			Description: "Resend message",
			ShortHelp:   runKey,
			Handler:     handleResendListenedMessageKey,
			AvailableIn: listenedMessageModes,
		},
		{
			Keys:        []string{saveListenedMessageKey},
			Description: "Save message as request",
			ShortHelp:   saveListenedMessageKey,
			Handler:     handleSaveListenedMessageKey,
			AvailableIn: listenedMessageModes,
		},
		{
			Keys:        []string{copyListenedMessageKey},
			Description: "Copy message body",
			ShortHelp:   copyListenedMessageKey,
			Handler:     handleCopyListenedMessageKey,
			AvailableIn: listenedMessageModes,
		},
		{
			Keys:        []string{keyOpenReadOnly},
			Description: "Open message(s) as JSON in editor",
			ShortHelp:   keyOpenReadOnly,
			Handler:     handleOpenListenedMessagesKey,
			AvailableIn: listenedMessageModes,
		},
		{
			Keys:        []string{pauseListenersKey},
			Description: "Pause/resume listing new messages",
			ShortHelp:   pauseListenersKey,
			Handler:     handlePauseListenersKey,
			AvailableIn: []ViewState{ViewListeners},
		},
		{
			Keys:        []string{listenerFilterKey},
			Description: "Show one listener's messages (cycle)",
			ShortHelp:   listenerFilterKey,
			Handler:     handleListenerFilterKey,
			AvailableIn: []ViewState{ViewListeners},
		},
		{
			Keys:        []string{nextListenedMessageKey},
			Description: "next message",
			ShortHelp:   nextListenedMessageKey,
			Handler:     handleNextListenedMessageKey,
			AvailableIn: []ViewState{ViewListenerMessage},
			Navigation:  true,
		},
		{
			Keys:        []string{previousListenedMessageKey},
			Description: "previous message",
			ShortHelp:   previousListenedMessageKey,
			Handler:     handlePreviousListenedMessageKey,
			AvailableIn: []ViewState{ViewListenerMessage},
			Navigation:  true,
		},
		{
			Keys:        []string{listenersViewKey},
			Description: "Listeners (watched messages)",
			ShortHelp:   listenersViewKey,
			Handler:     handleListenersViewKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewResponse, ViewHistory},
		},
		{
			Keys:        []string{clearListenedMessagesKey},
			Description: "Clear messages",
			ShortHelp:   clearListenedMessagesKey,
			Handler:     handleClearListenedMessagesKey,
			AvailableIn: []ViewState{ViewListeners},
		},
		{
			Keys:        []string{historyDiffKey},
			Description: "Diff with current response",
			ShortHelp:   historyDiffKey,
			Handler:     Model.showHistoryDiff,
			AvailableIn: []ViewState{ViewHistory},
		},
		{
			Keys:        []string{deleteHistoryEntryKey},
			Description: "Delete history entry",
			ShortHelp:   deleteHistoryEntryKey,
			Handler:     handleDeleteHistoryEntryKey,
			AvailableIn: []ViewState{ViewHistory},
		},
		{
			Keys:        []string{requestHistoryKey},
			Description: "Request history (selected request)",
			ShortHelp:   requestHistoryKey,
			Handler:     Model.openSelectedRequestHistory,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables},
		},
		{
			Keys:        []string{runKey},
			Description: "Execute request/run folder",
			ShortHelp:   runKey,
			Handler:     handleExecuteKey,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{runWithPrerequisitesKey},
			Description: "Run stale prerequisites, then request",
			ShortHelp:   runWithPrerequisitesKey,
			Handler:     handleRunWithPrerequisitesKey,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{dependencyGraphKey},
			Description: "Show dependency graph",
			ShortHelp:   dependencyGraphKey,
			Handler:     handleDependencyGraphKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        dependencyGraphRunKeys,
			Description: "Run selected request after its stale prerequisites",
			ShortHelp:   "enter",
			Handler:     Model.runDependencyGraphRequest,
			AvailableIn: []ViewState{ViewDependencyGraph},
		},
		{
			Keys:        dependencyGraphJumpKeys,
			Description: "Jump to request",
			ShortHelp:   "l",
			Handler:     Model.jumpToDependencyGraphRequest,
			AvailableIn: []ViewState{ViewDependencyGraph},
		},
		{
			Keys:        []string{editDependenciesKey},
			Description: "Edit request dependencies in editor",
			ShortHelp:   editDependenciesKey,
			Handler:     handleEditDependenciesKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{runKey},
			Description: "Resend request (workflows: run)",
			ShortHelp:   runKey,
			Handler:     handleResponseViewKey,
			AvailableIn: []ViewState{ViewResponse, ViewWorkflows, ViewWorkflowRun},
		},
		{
			Keys:        []string{"R"},
			Description: "Run full workflow",
			ShortHelp:   "R",
			Handler:     withSelectedWorkflow(handleRunFullWorkflowKey),
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{"i"},
			Description: "Info",
			ShortHelp:   "i",
			Handler:     handleInfoKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewChanges, ViewWorkflows},
		},
		{
			Keys:        []string{"J"},
			Description: "View JSON",
			ShortHelp:   "J",
			Handler:     handleJSONKey,
			AvailableIn: []ViewState{ViewRequests, ViewEnvironments},
		},
		{
			Keys:        []string{"/"},
			Description: "search",
			ShortHelp:   "/",
			Handler:     handleSearchKey,
			AvailableIn: searchableModes,
			Navigation:  true,
		},
		{
			Keys:        []string{"esc", "left", "backspace", "h"},
			Description: "back",
			ShortHelp:   "esc",
			Handler:     handleBackKey,
			AvailableIn: []ViewState{ViewResponse, ViewInfo, ViewJSON, ViewLog, ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewChanges, ViewWorkflows, ViewWorkflowRun, ViewSavedResponses, ViewHelp, ViewHistory, ViewHistoryDiff, ViewTiming, ViewDependencyGraph, ViewListeners, ViewListenerMessage},
			Navigation:  true,
		},
		{
			Keys:        []string{"q"},
			Description: "close",
			ShortHelp:   "q",
			Handler:     handleBackKey,
			AvailableIn: []ViewState{ViewHelp},
			Navigation:  true,
		},
		{
			Keys:        []string{"up", "k"},
			Description: "navigate",
			ShortHelp:   "j/k",
			Handler:     handleUpKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewInfo, ViewJSON, ViewLog, ViewResponse, ViewEnvironments, ViewVariables, ViewChanges, ViewWorkflows, ViewWorkflowRun, ViewSavedResponses, ViewHistory, ViewDependencyGraph, ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{"down", "j"},
			Description: "navigate",
			ShortHelp:   "j/k",
			Handler:     handleDownKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewInfo, ViewJSON, ViewLog, ViewResponse, ViewEnvironments, ViewVariables, ViewChanges, ViewWorkflows, ViewWorkflowRun, ViewSavedResponses, ViewHistory, ViewDependencyGraph, ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{"a"},
			Description: "Add step",
			ShortHelp:   "a",
			Handler:     withSelectedWorkflow(handleAddWorkflowStepKey),
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{"e"},
			Description: "Edit step request",
			ShortHelp:   "e",
			Handler:     withSelectedWorkflow(Model.editWorkflowStepRequest),
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{"E"},
			Description: "Edit step scripts",
			ShortHelp:   "E",
			Handler:     withSelectedWorkflow(Model.openWorkflowStepScripts),
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{runUpToStepKey},
			Description: "Run workflow up to this step",
			ShortHelp:   runUpToStepKey,
			Handler:     withSelectedWorkflow(handleWorkflowRunUpToKey),
			AvailableIn: []ViewState{ViewWorkflows},
			Repeatable:  true,
		},
		{
			Keys:        []string{runFromStepKey},
			Description: "Run workflow from this step",
			ShortHelp:   runFromStepKey,
			Handler:     withSelectedWorkflow(handleWorkflowRunFromKey),
			AvailableIn: []ViewState{ViewWorkflows},
			Repeatable:  true,
		},
		{
			Keys:        []string{runStepOnlyKey},
			Description: "Run this step only",
			ShortHelp:   runStepOnlyKey,
			Handler:     withSelectedWorkflow(handleWorkflowRunStepKey),
			AvailableIn: []ViewState{ViewWorkflows},
			Repeatable:  true,
		},
		{
			Keys:        []string{refreshWorkflowsKey},
			Description: "Reload workflows from disk",
			ShortHelp:   refreshWorkflowsKey,
			Handler:     handleRefreshWorkflowsKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{"ctrl+d"},
			Description: "Delete step",
			ShortHelp:   "ctrl+d",
			Handler:     withSelectedWorkflow(handleDeleteWorkflowStepKey),
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{"a"},
			Description: "Add new request",
			ShortHelp:   "a",
			Handler:     handleAddNewRequestKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{"e"},
			Description: "Edit request",
			ShortHelp:   "e",
			Handler:     handleEditRequestKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{"d"},
			Description: "Delete request",
			ShortHelp:   "d",
			Handler:     handleDeleteRequestKey,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{"D"},
			Description: "Duplicate request",
			ShortHelp:   "D",
			Handler:     handleDuplicateKey,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{"E"},
			Description: "Edit scripts",
			ShortHelp:   "E",
			Handler:     handleEditScriptKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{"f"},
			Description: "Toggle favorite",
			ShortHelp:   "f",
			Handler:     Model.toggleFavoriteAtCursor,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{"F"},
			Description: "Favorites",
			ShortHelp:   "F",
			Handler:     handleFavoritesKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{toggleSplitViewKey},
			Description: "Toggle split view",
			ShortHelp:   toggleSplitViewKey,
			Handler:     handleToggleSplitViewKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{splitFocusInKey},
			Description: "focus pane (← back)",
			ShortHelp:   "→",
			Handler:     handleSplitFocusInKey,
			AvailableIn: []ViewState{ViewRequests},
			Navigation:  true,
			Available:   Model.isSplitViewActive,
		},
		{
			Keys:        []string{workflowPreviewKey},
			Description: "Toggle side pane (step: logs, request, response; workflow: steps, last run)",
			ShortHelp:   workflowPreviewKey,
			Handler:     handleToggleWorkflowPreviewKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{workflowPreviewDownKey},
			Description: "Scroll side pane down",
			ShortHelp:   workflowPreviewDownKey,
			Handler:     handleWorkflowPreviewScrollDownKey,
			AvailableIn: []ViewState{ViewWorkflows},
			Available:   Model.isWorkflowPreviewOpen,
		},
		{
			Keys:        []string{workflowPreviewUpKey},
			Description: "Scroll side pane up",
			ShortHelp:   workflowPreviewUpKey,
			Handler:     handleWorkflowPreviewScrollUpKey,
			AvailableIn: []ViewState{ViewWorkflows},
			Available:   Model.isWorkflowPreviewOpen,
		},
		{
			Keys:        []string{"d"},
			Description: "Discard selected",
			ShortHelp:   "d",
			Handler:     handleDiscardSelectedKey,
			AvailableIn: []ViewState{ViewChanges},
		},
		{
			Keys:        []string{"ctrl+d"},
			Description: "Discard all",
			ShortHelp:   "ctrl+d",
			Handler:     handleDiscardAllKey,
			AvailableIn: []ViewState{ViewChanges},
		},
		{
			Keys:        []string{"?"},
			Description: "help",
			ShortHelp:   "?",
			Handler:     handleHelpKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewResponse, ViewInfo, ViewChanges, ViewHistory, ViewDependencyGraph, ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{"q"},
			Description: "close",
			ShortHelp:   "q",
			Handler:     handleBackKey,
			AvailableIn: []ViewState{ViewResponse, ViewInfo, ViewJSON, ViewLog, ViewSavedResponses, ViewHistory, ViewHistoryDiff, ViewTiming, ViewDependencyGraph, ViewListeners, ViewListenerMessage},
			Navigation:  true,
		},
		{
			Keys:        []string{goTopKey},
			Description: "top/bottom",
			ShortHelp:   "g/G",
			Handler:     handleGoTopKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{"G"},
			Description: "top/bottom",
			ShortHelp:   "g/G",
			Handler:     handleGoBottomKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewListeners},
			Navigation:  true,
		},
		{
			Keys:        []string{"r"},
			Description: "Refresh",
			ShortHelp:   "r",
			Handler:     handleRefreshKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments},
		},
		{
			Keys:        []string{"H"},
			Description: "Saved response history",
			ShortHelp:   "H",
			Handler:     handleSavedResponsesKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{expandFolderKey},
			Description: "Expand/collapse folder tree",
			ShortHelp:   expandFolderKey,
			Handler:     handleToggleExpandKey,
			AvailableIn: []ViewState{ViewRequests},
			Repeatable:  true,
		},
		{
			Keys:        []string{expandAllFoldersKey},
			Description: "Expand/collapse all folders",
			ShortHelp:   expandAllFoldersKey,
			Handler:     handleToggleExpandAllKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{abortWorkflowStepKey},
			Description: "Abort the running step (selected, else innermost); the run carries on",
			ShortHelp:   abortWorkflowStepKey,
			Handler:     handleAbortWorkflowStepKey,
			AvailableIn: []ViewState{ViewWorkflows, ViewWorkflowRun},
		},
		{
			Keys:        []string{nextFolderKey},
			Description: "next/previous folder",
			ShortHelp:   "shift+↑/↓",
			Handler:     handleNextFolderKey,
			AvailableIn: []ViewState{ViewRequests},
			Navigation:  true,
		},
		{
			Keys:        []string{previousFolderKey},
			Description: "next/previous folder",
			ShortHelp:   "shift+↑/↓",
			Handler:     handlePreviousFolderKey,
			AvailableIn: []ViewState{ViewRequests},
			Navigation:  true,
		},
		{
			Keys:        []string{repeatLastActionKey},
			Description: "Repeat last action",
			ShortHelp:   repeatLastActionKey,
			Handler:     handleRepeatLastActionKey,
			AvailableIn: []ViewState{ViewRequests, ViewWorkflows},
		},
		{
			Keys:        []string{requestVariablesKey},
			Description: "Edit the variables this request uses (on a folder: its own variables)",
			ShortHelp:   requestVariablesKey,
			Handler:     handleRequestVariablesKey,
			AvailableIn: []ViewState{ViewRequests, ViewResponse},
		},
		{
			Keys:        []string{yankPrefixKey},
			Description: "Yank: ya req+resp, yb body, yr curl, yy url",
			ShortHelp:   yankPrefixKey,
			Handler:     handleYankPrefixKey,
			AvailableIn: []ViewState{ViewRequests, ViewResponse, ViewInfo},
		},
		{
			Keys:        []string{keyOpenReadOnly},
			Description: "Open request info, response and logs in editor",
			ShortHelp:   keyOpenReadOnly,
			Handler:     handleOpenRequestReportKey,
			AvailableIn: []ViewState{ViewResponse, ViewInfo},
		},
		{
			Keys:        []string{saveResponseKey},
			Description: "Save response",
			ShortHelp:   saveResponseKey,
			Handler:     handleSaveResponseKey,
			AvailableIn: []ViewState{ViewResponse},
		},
		{
			Keys:        []string{timingKey},
			Description: "Toggle timing breakdown",
			ShortHelp:   timingKey,
			Handler:     handleTimingKey,
			AvailableIn: []ViewState{ViewResponse, ViewTiming},
		},
		{
			Keys:        []string{"d"},
			Description: "Delete saved response",
			ShortHelp:   "d",
			Handler:     handleDeleteSavedResponseKey,
			AvailableIn: []ViewState{ViewSavedResponses},
		},
		{
			Keys:        []string{keyOpenEditor},
			Description: "Open in editor (request) / bulk edit folder (folder)",
			ShortHelp:   keyOpenEditor,
			Handler:     handleVimEditKey,
			AvailableIn: []ViewState{ViewRequests},
		},
		{
			Keys:        []string{keyOpenEditor},
			Description: "Open collection file in editor",
			ShortHelp:   keyOpenEditor,
			Handler:     handleVimEditCollectionKey,
			AvailableIn: []ViewState{ViewCollections},
		},
		{
			Keys:        []string{keyOpenEditor},
			Description: "Open environment file in editor",
			ShortHelp:   keyOpenEditor,
			Handler:     handleVimEditEnvKey,
			AvailableIn: []ViewState{ViewEnvironments},
		},
		{
			Keys:        []string{keyOpenLocation},
			Description: "Open collection file location (Finder/Explorer)",
			ShortHelp:   keyOpenLocation,
			Handler:     handleOpenCollectionLocationKey,
			AvailableIn: []ViewState{ViewCollections},
		},
		{
			Keys:        []string{keyOpenLocation},
			Description: "Open environment file location (Finder/Explorer)",
			ShortHelp:   keyOpenLocation,
			Handler:     handleOpenEnvironmentLocationKey,
			AvailableIn: []ViewState{ViewEnvironments},
		},
		{
			Keys:        []string{keyOpenEditor},
			Description: "Open workflow file in editor",
			ShortHelp:   keyOpenEditor,
			Handler:     handleVimEditWorkflowKey,
			AvailableIn: []ViewState{ViewWorkflows},
		},
		{
			Keys:        []string{keyOpenReadOnly},
			Description: "Open run report (steps + logs) in editor",
			ShortHelp:   keyOpenReadOnly,
			Handler:     withSelectedWorkflow(Model.openRunInEditor),
			AvailableIn: []ViewState{ViewWorkflows, ViewWorkflowRun},
		},
		{
			Keys:        []string{undoKey},
			Description: "Undo last saved change",
			ShortHelp:   undoKey,
			Handler:     handleUndoKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments},
		},
		{
			Keys:        []string{redoKey},
			Description: "Redo",
			ShortHelp:   redoKey,
			Handler:     handleRedoKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewEnvironments},
		},
		{
			Keys:        []string{jumpBackKey},
			Description: "Jump back",
			ShortHelp:   jumpBackKey,
			Handler:     handleJumpBackKey,
			AvailableIn: jumpModes,
		},
		{
			Keys:        []string{jumpForwardKey},
			Description: "Jump forward",
			ShortHelp:   jumpForwardKey,
			Handler:     handleJumpForwardKey,
			AvailableIn: jumpModes,
		},
		{
			Keys:        []string{cancelRequestKey},
			Description: "Cancel sending request / workflow run / listeners",
			ShortHelp:   cancelRequestKey,
			Handler:     handleCancelKey,
			AvailableIn: append([]ViewState{ViewRequests, ViewResponse, ViewListeners}, workflowRunModes...),
		},
		{
			Keys:        []string{nextEnvironmentKey},
			Description: "Next environment",
			ShortHelp:   nextEnvironmentKey,
			Handler:     handleNextEnvironmentKey,
			AvailableIn: []ViewState{ViewCollections, ViewRequests, ViewResponse, ViewVariables, ViewWorkflows, ViewWorkflowRun},
		},
		{
			Keys:        []string{":"},
			Description: "command",
			ShortHelp:   ":",
			Handler:     handleCommandModeKey,
			AvailableIn: commandModeStates,
			Navigation:  true,
		},
		{
			Keys:        []string{toggleTopBarKey},
			Description: "Toggle top bar",
			ShortHelp:   toggleTopBarKey,
			Handler:     handleToggleTopBarKey,
			AvailableIn: viewSwitchModes,
		},
	}
	// The tree's h/left must win over the back binding they also have.
	cr.keyBindings = append(workflowTreeBindings(), cr.keyBindings...)
	cr.keyBindings = append(cr.keyBindings, viewSwitchBindings()...)
}

func handleToggleActiveCollectionKey(m Model) (Model, tea.Cmd) {
	if m.cursor >= len(m.items) {
		return m, nil
	}
	name := m.items[m.cursor]
	m.parser.ToggleActiveCollection(name)

	if err := m.parser.SaveState(); err != nil {
		m.statusMessage = fmt.Sprintf("Toggled active: %s (warning: failed to save state)", name)
		return m, nil
	}

	if m.parser.IsCollectionActive(name) {
		m.statusMessage = fmt.Sprintf("Activated: %s (%d active — Enter for combined view)", name, m.parser.ActiveCollectionCount())
	} else {
		m.statusMessage = fmt.Sprintf("Deactivated: %s", name)
	}
	return m, nil
}

func handleToggleActiveEnvironmentKey(m Model) (Model, tea.Cmd) {
	if m.cursor >= len(m.items) {
		return m, nil
	}
	name := m.items[m.cursor]
	m.parser.ToggleActiveEnvironment(name)

	if err := m.parser.SaveState(); err != nil {
		m.statusMessage = fmt.Sprintf("Toggled active: %s (warning: failed to save state)", name)
		return m, nil
	}

	m.environment = m.parser.MergedEnvironment()
	m.mergedEnvironmentActive = m.environment != nil
	if m.parser.IsEnvironmentActive(name) {
		m.statusMessage = fmt.Sprintf("Activated: %s (%d active, merged)", name, m.parser.ActiveEnvironmentCount())
	} else {
		m.statusMessage = fmt.Sprintf("Deactivated: %s", name)
	}
	return m, nil
}

func (cr *CommandRegistry) ExecuteCommand(m Model, cmdName string, args []string) (Model, tea.Cmd) {
	cmdName = strings.TrimSpace(cmdName)
	if cmdName == "" {
		return m, nil
	}

	cmd, exists := cr.Resolve(cmdName)
	if !exists {
		m.statusMessage = fmt.Sprintf("Unknown command: %s (try :help)", cmdName)
		return m, nil
	}

	return cmd.Handler(m, args)
}

func (cr *CommandRegistry) Resolve(name string) (*Command, bool) {
	command, ok := cr.commands[name]
	return command, ok
}

func (cr *CommandRegistry) HandleKey(m Model, key string) (Model, tea.Cmd, bool) {
	for _, kb := range cr.keyBindings {
		if !isInModes(m.mode, kb.AvailableIn) || !slices.Contains(kb.Keys, key) {
			continue
		}
		if kb.Available != nil && !kb.Available(m) {
			continue
		}
		newModel, cmd := kb.Handler(m)
		if kb.Repeatable {
			newModel.lastRepeatableKey = key
		}
		return newModel, cmd, true
	}
	return m, nil, false
}

func (cr *CommandRegistry) GenerateHelpText() string {
	var parts []string
	seen := make(map[string]bool)

	for name, cmd := range cr.commands {
		if name != cmd.Name || seen[cmd.Name] {
			continue
		}
		seen[cmd.Name] = true

		nameWithAliases := ":" + cmd.Name
		if len(cmd.Aliases) > 0 {
			nameWithAliases += "/:" + strings.Join(cmd.Aliases, "/:")
		}
		if cmd.Description != "" {
			parts = append(parts, nameWithAliases+" ("+cmd.Description+")")
		} else {
			parts = append(parts, nameWithAliases)
		}
	}

	return "Commands: " + strings.Join(parts, " | ") + " | /search"
}

// GetContextualShortcuts lists the state's action bindings for the top bar.
func (cr *CommandRegistry) GetContextualShortcuts(state ViewState) []string {
	var shortcuts []string
	for _, kb := range cr.visibleBindings(state, false) {
		shortcuts = append(shortcuts, fmt.Sprintf("<%s> %s", kb.ShortHelp, kb.Description))
	}
	return shortcuts
}

// NavigationHelp is the state's status bar help line: its navigation bindings.
func (cr *CommandRegistry) NavigationHelp(state ViewState) string {
	var hints []string
	for _, kb := range cr.visibleBindings(state, true) {
		hints = append(hints, kb.ShortHelp+": "+kb.Description)
	}
	return strings.Join(hints, helpSeparator)
}

// visibleBindings are the described navigation (or action) bindings of state, one per short help.
func (cr *CommandRegistry) visibleBindings(state ViewState, navigation bool) []*KeyBinding {
	var bindings []*KeyBinding
	seen := make(map[string]bool)
	for _, kb := range cr.keyBindings {
		if kb.Navigation != navigation || kb.Description == "" || !isInModes(state, kb.AvailableIn) || seen[kb.ShortHelp] {
			continue
		}
		seen[kb.ShortHelp] = true
		bindings = append(bindings, kb)
	}
	return bindings
}

func (cr *CommandRegistry) GetAutocompleteSuggestion(input string, mode ViewState) string {
	input = strings.ToLower(input)
	var matches []string
	seen := make(map[string]bool)

	for _, cmd := range cr.commands {
		if seen[cmd.Name] {
			continue
		}
		if !isInModes(mode, cmd.AvailableIn) {
			continue
		}
		for _, name := range append([]string{cmd.Name}, cmd.Aliases...) {
			if strings.HasPrefix(strings.ToLower(name), input) {
				seen[cmd.Name] = true
				matches = append(matches, name)
				break
			}
		}
	}

	if len(matches) == 1 {
		return matches[0]
	}

	return ""
}

func isInModes(mode ViewState, modes []ViewState) bool {
	for _, m := range modes {
		if m == mode {
			return true
		}
	}
	return false
}

func handleCollectionsCommand(m Model, args []string) (Model, tea.Cmd) {
	m.mode = ViewCollections
	m = m.loadCollectionsList()
	m.statusMessage = "Showing collections"
	return m, nil
}

func handleRequestsCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.collection != nil {
		m.mode = ViewRequests
		m = m.loadRequestsList()
		m.statusMessage = "Showing requests"
	} else {
		m.statusMessage = "No collection loaded. Load a collection first."
	}
	return m, nil
}

func handleLoadCommand(m Model, args []string) (Model, tea.Cmd) {
	if len(args) > 0 {
		path := strings.Join(args, " ")
		m = m.loadCollection(path)
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			m.statusMessage = fmt.Sprintf("Failed to get working directory: %v", err)
			return m, nil
		}
		m.fileBrowserCwd = cwd
		m = m.enterFileBrowser("load")
	}
	return m, nil
}

func handleLoadEnvCommand(m Model, args []string) (Model, tea.Cmd) {
	if len(args) > 0 {
		path := strings.Join(args, " ")
		m = m.loadEnvironment(path)
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			m.statusMessage = fmt.Sprintf("Failed to get working directory: %v", err)
			return m, nil
		}
		m.fileBrowserCwd = cwd
		m = m.enterFileBrowser("loadenv")
	}
	return m, nil
}

func handleEnvironmentsCommand(m Model, args []string) (Model, tea.Cmd) {
	m.mode = ViewEnvironments
	m = m.loadEnvironmentsList()
	m.statusMessage = "Showing environments"
	return m, nil
}

func handleVariablesCommand(m Model, args []string) (Model, tea.Cmd) {
	m.mode = ViewVariables
	m = m.loadVariablesList()
	m.statusMessage = "Showing all variables"
	return m, nil
}

func handleInfoCommand(m Model, args []string) (Model, tea.Cmd) {
	return handleInfoKey(m)
}

func handleEditCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.mode == ViewRequests && m.cursor < len(m.currentItems) {
		item := m.currentItems[m.cursor]
		if item.IsRequest() {
			m = m.enterEditMode(item, m.folderPathForCursor())
		} else {
			m.statusMessage = "Can only edit requests, not folders"
		}
	} else {
		m.statusMessage = "No editable item selected"
	}
	return m, nil
}

func handleWriteCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.mode == ViewEdit {
		m, _ = m.saveEdit()
	} else {
		m, _ = m.saveAllModifiedRequests()
	}
	return m, nil
}

func handleWriteQuitCommand(m Model, args []string) (Model, tea.Cmd) {
	var err error
	if m.mode == ViewEdit {
		m, err = m.saveEdit()
	} else {
		m, err = m.saveAllModifiedRequests()
	}
	if err == nil {
		_ = m.parser.SaveState()
		m.saveSession()
		return m, tea.Quit
	}
	return m, nil
}

func handleChangesCommand(m Model, args []string) (Model, tea.Cmd) {
	m.previousMode = m.mode
	m.mode = ViewChanges
	m.cursor = 0
	m.items = []string{}

	for itemID := range m.modifiedRequests {
		m.items = append(m.items, itemID)
	}

	if len(m.items) == 0 {
		m.statusMessage = "No unsaved changes"
		m.mode = m.previousMode
	} else {
		m.statusMessage = fmt.Sprintf("%d unsaved change(s) - <d> discard selected, <ctrl+d> discard all, <esc> close", len(m.items))
	}

	return m, nil
}

func handleDuplicateCommand(m Model, args []string) (Model, tea.Cmd) {
	return handleDuplicateKey(m)
}

func handleDeleteCommand(m Model, args []string) (Model, tea.Cmd) {
	return handleDeleteRequestKey(m)
}

func handleHistoryCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openRequestHistory()
}

func handleQuitCommand(m Model, args []string) (Model, tea.Cmd) {
	return handleQuitKey(m)
}

func handleDebugCommand(m Model, args []string) (Model, tea.Cmd) {
	if m.collection != nil {
		itemInfo := fmt.Sprintf("Collection: %s, Items count: %d", m.collection.Info.Name, len(m.collection.Items))
		if len(m.collection.Items) > 0 {
			first := m.collection.Items[0]
			itemInfo += fmt.Sprintf(" | First item: name='%s', hasRequest=%v, hasItems=%v, itemsLen=%d",
				first.Name, first.Request != nil, first.Items != nil, len(first.Items))
		}
		m.statusMessage = itemInfo
	} else {
		m.statusMessage = "No collection loaded"
	}
	return m, nil
}

func handleLogsCommand(m Model, args []string) (Model, tea.Cmd) {
	m.previousMode = m.mode
	m.mode = ViewLog
	m.scrollOffset = 0
	m.logsViewport.Width = m.width - viewportPadding
	m.logsViewport.Height = m.mainWindowRows() - logsHeaderLines
	m.statusMessage = "Showing session logs (j/k to scroll, esc to close)"
	return m, nil
}

func handleQuitKey(m Model) (Model, tea.Cmd) {
	// Final flush on exit: SaveState is already called on every load/toggle,
	// but this guarantees this session's view of loaded collections/
	// environments is merged onto disk one last time before it closes.
	_ = m.parser.SaveState()
	m.saveSession()
	return m, tea.Quit
}

// handleBackOutKey goes back like esc, and from a list's top level to the
// collections list, so q only quits from there and can't exit by accident.
func handleBackOutKey(m Model) (Model, tea.Cmd) {
	if m.viewingFavorites || m.searchActive || len(m.breadcrumb) > 0 {
		return handleBackKey(m)
	}
	return handleCollectionsCommand(m, nil)
}

func handleEnterKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewSavedResponses {
		if m.savedResponseCursor < len(m.savedResponses) {
			sr := m.savedResponses[m.savedResponseCursor]
			m.lastResponse = savedResponseToHTTPResponse(sr)
			m.lastTestResult = nil
			m.viewingSavedResponse = true
			m.responsePanelItem = nil
			m.scrollOffset = 0
			m.configureViewport(&m.responseViewport, strings.Join(m.responseViewLines(), "\n"))
			m.mode = ViewResponse
			m.statusMessage = fmt.Sprintf("Viewing saved: %s  %s", sr.SavedAt.Format(timestampLayout), sr.Status)
		}
		return m, nil
	}
	if m.mode == ViewWorkflows {
		return handleWorkflowTreeEnterKey(m)
	}
	if m.mode == ViewRequests {
		if len(m.currentItems) > 0 && m.cursor < len(m.currentItems) {
			item := m.currentItems[m.cursor]
			if item.IsFolder() {
				m = m.navigateIntoAt(item, m.folderPathForCursor())
			} else if item.IsRequest() {
				if m.addingWorkflowStep {
					return m.confirmAddWorkflowStep(item)
				}
				return m.executeRequest(item, m.folderPathForCursor())
			}
		}
		return m, nil
	}
	if m.mode == ViewChanges {
		if m.cursor < len(m.items) {
			itemID := m.items[m.cursor]
			m = m.navigateToChangedRequest(itemID)
		}
		return m, nil
	}
	return m.handleSelection(), nil
}

func handleExecuteKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && len(m.currentItems) > 0 && m.cursor < len(m.currentItems) {
		item := m.currentItems[m.cursor]
		if item.IsRequest() {
			return m.executeRequest(item, m.folderPathForCursor())
		}
		if item.IsFolder() {
			return m.requestFolderRun(item, m.folderPathForCursor()), nil
		}
	}
	return m, nil
}

func handleResponseViewKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewWorkflows {
		if wf, ok := m.selectedListWorkflow(); ok {
			return m.startWorkflow(wf)
		}
		return m, nil
	}
	if m.mode == ViewResponse && m.previousMode == ViewWorkflows {
		// Resend the step whose response is shown, not the requests list's
		// selection, which this response has nothing to do with.
		m.mode = ViewWorkflows
		return withSelectedWorkflow(handleWorkflowRunStepKey)(m)
	}
	if m.mode == ViewWorkflowRun {
		if m.workflowChan != nil {
			return m, nil
		}
		if m.activeWorkflow != nil {
			return m.startWorkflow(m.activeWorkflow)
		}
		return m, nil
	}
	if m.mode == ViewResponse && m.responsePanelItem != nil {
		return m.executeRequest(*m.responsePanelItem, m.requestsViewFolderPath())
	}
	return m, nil
}

func handleInfoKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewWorkflows {
		return handleWorkflowTreeInfoKey(m)
	}
	if item, ok := m.selectedItem(); ok && m.mode == ViewRequests && item.IsRequest() {
		return m.openRequestPanel(item), nil
	}
	if m.mode == ViewRequests && len(m.currentItems) > 0 && m.cursor < len(m.currentItems) {
		m.currentInfoItem = &m.currentItems[m.cursor]
		m.scrollOffset = 0
		m.previousMode = m.mode
		m.mode = ViewInfo

		m.configureViewport(&m.infoViewport, strings.Join(m.buildItemInfoLines(), "\n"))

		m.statusMessage = "Showing item info (q to close)"
	} else if m.mode == ViewCollections && m.cursor < len(m.items) {
		collection, exists := m.parser.GetCollection(m.items[m.cursor])
		if !exists {
			return m, nil
		}
		m.currentInfoItem = &postman.Item{Name: collection.Info.Name, Description: collection.Info.Description, Items: collection.Items}
		m.scrollOffset = 0
		m.previousMode = m.mode
		m.mode = ViewInfo
		m.configureViewport(&m.infoViewport, strings.Join(m.buildItemInfoLines(), "\n"))
		m.statusMessage = "Showing collection info (q to close)"
	} else if m.mode == ViewEnvironments && m.environment != nil {
		m.scrollOffset = 0
		m.envVarCursor = 0
		m.previousMode = m.mode
		m.mode = ViewInfo

		m.configureViewport(&m.infoViewport, strings.Join(m.buildEnvironmentInfoLines(), "\n"))

		m.statusMessage = "Showing environment info (q to close)"
	} else if m.mode == ViewChanges && m.cursor < len(m.items) {
		itemID := m.items[m.cursor]
		m = m.showChangeDiff(itemID)
	}
	return m, nil
}

func handleJSONKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && len(m.currentItems) > 0 && m.cursor < len(m.currentItems) {
		item := m.currentItems[m.cursor]
		jsonData, err := json.MarshalIndent(item, "", "  ")
		if err != nil {
			m.statusMessage = fmt.Sprintf("Failed to generate JSON: %v", err)
			return m, nil
		}
		m.jsonContent = string(jsonData)
		m.scrollOffset = 0
		m.previousMode = m.mode
		m.mode = ViewJSON

		m.configureViewport(&m.jsonViewport, lipgloss.NewStyle().Bold(true).Render("JSON View (q: close)")+"\n\n"+m.jsonContent)

		m.statusMessage = "Showing JSON view (q to close)"
	} else if m.mode == ViewEnvironments && m.cursor < len(m.items) {
		envName := m.items[m.cursor]
		if env, exists := m.parser.GetEnvironment(envName); exists {
			jsonData, err := json.MarshalIndent(env, "", "  ")
			if err != nil {
				m.statusMessage = fmt.Sprintf("Failed to generate JSON: %v", err)
				return m, nil
			}
			m.jsonContent = string(jsonData)
			m.scrollOffset = 0
			m.previousMode = m.mode
			m.mode = ViewJSON

			m.configureViewport(&m.jsonViewport, lipgloss.NewStyle().Bold(true).Render("JSON View (q: close)")+"\n\n"+m.jsonContent)

			m.statusMessage = "Showing JSON view (q to close)"
		}
	}
	return m, nil
}

func handleSearchKey(m Model) (Model, tea.Cmd) {
	if slices.Contains(searchableModes, m.mode) {
		m.searchMode = true
		m.searchInput.SetValue("")
		m.searchInput.Focus()
		m.allItems = m.items
		m.allCurrentItems = m.currentItems
		m.allVariables = m.variables
		m.statusMessage = "Enter search query (Esc to cancel, Enter to confirm)"
		return m, m.searchInput.Focus()
	}
	return m, nil
}

func handleSessionCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.restoreSession()
}

func handleBackKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && m.viewingFavorites {
		return m.exitFavoritesView(), nil
	}
	if m.mode == ViewResponse && m.viewingSavedResponse {
		m.viewingSavedResponse = false
		m.mode = ViewSavedResponses
		m.statusMessage = ""
		return m, nil
	}

	switch m.mode {
	case ViewResponse:
		if m.previousMode != viewUnset {
			m.mode = m.previousMode
		} else {
			m.mode = ViewRequests
		}
		m.scrollOffset = 0
		m.statusMessage = "Closed response view"
		return m, nil
	case ViewHistory:
		return m.closeRequestHistory()
	case ViewHistoryDiff:
		m.mode = ViewHistory
		m.statusMessage = "Closed history diff"
		return m, nil
	case ViewListeners:
		return m.closeListeners()
	case ViewListenerMessage:
		m.mode = ViewListeners
		m.statusMessage = "Closed message"
		return m, nil
	case ViewSavedResponses:
		m.mode = ViewRequests
		m.savedResponseCursor = 0
		m.statusMessage = "Closed saved responses"
		return m, nil
	case ViewInfo:
		if m.previousMode != viewUnset {
			m.mode = m.previousMode
		} else {
			m.mode = ViewRequests
		}
		m.currentInfoItem = nil
		m.scrollOffset = 0
		m.statusMessage = "Closed info view"
		return m, nil
	case ViewJSON:
		if m.previousMode != viewUnset {
			m.mode = m.previousMode
		} else {
			m.mode = ViewRequests
		}
		m.jsonContent = ""
		m.scrollOffset = 0
		m.statusMessage = "Closed JSON view"
		return m, nil
	case ViewLog:
		if m.previousMode != viewUnset {
			m.mode = m.previousMode
		} else {
			m.mode = ViewRequests
		}
		m.scrollOffset = 0
		m.statusMessage = "Closed logs view"
		return m, nil
	case ViewChanges:
		m.mode = m.previousMode
		m.statusMessage = "Closed changes view"
		return m, nil
	case ViewWorkflows:
		if m.workflowPreviewOpen {
			m.workflowPreviewOpen = false
			m.statusMessage = "Closed side pane"
			return m, nil
		}
		if m.workflowTreeQuery != "" {
			m = m.clearSearch()
			m.statusMessage = "Search cleared"
			return m, nil
		}
		m.mode = m.previousMode
		m.statusMessage = "Closed workflows view"
		return m, nil
	case ViewWorkflowRun:
		m.mode = ViewWorkflows
		m.statusMessage = "Returned to workflows"
		return m, nil
	case ViewHelp:
		m.mode = m.helpReturnMode
		m.statusMessage = ""
		return m, nil
	case ViewTiming:
		m.mode = ViewResponse
		m.statusMessage = ""
		return m, nil
	case ViewDependencyGraph:
		return m.closeDependencyGraph()
	}

	if m.addingWorkflowStep {
		m.addingWorkflowStep = false
		m.breadcrumb = []string{}
		m.mode = ViewWorkflows
		m.statusMessage = "Add step cancelled"
		return m, nil
	}
	if m.searchActive {
		m = m.clearSearch()
		m.statusMessage = "Search cleared"
		return m, nil
	}
	if len(m.breadcrumb) > 0 {
		m = m.navigateUp()
	}
	return m, nil
}

func handleUpKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewWorkflows {
		return m.moveWorkflowCursor(-1), nil
	}
	if m.mode == ViewWorkflowRun {
		m.workflowViewport.ScrollUp(1)
		return m, nil
	}
	if m.mode == ViewSavedResponses {
		if m.savedResponseCursor > 0 {
			m.savedResponseCursor--
		}
		return m, nil
	}
	if m.mode == ViewHistory {
		if m.requestHistoryCursor > 0 {
			m.requestHistoryCursor--
		}
		return m, nil
	}
	if m.mode == ViewListeners {
		return m.moveListenerCursor(-1), nil
	}
	if m.mode == ViewDependencyGraph {
		return m.moveDependencyGraphCursor(-1), nil
	}
	if m.mode == ViewInfo && m.previousMode == ViewEnvironments && m.environment != nil {
		if m.envVarCursor > 0 {
			m.envVarCursor--
		}
	} else if m.mode == ViewInfo || m.mode == ViewResponse || m.mode == ViewJSON {
		if m.scrollOffset > 0 {
			m.scrollOffset--
		}
	} else {
		if m.cursor > 0 {
			m.cursor--
		}
	}
	return m, nil
}

func handleDownKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewWorkflows {
		return m.moveWorkflowCursor(1), nil
	}
	if m.mode == ViewWorkflowRun {
		m.workflowViewport.ScrollDown(1)
		return m, nil
	}
	if m.mode == ViewSavedResponses {
		if m.savedResponseCursor < len(m.savedResponses)-1 {
			m.savedResponseCursor++
		}
		return m, nil
	}
	if m.mode == ViewHistory {
		if m.requestHistoryCursor < len(m.visibleHistoryEntries())-1 {
			m.requestHistoryCursor++
		}
		return m, nil
	}
	if m.mode == ViewListeners {
		return m.moveListenerCursor(1), nil
	}
	if m.mode == ViewDependencyGraph {
		return m.moveDependencyGraphCursor(1), nil
	}
	if m.mode == ViewInfo && m.previousMode == ViewEnvironments && m.environment != nil {
		if m.envVarCursor < len(m.environment.Values)-1 {
			m.envVarCursor++
		}
	} else if m.mode == ViewInfo || m.mode == ViewResponse || m.mode == ViewJSON {
		m.scrollOffset++
	} else {
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	}
	return m, nil
}

func handleDuplicateKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && m.cursor < len(m.currentItems) {
		item := m.currentItems[m.cursor]
		if item.IsRequest() {
			m = m.duplicateRequest(item, m.folderPathForCursor())
		} else {
			m.statusMessage = "Can only duplicate requests, not folders"
		}
	} else {
		m.statusMessage = "No request selected to duplicate"
	}
	return m, nil
}

func handleFavoritesKey(m Model) (Model, tea.Cmd) {
	if m.mode != ViewRequests {
		return m, nil
	}
	if m.viewingFavorites {
		return m.exitFavoritesView(), nil
	}
	return m.enterFavoritesView()
}

func handleToggleWorkflowPreviewKey(m Model) (Model, tea.Cmd) {
	m.workflowPreviewOpen = !m.workflowPreviewOpen
	m.workflowPreviewScroll = 0
	return m, nil
}

func (m Model) isWorkflowPreviewOpen() bool { return m.workflowPreviewOpen }

func handleWorkflowPreviewScrollDownKey(m Model) (Model, tea.Cmd) {
	m.workflowPreviewScroll = min(m.workflowPreviewScroll+1, m.maxSidePanelScroll(m.buildWorkflowSidePaneLines))
	return m, nil
}

func handleWorkflowPreviewScrollUpKey(m Model) (Model, tea.Cmd) {
	m.workflowPreviewScroll = max(m.workflowPreviewScroll-1, 0)
	return m, nil
}

func handleToggleSplitViewKey(m Model) (Model, tea.Cmd) {
	m.splitViewActive = !m.splitViewActive
	return m.focusSplitPane(splitPaneNone), nil
}

func handleDiscardSelectedKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewChanges && m.cursor < len(m.items) {
		itemID := m.items[m.cursor]
		parts := strings.Split(itemID, "/")
		if len(parts) > 0 {
			collectionName := parts[0]

			delete(m.modifiedRequests, itemID)
			delete(m.modifiedItems, itemID)

			if path, exists := m.parser.GetCollectionPath(collectionName); exists {
				m.parser.LoadCollection(path)
				if m.collection != nil && m.collection.Info.Name == collectionName {
					if newCollection, exists := m.parser.GetCollection(collectionName); exists {
						m.collection = newCollection
					}
				}
			}

			m = m.reloadMergedCollection()
			m.items = append(m.items[:m.cursor], m.items[m.cursor+1:]...)

			if len(m.items) == 0 {
				m.mode = m.previousMode
				m.modifiedCollections = make(map[string]bool)
				m = m.refreshCurrentView()
				m.statusMessage = "All changes discarded and reloaded from file"
			} else {
				if m.cursor >= len(m.items) {
					m.cursor = len(m.items) - 1
				}
				m.statusMessage = fmt.Sprintf("Discarded changes to %s and reloaded from file", itemID)
			}
		}
	}
	return m, nil
}

func handleDiscardAllKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewChanges {
		collectionsToReload := make(map[string]bool)
		for collectionName := range m.modifiedCollections {
			collectionsToReload[collectionName] = true
		}

		m.modifiedRequests = make(map[string]*postman.Request)
		m.modifiedItems = make(map[string]bool)
		m.modifiedCollections = make(map[string]bool)

		for collectionName := range collectionsToReload {
			if path, exists := m.parser.GetCollectionPath(collectionName); exists {
				m.parser.LoadCollection(path)
			}
		}

		if m.collection != nil {
			if newCollection, exists := m.parser.GetCollection(m.collection.Info.Name); exists {
				m.collection = newCollection
			}
		}
		m = m.reloadMergedCollection()

		m.mode = m.previousMode
		m = m.refreshCurrentView()
		m.statusMessage = "Discarded all changes and reloaded from file"
	}
	return m, nil
}

func handleWorkflowCommand(m Model, args []string) (Model, tea.Cmd) {
	if len(args) == 0 {
		return m.loadWorkflows()
	}

	parts := strings.Fields(args[0])
	if len(parts) == 0 {
		return m.loadWorkflows()
	}
	subCmd := parts[0]
	subArgs := parts[1:]

	switch subCmd {
	case "run", "r":
		if len(subArgs) == 0 {
			m.statusMessage = "Usage: :wf run <workflow-id>"
			return m, nil
		}
		return m.runWorkflowByID(strings.Join(subArgs, " "))

	case "new", "n":
		if len(subArgs) == 0 {
			m.statusMessage = "Usage: :wf new <workflow-id>"
			return m, nil
		}
		return m.newWorkflow(strings.Join(subArgs, " "))

	default:
		// Treat as a workflow ID to run directly.
		return m.runWorkflowByID(args[0])
	}
}

func (m Model) loadWorkflows() (Model, tea.Cmd) {
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}

	m, err := m.listWorkflows()
	if errors.Is(err, errCollectionPathNotFound) {
		m.statusMessage = "Collection path not found"
		return m, nil
	}
	if err != nil {
		m.statusMessage = fmt.Sprintf("Failed to discover workflows: %v", err)
		return m, nil
	}

	m.workflowCursor = 0
	m.previousMode = m.mode
	m.mode = ViewWorkflows

	if len(m.workflows) == 0 {
		m.statusMessage = "No workflows found. Create one with :wf new <id>"
	} else {
		m.statusMessage = fmt.Sprintf("%d workflow(s) — enter or %s to run", len(m.workflows), runKey)
	}
	return m, nil
}

func (m Model) runWorkflowByID(id string) (Model, tea.Cmd) {
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}

	m, err := m.listWorkflows()
	if err != nil && !errors.Is(err, errCollectionPathNotFound) {
		m.statusMessage = fmt.Sprintf("Failed to discover workflows: %v", err)
		return m, nil
	}
	for _, wf := range m.workflows {
		if wf.ID == id || wf.Name == id {
			m.workflowCursor = m.workflowTreeRowIndex(wf)
			if m, err = m.scopeWorkflowsTo(m.workflowOwners[wf]); err != nil {
				m.statusMessage = err.Error()
				return m, nil
			}
			return m.startWorkflow(wf)
		}
	}

	if m, err = m.scopeWorkflowsToCursor(); err != nil {
		m.statusMessage = err.Error()
		return m, nil
	}

	// Try loading from file.
	collectionPath, exists := m.parser.GetCollectionPath(m.workflowCollectionName())
	if !exists {
		m.statusMessage = fmt.Sprintf("Workflow %q not found", id)
		return m, nil
	}
	wfPath := workflow.WorkflowPath(collectionPath, id)
	wf, err := workflow.LoadWorkflow(wfPath)
	if err != nil {
		m.statusMessage = fmt.Sprintf("Workflow %q not found: %v", id, err)
		return m, nil
	}
	return m.startWorkflow(wf)
}

func (m Model) newWorkflow(id string) (Model, tea.Cmd) {
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}

	m, err := m.scopeWorkflowsToCursor()
	if err != nil {
		m.statusMessage = err.Error()
		return m, nil
	}

	collectionPath, exists := m.parser.GetCollectionPath(m.workflowCollectionName())
	if !exists {
		m.statusMessage = "Collection path not found"
		return m, nil
	}

	wf := workflow.NewWorkflow(id)
	wfPath := workflow.WorkflowPath(collectionPath, id)

	if err := workflow.SaveWorkflow(wf, wfPath); err != nil {
		m.statusMessage = fmt.Sprintf("Failed to create workflow: %v", err)
		return m, nil
	}

	m, cmd := m.loadWorkflows()
	m.statusMessage = fmt.Sprintf("Created workflow: %s", id)
	return m, cmd
}

func handleRunFullWorkflowKey(m Model) (Model, tea.Cmd) {
	if m.activeWorkflow != nil {
		return m.startWorkflow(m.activeWorkflow)
	}
	return m, nil
}

func handleWorkflowRunUpToKey(m Model) (Model, tea.Cmd) {
	return m.runSelectedStepRange(func(selected, last int) (int, int) { return 0, selected })
}

func handleWorkflowRunFromKey(m Model) (Model, tea.Cmd) {
	return m.runSelectedStepRange(func(selected, last int) (int, int) { return selected, last })
}

func handleWorkflowRunStepKey(m Model) (Model, tea.Cmd) {
	if row, ok := m.selectedWorkflowRow(); ok && row.depth() > 1 {
		return m.runWorkflowPart(m.activeWorkflow, workflow.PartialScript([]workflow.Step{{ID: row.runID}}, 0, 0), "step: "+row.runID)
	}
	return m.runSelectedStepRange(func(selected, last int) (int, int) { return selected, selected })
}

// runSelectedStepRange runs the steps span picks from the selected step and the last one.
func (m Model) runSelectedStepRange(span func(selected, last int) (from, to int)) (Model, tea.Cmd) {
	if m.activeWorkflow == nil || len(m.activeWorkflow.Steps) == 0 {
		m.statusMessage = "No steps to run"
		return m, nil
	}
	selected, err := m.selectedTopLevelStepIndex()
	if err != nil {
		m.statusMessage = fmt.Sprintf("Cannot run part of the workflow: %v", err)
		return m, nil
	}
	from, to := span(selected, len(m.activeWorkflow.Steps)-1)
	return m.startWorkflowPartial(m.activeWorkflow, from, to)
}

func handleToggleExpandKey(m Model) (Model, tea.Cmd) {
	m = m.toggleExpandAtCursor()
	return m, nil
}

func handleToggleExpandAllKey(m Model) (Model, tea.Cmd) {
	m = m.toggleExpandAllAtCurrentLevel()
	return m, nil
}

func handleDeleteRequestKey(m Model) (Model, tea.Cmd) {
	if m.mode != ViewRequests || m.cursor >= len(m.currentItems) {
		return m, nil
	}
	item := m.currentItems[m.cursor]
	if !item.IsRequest() {
		m.statusMessage = "Can only delete requests, not folders"
		return m, nil
	}
	folderPath := m.folderPathForCursor()
	return m.confirmDeletion(fmt.Sprintf("request '%s'", item.Name), func(m Model) (Model, tea.Cmd) {
		return m.deleteRequest(item, folderPath), nil
	}), nil
}

func handleSavedResponsesKey(m Model) (Model, tea.Cmd) {
	if m.mode != ViewRequests || m.cursor >= len(m.currentItems) {
		return m, nil
	}
	item := m.currentItems[m.cursor]
	if !item.IsRequest() {
		m.statusMessage = "Select a request to view saved responses"
		return m, nil
	}
	itemID := m.requestItemID(m.folderPathForCursor(), item.Name)
	responses, err := m.parser.GetSavedResponses(itemID)
	if err != nil {
		m.statusMessage = fmt.Sprintf("Failed to load saved responses: %v", err)
		return m, nil
	}
	m.savedResponses = responses
	m.savedResponseItemID = itemID
	m.savedResponseCursor = 0
	m.savedResponseViewport.Width = m.width - viewportPadding
	m.savedResponseViewport.Height = m.mainWindowRows()
	m.previousMode = m.mode
	m.mode = ViewSavedResponses
	m.statusMessage = fmt.Sprintf("%d saved response(s)", len(responses))
	return m, nil
}

func handleSaveResponseKey(m Model) (Model, tea.Cmd) {
	if m.lastResponse == nil || m.lastExecutedItemID == "" {
		m.statusMessage = "No response to save"
		return m, nil
	}
	saved := newSavedResponse(m.lastResponse, time.Now())
	if err := m.parser.SaveResponse(m.lastExecutedItemID, saved); err != nil {
		m.statusMessage = fmt.Sprintf("Failed to save response: %v", err)
		return m, nil
	}
	m.statusMessage = fmt.Sprintf("Response saved (%s)", saved.Status)
	return m, nil
}

func handleVimEditEnvKey(m Model) (Model, tea.Cmd) {
	return m.openVimForEnvironment()
}

func handleVimEditWorkflowKey(m Model) (Model, tea.Cmd) {
	return m.openVimForWorkflow()
}

func handleVimEditKey(m Model) (Model, tea.Cmd) {
	if m.mode != ViewRequests {
		return m, nil
	}
	if m.cursor < len(m.currentItems) && m.currentItems[m.cursor].IsRequest() {
		return m.openVimForItem(m.currentItems[m.cursor], m.folderPathForCursor())
	}
	return m.openVimForCurrentLevel()
}

func handleVimEditCollectionKey(m Model) (Model, tea.Cmd) {
	return m.openVimForCollection()
}

func handleDeleteSavedResponseKey(m Model) (Model, tea.Cmd) {
	if m.mode != ViewSavedResponses || m.savedResponseCursor >= len(m.savedResponses) {
		return m, nil
	}
	saved := m.savedResponses[m.savedResponseCursor]
	return m.confirmDeletion(fmt.Sprintf("saved response from %s (%s)", saved.SavedAt.Format(timestampLayout), saved.Status), Model.deleteSavedResponse), nil
}

// deleteSavedResponse removes the saved response under the cursor.
func (m Model) deleteSavedResponse() (Model, tea.Cmd) {
	if err := m.parser.DeleteSavedResponse(m.savedResponseItemID, m.savedResponseCursor); err != nil {
		m.statusMessage = fmt.Sprintf("Delete failed: %v", err)
		return m, nil
	}
	m.savedResponses = append(m.savedResponses[:m.savedResponseCursor], m.savedResponses[m.savedResponseCursor+1:]...)
	if m.savedResponseCursor >= len(m.savedResponses) && m.savedResponseCursor > 0 {
		m.savedResponseCursor--
	}
	m.statusMessage = fmt.Sprintf("%d saved response(s) remaining", len(m.savedResponses))
	return m, nil
}

func handleEditRequestKey(m Model) (Model, tea.Cmd) {
	if m.mode == ViewRequests && m.cursor < len(m.currentItems) {
		item := m.currentItems[m.cursor]
		if item.IsRequest() {
			m = m.enterEditMode(item, m.folderPathForCursor())
		} else {
			m.statusMessage = "Can only edit requests, not folders"
		}
	} else {
		m.statusMessage = "No editable item selected"
	}
	return m, nil
}

func handlePasteCurlKey(m Model) (Model, tea.Cmd) {
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}

	text, err := clipboard.ReadAll()
	if err != nil {
		m.statusMessage = fmt.Sprintf("Paste failed: %v", err)
		return m, nil
	}

	curlType := detectCurlType(text)
	if curlType == "" {
		m.statusMessage = "Clipboard does not contain a curl or grpcurl command"
		return m, nil
	}

	var item *postman.Item
	if curlType == "grpcurl" {
		item, err = parseGRPCCurlToItem(text)
	} else {
		item, err = parseCurlToItem(text)
	}
	if err != nil {
		m.statusMessage = fmt.Sprintf("Failed to parse %s: %v", curlType, err)
		return m, nil
	}

	m = m.insertItemAtCursor(*item)
	return m, nil
}

func (m Model) openHelp(showAll bool) (Model, tea.Cmd) {
	m.helpShowAll = showAll
	// Kept separate from previousMode so opening help from a view (e.g. Response)
	// does not overwrite where that view itself returns to.
	m.helpReturnMode = m.mode
	m.mode = ViewHelp
	m.configureViewport(&m.helpViewport, m.buildHelpContent())
	if showAll {
		m.statusMessage = "All shortcuts  (j/k scroll, q/esc close)"
	} else {
		m.statusMessage = fmt.Sprintf("%s shortcuts  (j/k scroll, q/esc close)", m.getModeString())
	}
	return m, nil
}

func handleAddNewRequestKey(m Model) (Model, tea.Cmd) {
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}
	if m.isCombinedRoot(m.breadcrumb) {
		return m.blockCombinedRootEdit(), nil
	}
	m = m.enterRequestTypeSelectionMode()
	return m, nil
}

func (m Model) enterRequestTypeSelectionMode() Model {
	m.requestTypeSelectionMode = true
	m.previousMode = m.mode
	m.mode = ViewEdit
	m.cursor = 0
	m.items = []string{"HTTP", "gRPC", "Service Bus (ASB)", "AMQP", requestTypeBash}
	m.statusMessage = "Select request type (j/k navigate, Enter select, Esc cancel)"
	return m
}

func handleHelpKey(m Model) (Model, tea.Cmd) {
	return m.openHelp(false)
}

func handleHelpCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openHelp(true)
}

// goTopKey selects the first row; in the listeners view, the newest message.
const goTopKey = "g"

func handleGoTopKey(m Model) (Model, tea.Cmd) {
	switch m.mode {
	case ViewWorkflows:
		m.workflowCursor = 0
	case ViewListeners:
		return m.followLatestListenedMessage(), nil
	default:
		m.cursor = 0
	}
	return m, nil
}

func handleGoBottomKey(m Model) (Model, tea.Cmd) {
	switch m.mode {
	case ViewWorkflows:
		m.workflowCursor = max(len(m.workflowTreeRows())-1, 0)
	case ViewListeners:
		return m.selectOldestListenedMessage(), nil
	default:
		if len(m.items) > 0 {
			m.cursor = len(m.items) - 1
		}
	}
	return m, nil
}

func handleRefreshKey(m Model) (Model, tea.Cmd) {
	switch m.mode {
	case ViewCollections:
		m = m.loadCollectionsList()
		m.statusMessage = "Refreshed collections"
	case ViewRequests:
		m = m.refreshCurrentView()
		m.statusMessage = "Refreshed"
	case ViewEnvironments:
		m = m.loadEnvironmentsList()
		m.statusMessage = "Refreshed environments"
	}
	return m, nil
}

func handleAddWorkflowStepKey(m Model) (Model, tea.Cmd) {
	if m.activeWorkflow == nil {
		m.statusMessage = "No workflow open"
		return m, nil
	}
	if m.collection == nil {
		m.statusMessage = "Load a collection first"
		return m, nil
	}
	m.addingWorkflowStep = true
	m.previousMode = ViewWorkflows
	m.mode = ViewRequests
	m.breadcrumb = []string{}
	m = m.loadRequestsList()
	m.statusMessage = fmt.Sprintf("Select a request to add to %q  (esc to cancel)", m.activeWorkflow.ID)
	return m, nil
}

func (m Model) confirmAddWorkflowStep(item postman.Item) (Model, tea.Cmd) {
	m.addingWorkflowStep = false

	// Build step request path relative to collection (no collection name prefix).
	parts := append([]string{}, m.breadcrumb...)
	parts = append(parts, item.Name)
	requestPath := strings.Join(parts, "/")

	stepID := fmt.Sprintf("step-%d", len(m.activeWorkflow.Steps)+1)
	m.activeWorkflow.Steps = append(m.activeWorkflow.Steps, workflow.Step{
		ID:      stepID,
		Request: requestPath,
	})

	if m2, err := m.saveActiveWorkflow(); err != nil {
		m.statusMessage = fmt.Sprintf("Added step but failed to save: %v", err)
	} else {
		m = m2
		m.statusMessage = fmt.Sprintf("Added step %q → %s", stepID, requestPath)
	}

	m.breadcrumb = []string{}
	m.mode = ViewWorkflows
	return m, nil
}

func savedResponseToHTTPResponse(sr postman.SavedResponse) *http.Response {
	return &http.Response{
		StatusCode:     sr.StatusCode,
		Status:         sr.Status,
		Headers:        sr.ResponseHeaders,
		Body:           sr.Body,
		Duration:       time.Duration(sr.DurationMS) * time.Millisecond,
		RequestMethod:  sr.RequestMethod,
		RequestURL:     sr.RequestURL,
		RequestHeaders: sr.RequestHeaders,
		RequestBody:    sr.RequestBody,
	}
}
