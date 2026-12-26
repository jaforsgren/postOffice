package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/ui/kit"

	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	topBarSectionRows = 6 // rows under each section heading
	// topBarMaxShortcutRows is how tall the shortcuts may grow the top bar when they don't fit
	// side by side.
	topBarMaxShortcutRows = 10

	statusBarPaddingCols = 2 // statusBarStyle's horizontal padding

	topBarTitle       = "PostOffice"
	topBarNameMax     = 25
	envActiveMarker   = "● "
	envInactiveMarker = "○ "
)

var topBar = kit.TopBar{
	Title:           topBarTitle,
	SectionRows:     topBarSectionRows,
	MaxShortcutRows: topBarMaxShortcutRows,
	Styles: kit.TopBarStyles{
		Bar:                 titleStyle,
		Title:               AccentStyle.Bold(true),
		Heading:             lipgloss.NewStyle().Foreground(ColorDim).Bold(true),
		Separator:           lipgloss.NewStyle().Foreground(ColorBorder),
		ShortcutKey:         lipgloss.NewStyle().Foreground(ColorShortcut).Bold(true),
		ShortcutDescription: lipgloss.NewStyle().Foreground(ColorSubtle),
	},
}

// renderTopBar lays the context, the loaded environments and the shortcuts
// out as headed sections divided by vertical rules.
func (m Model) renderTopBar() string {
	return topBar.Render(m.width, m.topBarSections(), m.contextualShortcuts())
}

// topBarHeight is the rendered height, which grows while the view's shortcuts don't fit side by side.
func (m Model) topBarHeight() int {
	return topBar.Height(m.width, m.topBarSections(), m.contextualShortcuts())
}

func (m Model) topBarSections() []kit.TopBarSection {
	return []kit.TopBarSection{
		{Heading: "CONTEXT", Lines: m.buildContextInfo()},
		{Heading: "ENVIRONMENTS", Lines: m.buildEnvironmentsSection()},
	}
}

func truncateName(name string) string {
	return kit.TruncateEnd(name, topBarNameMax)
}

func (m Model) buildContextInfo() []string {
	titleOrangeStyle := AccentStyle
	valueWhiteStyle := lipgloss.NewStyle().Foreground(ColorBright)
	dimStyle := lipgloss.NewStyle().Foreground(ColorDim)

	var lines []string

	collectionName := "none"
	if m.collection != nil {
		collectionName = truncateName(m.collection.Info.Name)
	}
	lines = append(lines,
		"📦 "+titleOrangeStyle.Render("Collection: ")+
			valueWhiteStyle.Render(collectionName)+
			dimStyle.Render(fmt.Sprintf(" <%d requests>", m.countTotalRequests())))

	lines = append(lines, m.buildLoadedNamesLine("📁", "Collections", m.parser.ListCollections(), m.parser.IsCollectionActive))

	envName := "none"
	envStyle := lipgloss.NewStyle().Foreground(ColorError) // red = no env
	if m.environment != nil {
		envName = truncateName(m.environment.Name)
		envStyle = SuccessStyle.Bold(true) // green = active
	}
	lines = append(lines, "🌍 "+titleOrangeStyle.Render("Env: ")+envStyle.Render(envName))

	unsavedCount := len(m.modifiedCollections) + len(m.modifiedEnvironments)
	unsavedEmoji := "💾"
	if unsavedCount > 0 {
		unsavedEmoji = "⚠️"
	}
	lines = append(lines,
		unsavedEmoji+" "+
			titleOrangeStyle.Render("Unsaved: ")+
			valueWhiteStyle.Render(fmt.Sprintf("%d", unsavedCount)))

	lines = append(lines,
		"📍 "+
			titleOrangeStyle.Render("Mode: ")+
			valueWhiteStyle.Render(m.getModeString()))
	response, execution := m.topBarResponse()
	responseEmoji := "📬"
	responseValue := "none"
	if response != nil {
		if response.Error != nil {
			responseEmoji = "❌"
			responseValue = "Error"
		} else {
			statusCode := response.Status
			if strings.HasPrefix(statusCode, "2") {
				responseEmoji = "✅"
			} else if strings.HasPrefix(statusCode, "3") {
				responseEmoji = "↗️"
			} else if strings.HasPrefix(statusCode, "4") {
				responseEmoji = "⚠️"
			} else if strings.HasPrefix(statusCode, "5") {
				responseEmoji = "🔥"
			}
			responseValue = statusCode
		}

		if execution != nil {
			responseValue += fmt.Sprintf(" (%s)", formatTimeAgo(time.Since(execution.Timestamp)))
		}
	}
	lines = append(lines,
		responseEmoji+" "+
			titleOrangeStyle.Render("Response: ")+
			valueWhiteStyle.Render(responseValue))

	return lines
}

