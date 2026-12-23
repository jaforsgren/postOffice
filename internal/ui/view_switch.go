package ui

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"
)

// viewSwitchKeys open the main views directly, without command mode.
const (
	collectionsViewKey  = "1"
	requestsViewKey     = "2"
	environmentsViewKey = "3"
	variablesViewKey    = "4"
)

// viewSwitchModes are the views the view keys work from: every view whose
// keys go through the registry.
var viewSwitchModes = []ViewState{
	ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewChanges,
	ViewResponse, ViewInfo, ViewJSON, ViewLog, ViewSavedResponses, ViewHistory,
	ViewWorkflows, ViewWorkflowRun, ViewDependencyGraph,
	ViewListeners, ViewListenerMessage,
}

// commandModeStates are the views ":" opens command mode from.
var commandModeStates = append(slices.Clone(viewSwitchModes), ViewHelp, ViewTiming)

// helpKeyStates are the views "?" opens help from: all but help itself.
var helpKeyStates = append(slices.Clone(viewSwitchModes), ViewTiming)

// viewSwitchBindings bind each view key to the command opening that view.
func viewSwitchBindings() []*KeyBinding {
	views := []struct {
		key         string
		description string
		open        CommandHandler
	}{
		{collectionsViewKey, "Collections view", handleCollectionsCommand},
		{requestsViewKey, "Requests view", handleRequestsCommand},
		{environmentsViewKey, "Environments view", handleEnvironmentsCommand},
		{variablesViewKey, "Variables view", handleVariablesCommand},
	}
	bindings := make([]*KeyBinding, len(views))
	for i, view := range views {
		open := view.open
		bindings[i] = &KeyBinding{
			Keys:        []string{view.key},
			Description: view.description,
			ShortHelp:   view.key,
			Handler:     func(m Model) (Model, tea.Cmd) { return open(m, nil) },
			AvailableIn: viewSwitchModes,
		}
	}
	return bindings
}
