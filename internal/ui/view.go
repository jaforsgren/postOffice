package ui

import (
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	var sections []string

	if !m.topBarHidden {
		sections = append(sections, m.renderTopBar())
	}
	sections = append(sections, m.renderContent()...)
	sections = append(sections, m.renderCommandBar())
	sections = append(sections, m.renderStatusBar())

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m Model) renderContent() []string {
	switch m.mode {
	case ViewResponse:
		return []string{m.renderResponseView()}

	case ViewInfo:
		return []string{m.renderInfoView()}

	case ViewJSON:
		return []string{m.renderJSONView()}

	case ViewEdit:
		metrics := m.calculateLayout()
		return []string{m.renderEditPopup(metrics.contentHeight)}

	case ViewGRPCReflect:
		metrics := m.calculateLayout()
		return []string{m.renderGRPCReflect(metrics.contentHeight)}

	case ViewRequestVariables:
		metrics := m.calculateLayout()
		return []string{m.renderRequestVariables(metrics.contentHeight)}

	case ViewVariables:
		return []string{m.renderVariablesView()}

	case ViewLog:
		return []string{m.renderLogsView()}
	case ViewFileBrowser:
		return []string{m.renderFileBrowser()}

	case ViewWorkflows:
		return []string{m.renderWorkflowsList()}

	case ViewWorkflowRun:
		return []string{m.renderWorkflowRunView()}

	case ViewSavedResponses:
		return []string{m.renderSavedResponsesView()}

	case ViewHelp:
		return []string{m.renderHelpView()}

	case ViewRequests:
		if m.splitViewActive {
			return []string{m.renderRequestSplitView()}
		}
		return []string{m.renderMainWindow()}

	case ViewHistory:
		return []string{m.renderHistoryView()}

	case ViewHistoryDiff:
		return []string{m.renderHistoryDiffView()}

	case ViewTiming:
		return []string{m.renderTimingPopup()}

	case ViewDependencyGraph:
		return []string{m.renderDependencyGraphView()}

	case ViewListeners:
		return []string{m.renderListenersView()}

	case ViewListenerMessage:
		return []string{m.renderListenerMessageView()}

	default:
		return []string{m.renderMainWindow()}
	}
}