// buildEnvironmentsSection lists every loaded environment on its own row,
// marking the active ones, with a "+N more" row when they don't all fit.
func (m Model) buildEnvironmentsSection() []string {
	dimStyle := lipgloss.NewStyle().Foreground(ColorDim)
	activeStyle := SuccessStyle.Bold(true)
	inactiveStyle := lipgloss.NewStyle().Foreground(ColorBright)

	names := m.parser.ListEnvironments()
	if len(names) == 0 {
		return []string{dimStyle.Render("none loaded")}
	}

	shown := names
	if len(names) > topBarSectionRows {
		shown = names[:topBarSectionRows-1]
	}
	var lines []string
	for _, name := range shown {
		if m.parser.IsEnvironmentActive(name) {
			lines = append(lines, activeStyle.Render(envActiveMarker+truncateName(name)))
		} else {
			lines = append(lines, inactiveStyle.Render(envInactiveMarker+truncateName(name)))
		}
	}
	if len(shown) < len(names) {
		lines = append(lines, dimStyle.Render(fmt.Sprintf("+%d more", len(names)-len(shown))))
	}
	return lines
}

// buildLoadedNamesLine renders every loaded collection/environment name for
// the topbar, so all of them stay visible (not just the currently active
// one) — active names (per isActive) are highlighted, and the list is
// truncated with a "+N" count if it doesn't fit the topbar column.
func (m Model) buildLoadedNamesLine(icon, label string, names []string, isActive func(string) bool) string {
	titleOrangeStyle := AccentStyle
	dimStyle := lipgloss.NewStyle().Foreground(ColorDim)
	activeStyle := SuccessStyle.Bold(true)
	inactiveStyle := lipgloss.NewStyle().Foreground(ColorBright)

	prefix := icon + " " + titleOrangeStyle.Render(label+": ")

	if len(names) == 0 {
		return prefix + dimStyle.Render("none")
	}

	const nameBudget = 40 // visible columns available for the joined name list
	const perNameMax = 18 // longest a single name is shown before truncating

	var shown []string
	used := 0
	for i, name := range names {
		display := name
		if len(display) > perNameMax {
			display = display[:perNameMax-1] + "…"
		}
		if used+len(display) > nameBudget && i > 0 {
			break
		}
		style := inactiveStyle
		if isActive(name) {
			style = activeStyle
		}
		shown = append(shown, style.Render(display))
		used += len(display) + 2 // account for the ", " separator
	}

	line := prefix + strings.Join(shown, ", ")
	if len(shown) < len(names) {
		line += dimStyle.Render(fmt.Sprintf(" +%d", len(names)-len(shown)))
	}
	return line
}

// topBarResponse is the response the top bar reports, with its execution when
// known for the time since: the selected step's in the workflow views, else
// the last one sent.
func (m Model) topBarResponse() (*http.Response, *RequestExecution) {
	if _, onStep := m.selectedWorkflowRow(); onStep && m.mode == ViewWorkflows {
		return m.selectedStepResponse()
	}
	if m.lastResponse == nil {
		return nil, nil
	}
	if execution, exists := m.requestExecutions[m.lastExecutedItemID]; exists && m.lastExecutedItemID != "" {
		return m.lastResponse, execution
	}
	return m.lastResponse, nil
}

