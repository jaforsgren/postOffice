package ui

import (
	"slices"
	"time"

	"github.com/jaforsgren/postOffice/internal/postman"
)

// sessionSaveInterval is the least time between two saves of a changing session.
const sessionSaveInterval = 500 * time.Millisecond

// sessionViewNames names the views a session can reopen; every other view is
// saved as the requests list beneath it.
var sessionViewNames = map[ViewState]string{
	ViewCollections:  "collections",
	ViewRequests:     "requests",
	ViewEnvironments: "environments",
	ViewVariables:    "variables",
}

func sessionViewName(mode ViewState) string {
	if name, ok := sessionViewNames[mode]; ok {
		return name
	}
	return sessionViewNames[ViewRequests]
}

// savedViewState is the view session was saved in, read from the view number
// older versions saved when it has no view name.
func savedViewState(session *postman.Session) ViewState {
	if session.View == "" && session.LegacyMode != nil {
		return ViewState(*session.LegacyMode)
	}
	for mode, name := range sessionViewNames {
		if name == session.View {
			return mode
		}
	}
	return ViewRequests
}

// sessionListKeys are the keys of the rows in the current list: item names in
// the requests list, the listed names elsewhere.
func (m Model) sessionListKeys() []string {
	if m.mode != ViewRequests {
		return m.items
	}
	keys := make([]string, len(m.currentItems))
	for i, item := range m.currentItems {
		keys[i] = item.Name
	}
	return keys
}

// selectedSessionKey is the key of the row under the cursor, "" in an empty list.
func (m Model) selectedSessionKey() string {
	keys := m.sessionListKeys()
	if m.cursor < 0 || m.cursor >= len(keys) {
		return ""
	}
	return keys[m.cursor]
}

// restoreSessionSelection puts the cursor on the row session selected in the
// current view, or on the row number older versions saved; a row that is gone
// leaves the cursor on the first one.
func (m Model) restoreSessionSelection(session *postman.Session) Model {
	keys := m.sessionListKeys()
	m.cursor = 0
	if key := session.Selection(sessionViewName(m.mode)); key != "" {
		m.cursor = max(slices.Index(keys, key), 0)
		return m
	}
	if session.LegacyCursor != nil && *session.LegacyCursor < len(keys) {
		m.cursor = max(*session.LegacyCursor, 0)
	}
	return m
}
