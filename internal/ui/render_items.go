package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	itemNameWidth          = 60
	itemNameTruncationTail = "..."
)

func (m Model) renderMainWindow() string {
	return m.renderItemsList(m.paneHeight())
}

// renderInMainWindow frames content in the bordered main window that fills the content area.
func (m Model) renderInMainWindow(content string) string {
	return mainWindowStyle.
		Height(m.paneHeight()).
		Width(m.width - windowWidthInset).
		Render(content)
}

func (m Model) renderItemsList(availableHeight int) string {
	if len(m.items) == 0 {
		return m.renderEmptyItems(availableHeight)
	}

	content := strings.Join(m.buildItemsListLines(availableHeight, itemNameWidth), "\n")
	return mainWindowStyle.
		Height(availableHeight).
		Width(m.width - windowWidthInset).
		Render(content)
}

// buildItemsListLines returns the header and the window of item lines around
// the cursor. The window is one line shorter than availableHeight minus the
// header, regardless of the caller's padding.
func (m Model) buildItemsListLines(availableHeight int, nameWidth int) []string {
	var lines []string

	if m.viewingFavorites {
		lines = append(lines, folderStyle.Render("★ Favorites"))
		lines = append(lines, "")
	} else if len(m.breadcrumb) > 0 {
		breadcrumbLine := "/ " + strings.Join(m.breadcrumb, " / ")
		lines = append(lines, folderStyle.Render(breadcrumbLine))
		lines = append(lines, "")
	}

	visibleLines := availableHeight - len(lines) - 1
	startIdx, endIdx := calculateVisibleWindow(m.cursor, len(m.items), visibleLines)

	for i := startIdx; i < endIdx; i++ {
		lines = append(lines, m.formatItemLine(i, nameWidth))
	}

	return lines
}

func (m Model) renderEmptyItems(availableHeight int) string {
	return mainWindowStyle.
		Height(availableHeight).
		Width(m.width - windowWidthInset).
		Render(m.emptyItemsMessage())
}

func (m Model) emptyItemsMessage() string {
	emptyMsg := "No items to display\n\n"
	emptyMsg += "Commands:\n"
	emptyMsg += "  :load <path> or :l <path>     - Load a Postman collection\n"
	emptyMsg += "  :loadenv <path> or :le <path> - Load a Postman environment\n"
	emptyMsg += "  :collections or :c            - List loaded collections\n"
	emptyMsg += "  :environments or :e           - List loaded environments\n"
	emptyMsg += "  :variables or :v              - List all variables with sources\n"
	emptyMsg += "  :requests or :r               - Browse requests in current collection\n"
	emptyMsg += "  / (in lists)                  - Search (recursive for requests)\n"
	emptyMsg += "  :help or :h or :?             - Show this help\n"
	emptyMsg += "  :quit or :q                   - Quit application\n"
	if m.collection != nil {
		emptyMsg += fmt.Sprintf("\n[Collection loaded: %s - %d items]\n", m.collection.Info.Name, len(m.collection.Items))
	}
	return emptyMsg
}

func (m Model) formatItemLine(index int, nameWidth int) string {
	line := m.items[index]

	modifiedPrefix := ""
	executionInfo := ""

	if m.mode == ViewCollections && m.parser.IsCollectionActive(line) {
		modifiedPrefix = "[x] "
	} else if m.mode == ViewEnvironments && m.parser.IsEnvironmentActive(line) {
		modifiedPrefix = "[x] "
	}
	modifiedPrefix += m.unsavedPrefix(index)

	if m.mode == ViewRequests && index < len(m.currentItems) {
		item := m.currentItems[index]
		if item.IsFolder() && m.hasSavedFolderWorkflow(m.folderPathForIndex(index), item.Name) {
			line += " " + folderWorkflowIndicator
		}
		if item.IsRequest() {
			itemID := m.requestItemID(m.folderPathForIndex(index), item.Name)
			if m.favorites[m.requestItemID(m.folderPathForIndex(index), item.Name)] {
				modifiedPrefix = "★ "
			}
			if m.isItemModified(itemID) {
				modifiedPrefix += unsavedMarker
			}

			if exec, exists := m.requestExecutions[itemID]; exists {
				statusColor := executionStatusColor(exec.Status)

				elapsed := time.Since(exec.Timestamp)
				timeStr := formatTimeAgo(elapsed)

				statusStyle := lipgloss.NewStyle().Foreground(statusColor)
				timeStyle := lipgloss.NewStyle().Foreground(ColorSubtle)
				executionInfo = "  " + statusStyle.Render(exec.Status) + " " + timeStyle.Render(timeStr)
			}
			if active, watching := m.listeners[itemID]; watching {
				executionInfo += "  " + watchingStyle.Render(fmt.Sprintf("%s (%d)", watchingIndicator, active.received))
			}
			if run := m.requestRepeat; run != nil && run.itemID == itemID {
				executionInfo += "  " + workflowStatusStyle(workflow.StatusRunning).Render(run.progressLabel())
			}
		}
	}

	locationInfo := ""
	if m.mode == ViewCollections || m.mode == ViewEnvironments {
		if path, exists := m.itemLocation(line); exists {
			locationInfo = "  " + MutedStyle.Render(path)
		}
	}

	cursor := "  "
	if index == m.cursor {
		cursor = "> "
	}

	// Measured in display cells, not bytes: names hold multi-byte runes (tree markers, "→", emoji
	// such as folderWorkflowIndicator) that would otherwise shift the status column.
	line = ansi.Truncate(line, nameWidth, itemNameTruncationTail)
	line += strings.Repeat(" ", nameWidth-ansi.StringWidth(line))

	fullLine := cursor + modifiedPrefix + line + executionInfo + locationInfo

	if index == m.cursor {
		return selectedItemStyle.Render(fullLine)
	}

	style := m.getItemStyle(m.items[index])
	return style.Render(fullLine)
}

func formatTimeAgo(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	} else if d < time.Hour {
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// itemLocation returns the source file path for a collections/environments list
// entry, so formatItemLine can render it as a location column.
func (m Model) itemLocation(name string) (string, bool) {
	switch m.mode {
	case ViewCollections:
		return m.parser.GetCollectionPath(name)
	case ViewEnvironments:
		return m.parser.GetEnvironmentPath(name)
	default:
		return "", false
	}
}

func (m Model) getItemStyle(itemText string) lipgloss.Style {
	itemText = strings.TrimLeft(itemText, " ")
	if strings.HasPrefix(itemText, "[DIR]") {
		return folderStyle
	}
	if strings.HasPrefix(itemText, "[GET]") || strings.HasPrefix(itemText, "[POST]") ||
		strings.HasPrefix(itemText, "[PUT]") || strings.HasPrefix(itemText, "[DELETE]") ||
		strings.HasPrefix(itemText, "[GRPC]") ||
		strings.HasPrefix(itemText, "[ASB]") || strings.HasPrefix(itemText, "[AMQP]") {
		return requestStyle
	}
	return normalItemStyle
}

// executionStatusColor colours a request's last status by its HTTP class.
func executionStatusColor(status string) lipgloss.Color {
	switch {
	case status == statusSending:
		return ColorHighlight
	case strings.HasPrefix(status, "2"):
		return ColorSuccess
	case strings.HasPrefix(status, "3"):
		return ColorWarning
	case strings.HasPrefix(status, "4"):
		return ColorError
	case strings.HasPrefix(status, "5"):
		return ColorErrorDim
	}
	return ColorMuted
}