func (m Model) getModeString() string {
	switch m.mode {
	case ViewCollections:
		return "Collections"
	case ViewRequests:
		return "Requests"
	case ViewResponse:
		return "Response"
	case ViewInfo:
		return "Info"
	case ViewEnvironments:
		return "Environments"
	case ViewVariables:
		return "Variables"
	case ViewEdit:
		return "Edit (*)"
	case ViewChanges:
		return "Changes"
	case ViewJSON:
		return "JSON"
	case ViewLog:
		return "Logs"
	case ViewFileBrowser:
		return "File Browser"
	case ViewSavedResponses:
		return requestRecordsTitle
	case ViewHelp:
		return "Help"
	case ViewGRPCReflect:
		return "gRPC Reflection"
	case ViewRequestVariables:
		return "Request Variables"
	case ViewWorkflows:
		return "Workflows"
	case ViewWorkflowRun:
		return "Workflow Run"
	case ViewHistory:
		if m.requestRecordsOpen {
			return requestRecordsTitle
		}
		return "Request History"
	case ViewHistoryDiff:
		return "History Diff"
	case ViewTiming:
		return "Timing"
	case ViewDependencyGraph:
		return "Dependency Graph"
	case ViewListeners:
		return "Listeners"
	case ViewListenerMessage:
		return "Listened Message"
	default:
		return ""
	}
}

func (m Model) countTotalRequests() int {
	if m.collection == nil {
		return 0
	}
	return m.countRequestsRecursive(m.collection.Items)
}

func (m Model) countRequestsRecursive(items []postman.Item) int {
	count := 0
	for _, item := range items {
		if item.IsRequest() {
			count++
		} else if item.IsFolder() {
			count += m.countRequestsRecursive(item.Items)
		}
	}
	return count
}

func (m Model) renderCommandBar() string {
	if m.commandMode {
		display := ":" + m.commandInput.View()
		inputLen := len(m.commandInput.Value())
		if m.commandSuggestion != "" && inputLen > 0 && inputLen <= len(m.commandSuggestion) {
			fadedStyle := lipgloss.NewStyle().Foreground(ColorDim)
			remaining := m.commandSuggestion[inputLen:]
			display += fadedStyle.Render(remaining)
		}
		return commandBarStyle.Width(m.width).Render(display)
	}
	if m.searchMode {
		return commandBarStyle.Width(m.width).Render("/" + m.searchInput.View())
	}
	if m.pendingConfirmation != nil {
		return commandBarStyle.Width(m.width).Render(m.pendingConfirmation.prompt)
	}
	return commandBarStyle.Width(m.width).Render("")
}

func (m Model) renderStatusBar() string {
	help := m.commandRegistry.NavigationHelp(m.mode)

	if m.unseenListenedMessages > 0 {
		help = watchingStyle.Render(fmt.Sprintf(newMessagesIndicator, m.unseenListenedMessages, listenersViewKey)) + " | " + help
	}

	// Wrapping would make the status bar taller than statusBarHeight.
	help = ansi.Truncate(help, max(m.width-statusBarPaddingCols, 0), "…")

	if m.statusMessage == "" {
		return statusBarStyle.Width(m.width).Render("\n" + help)
	}

	// Status message on its own line, full width, truncated only if wider than the terminal.
	msg := m.statusMessage
	maxMsgRunes := m.width - 4 // account for padding
	if maxMsgRunes > 0 && len([]rune(msg)) > maxMsgRunes {
		msg = string([]rune(msg)[:maxMsgRunes-1]) + "…"
	}
	if m.statusIsError {
		msg = ErrorStyle.Render(msg)
	}

	return statusBarStyle.Width(m.width).Render(msg + "\n" + help)
}
