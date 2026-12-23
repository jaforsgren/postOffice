package ui

import (
	"strings"

	"github.com/jaforsgren/postOffice/internal/postman"
)

// searchableModes are the lists that / searches.
var searchableModes = []ViewState{ViewCollections, ViewRequests, ViewEnvironments, ViewVariables, ViewWorkflows, ViewListeners}

// clearSearch shows the unfiltered list again.
func (m Model) clearSearch() Model {
	m.searchActive = false
	m.searchInput.SetValue("")
	m.items = m.allItems
	m.currentItems = m.allCurrentItems
	switch m.mode {
	case ViewVariables:
		m.variables = m.allVariables
	case ViewWorkflows:
		m = m.searchWorkflowTree("")
	case ViewListeners:
		m.listenerQuery = ""
		m = m.followLatestListenedMessage()
	}
	m.cursor = 0
	return m
}

func (m Model) searchResultCount() int {
	switch m.mode {
	case ViewVariables:
		return len(m.variables)
	case ViewWorkflows:
		return m.workflowTreeMatchCount()
	case ViewListeners:
		return len(m.visibleListenedMessages())
	default:
		return len(m.items)
	}
}

// filterVariables keeps the variables whose key or value contains query
// (lower case).
func filterVariables(variables []postman.VariableSource, query string) []postman.VariableSource {
	var matches []postman.VariableSource
	for _, variable := range variables {
		if strings.Contains(strings.ToLower(variable.Key), query) || strings.Contains(strings.ToLower(variable.Value), query) {
			matches = append(matches, variable)
		}
	}
	return matches
}

func variableKeys(variables []postman.VariableSource) []string {
	keys := make([]string, len(variables))
	for i, variable := range variables {
		keys[i] = variable.Key
	}
	return keys
}
