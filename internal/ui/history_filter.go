package ui

import (
	"fmt"
	"slices"

	"github.com/jaforsgren/postOffice/internal/history"

	tea "github.com/charmbracelet/bubbletea"
)

// historyFilterKey cycles the history filter, like the workflows tree's step filter.
const historyFilterKey = stepFilterKey

type historyFilterKind int

const (
	historyFilterAll historyFilterKind = iota
	historyFilterFailed
	historyFilterSuccess
	historyFilterProtocol
	historyFilterEnvironment
)

// historyFilter hides the history entries it does not admit. value is the
// protocol or environment the per-protocol and per-environment filters keep.
type historyFilter struct {
	kind  historyFilterKind
	value string
}

func (f historyFilter) admits(entry history.Entry) bool {
	switch f.kind {
	case historyFilterFailed:
		return !entry.Succeeded()
	case historyFilterSuccess:
		return entry.Succeeded()
	case historyFilterProtocol:
		return string(entry.Protocol) == f.value
	case historyFilterEnvironment:
		return entry.EnvironmentName == f.value
	default:
		return true
	}
}

func (f historyFilter) String() string {
	switch f.kind {
	case historyFilterFailed:
		return "failed"
	case historyFilterSuccess:
		return "success"
	case historyFilterProtocol:
		return "protocol " + f.value
	case historyFilterEnvironment:
		return "env " + f.value
	default:
		return "all"
	}
}

// historyFilterChoices is the order f cycles through: all, failed, success,
// then each protocol and each environment entries have, sorted. Entries
// without an environment are only reachable through all, failed and success.
func historyFilterChoices(entries []history.Entry) []historyFilter {
	var protocols, environments []string
	for _, entry := range entries {
		if entry.Protocol != "" && !slices.Contains(protocols, string(entry.Protocol)) {
			protocols = append(protocols, string(entry.Protocol))
		}
		if entry.EnvironmentName != "" && !slices.Contains(environments, entry.EnvironmentName) {
			environments = append(environments, entry.EnvironmentName)
		}
	}
	slices.Sort(protocols)
	slices.Sort(environments)

	choices := []historyFilter{{kind: historyFilterAll}, {kind: historyFilterFailed}, {kind: historyFilterSuccess}}
	for _, protocol := range protocols {
		choices = append(choices, historyFilter{kind: historyFilterProtocol, value: protocol})
	}
	for _, environment := range environments {
		choices = append(choices, historyFilter{kind: historyFilterEnvironment, value: environment})
	}
	return choices
}

// next is the choice after f, back to all after the last one or when f is no longer a choice.
func (f historyFilter) next(choices []historyFilter) historyFilter {
	return choices[(slices.Index(choices, f)+1)%len(choices)]
}

func handleHistoryFilterKey(m Model) (Model, tea.Cmd) {
	m.historyFilter = m.historyFilter.next(historyFilterChoices(m.scopedHistoryEntries()))
	m.requestHistoryCursor = 0
	m.historyDetailScroll = 0
	m.setStatus(fmt.Sprintf("Showing %s entries (%d); %s for the next filter", m.historyFilter, len(m.visibleHistoryEntries()), historyFilterKey))
	return m, nil
}
