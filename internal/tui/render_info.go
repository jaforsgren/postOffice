package tui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/postman"

	"github.com/charmbracelet/lipgloss"
)

const (
	documentationHeading = "Documentation:"
	infoIndent           = "  "
)

const noItemSelectedMessage = "No item selected"

func (m Model) renderInfoPopup(availableHeight int) string {
	if m.currentInfoItem == nil && m.environment == nil {
		return m.renderEmptyPopup(noItemSelectedMessage, availableHeight)
	}

	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(popupBorderColor).
		Height(availableHeight).
		Width(m.width-4).
		Padding(1, 2).
		Render(m.infoViewport.View())
}

func (m Model) renderInfoView() string {
	if m.currentInfoItem == nil && m.environment == nil {
		metrics := m.calculateLayout()
		return mainWindowStyle.
			Height(metrics.contentHeight).
			Width(m.width - 4).
			Render(noItemSelectedMessage)
	}

	return mainWindowStyle.
		Height(m.calculateLayout().contentHeight).
		Width(m.width - 4).
		Render(m.infoViewport.View())
}

func (m Model) buildEnvironmentInfoLines() []string {
	var lines []string

	lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Environment: "+m.environment.Name+" (q: close)"))
	lines = append(lines, "")
	lines = append(lines, requestStyle.Render("ID: ")+m.environment.ID)
	lines = append(lines, "")

	if len(m.environment.Values) == 0 {
		lines = append(lines, "No variables defined")
		return lines
	}

	lines = append(lines, m.buildEnvironmentVariablesTable()...)
	return lines
}

func (m Model) buildEnvironmentVariablesTable() []string {
	var lines []string

	keyColWidth := 30
	valueColWidth := m.width - keyColWidth - 10

	headerKey := lipgloss.NewStyle().Bold(true).Width(keyColWidth).Render("Variable")
	headerValue := lipgloss.NewStyle().Bold(true).Render("Value")
	lines = append(lines, headerKey+"  "+headerValue)
	lines = append(lines, strings.Repeat("─", m.width-10))

	for i, variable := range m.environment.Values {
		keyStyle := normalItemStyle
		valueStyle := normalItemStyle
		prefix := "  "

		if i == m.envVarCursor {
			keyStyle = selectedItemStyle
			valueStyle = selectedItemStyle
			prefix = "> "
		}

		key := keyStyle.Width(keyColWidth - 2).Render(variable.Key)
		value := m.formatEnvironmentVariableValue(variable, i == m.envVarCursor, valueColWidth, keyColWidth)

		line := prefix + key + "  " + valueStyle.Render(value)
		if choices := (postman.VariableValue{Value: variable.Value, Choices: variable.Choices, ChoiceNotes: variable.ChoiceNotes}); choices.IsChoice() {
			line += "  " + subtleStyle.Render(choiceSummary(choices)+" "+strings.Join(notedChoices(choices), ", "))
		}
		lines = append(lines, line)

		if i == m.envVarCursor && !variable.Enabled {
			disabledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
			lines = append(lines, strings.Repeat(" ", keyColWidth)+disabledStyle.Render("(disabled)"))
		}

		if i == m.envVarCursor {
			lines = append(lines, "")
		}
	}

	return lines
}

func (m Model) formatEnvironmentVariableValue(variable postman.EnvVariable, isSelected bool, valueColWidth int, keyColWidth int) string {
	value := variable.Value

	if isSelected {
		if len(value) > valueColWidth {
			valueLines := strings.Split(value, "\n")
			if len(valueLines) > 1 {
				value = valueLines[0]
				for j := 1; j < len(valueLines) && j < 5; j++ {
					value += "\n" + strings.Repeat(" ", keyColWidth) + valueLines[j]
				}
				if len(valueLines) > 5 {
					value += "\n" + strings.Repeat(" ", keyColWidth) + "..."
				}
			}
		}
	} else {
		if len(value) > valueColWidth {
			value = value[:valueColWidth-3] + "..."
		}
		value = strings.ReplaceAll(value, "\n", " ")
	}

	return value
}

func (m Model) buildItemInfoLines() []string {
	var lines []string

	lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Item Info (q: close)"))
	lines = append(lines, "")
	lines = append(lines, m.buildItemDetailLines(m.viewportWidth())...)

	return lines
}

// buildItemDetailLines describes the info item; its documentation wraps to
// width, the width of the view showing it.
func (m Model) buildItemDetailLines(width int) []string {
	var lines []string

	lines = append(lines, requestStyle.Render("Name:"))
	lines = append(lines, "  "+m.currentInfoItem.Name)
	lines = append(lines, "")

	if m.currentInfoItem.IsFolder() {
		lines = append(lines, m.buildFolderInfoLines(width)...)
	} else if m.currentInfoItem.IsRequest() {
		lines = append(lines, m.buildRequestInfoLines(width)...)
	}

	return lines
}

// buildFolderInfoLines leads with the folder's documentation, which is what
// the info pane is mostly opened for, before its type and contents.
func (m Model) buildFolderInfoLines(width int) []string {
	lines := m.buildDocumentationSection(width)
	if len(lines) > 0 {
		lines = append(lines, "")
	}

	lines = append(lines, requestStyle.Render("Type:"))
	lines = append(lines, "  Folder")
	lines = append(lines, "")

	lines = append(lines, requestStyle.Render("Contents:"))
	folderCount := 0
	requestCount := 0
	for _, item := range m.currentInfoItem.Items {
		if item.IsFolder() {
			folderCount++
		} else if item.IsRequest() {
			requestCount++
		}
	}
	lines = append(lines, fmt.Sprintf("  Folders: %d", folderCount))
	lines = append(lines, fmt.Sprintf("  Requests: %d", requestCount))
	lines = append(lines, fmt.Sprintf("  Total: %d", len(m.currentInfoItem.Items)))

	return lines
}

func (m Model) buildRequestInfoLines(width int) []string {
	var lines []string

	req := m.currentInfoItem.Request

	if m.currentInfoItem.IsGRPC() {
		lines = append(lines, requestStyle.Render("Type:"))
		lines = append(lines, "  gRPC Request")
		lines = append(lines, "")
		lines = append(lines, m.buildGRPCInfoSection(req)...)
		lines = append(lines, m.buildDependenciesSection()...)
		lines = append(lines, m.buildScriptsSection()...)
		lines = append(lines, m.buildDocumentationSection(width)...)
		return lines
	}

	if m.currentInfoItem.IsBash() {
		lines = append(lines, requestStyle.Render("Type:"))
		lines = append(lines, "  Bash Script")
		lines = append(lines, "")
		lines = append(lines, m.buildBashInfoSection(req)...)
		lines = append(lines, m.buildDependenciesSection()...)
		lines = append(lines, m.buildScriptsSection()...)
		lines = append(lines, m.buildDocumentationSection(width)...)
		return lines
	}

	lines = append(lines, requestStyle.Render("Type:"))
	lines = append(lines, "  HTTP Request")
	lines = append(lines, "")

	variables := m.variablesAt(m.breadcrumb)

	lines = append(lines, m.buildMethodSection(req)...)
	lines = append(lines, m.buildURLSection(req, variables)...)
	lines = append(lines, m.buildHeadersSection(req, variables)...)
	lines = append(lines, m.buildBodySection(req, variables)...)
	lines = append(lines, m.buildDependenciesSection()...)
	lines = append(lines, m.buildScriptsSection()...)
	lines = append(lines, m.buildDocumentationSection(width)...)

	return lines
}

func (m Model) buildGRPCInfoSection(req *postman.Request) []string {
	var lines []string

	variables := m.variablesAt(m.breadcrumb)

	rawURL := req.URL.Raw
	endpoint, service, method, tlsEnabled := parseGRPCURL(rawURL)

	tlsLabel := "Disabled (insecure)"
	if tlsEnabled {
		tlsLabel = "Enabled"
	}
	lines = append(lines, requestStyle.Render("TLS:"))
	lines = append(lines, "  "+tlsLabel)
	lines = append(lines, "")

	lines = append(lines, requestStyle.Render("Endpoint:"))
	lines = append(lines, "  "+endpoint)
	resolvedEndpoint := postman.ResolveVariables(endpoint, variables)
	if endpoint != resolvedEndpoint {
		resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
		lines = append(lines, "  → "+resolvedStyle.Render(resolvedEndpoint))
	}
	lines = append(lines, "")

	if service != "" {
		lines = append(lines, requestStyle.Render("Service:"))
		lines = append(lines, "  "+service)
		lines = append(lines, "")
	}

	if method != "" {
		lines = append(lines, requestStyle.Render("Method:"))
		lines = append(lines, "  "+method)
		lines = append(lines, "")
	}

	if len(req.Header) > 0 {
		lines = append(lines, requestStyle.Render("Metadata:"))
		for _, header := range req.Header {
			originalValue := header.Value
			resolvedValue := postman.ResolveVariables(originalValue, variables)
			lines = append(lines, fmt.Sprintf("  %s: %s", header.Key, originalValue))
			if originalValue != resolvedValue {
				resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
				lines = append(lines, "    → "+resolvedStyle.Render(resolvedValue))
			}
		}
		lines = append(lines, "")
	}

	if req.Body != nil && req.Body.Raw != "" {
		lines = append(lines, requestStyle.Render("Message:"))
		originalBody := req.Body.Raw
		resolvedBody := postman.ResolveVariables(originalBody, variables)
		if originalBody != resolvedBody {
			lines = append(lines, "")
			lines = append(lines, folderStyle.Render("  Template:"))
			lines = append(lines, m.formatBodyLines(originalBody, 5)...)
			lines = append(lines, "")
			resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
			lines = append(lines, resolvedStyle.Render("  Resolved:"))
			lines = append(lines, m.formatBodyLines(resolvedBody, 5)...)
		} else {
			bodyLines := strings.Split(req.Body.Raw, "\n")
			for _, line := range bodyLines {
				lines = append(lines, "  "+line)
			}
		}
		lines = append(lines, "")
	}

	return lines
}

// parseGRPCURL extracts the endpoint, service name, method, and TLS flag from a gRPC URL.
// Supported formats:
//
//	grpc://host:port/package.ServiceName/MethodName   — insecure
//	grpcs://host:port/package.ServiceName/MethodName  — TLS
func parseGRPCURL(rawURL string) (endpoint, service, method string, tlsEnabled bool) {
	lower := strings.ToLower(rawURL)
	var withoutScheme string
	switch {
	case strings.HasPrefix(lower, "grpcs://"):
		tlsEnabled = true
		withoutScheme = rawURL[len("grpcs://"):]
	case strings.HasPrefix(lower, "grpc://"):
		withoutScheme = rawURL[len("grpc://"):]
	default:
		withoutScheme = rawURL
	}
	slashIdx := strings.Index(withoutScheme, "/")
	if slashIdx == -1 {
		return withoutScheme, "", "", tlsEnabled
	}
	endpoint = withoutScheme[:slashIdx]
	remainder := strings.TrimPrefix(withoutScheme[slashIdx:], "/")
	parts := strings.SplitN(remainder, "/", 2)
	if len(parts) == 2 {
		return endpoint, parts[0], parts[1], tlsEnabled
	}
	return endpoint, remainder, "", tlsEnabled
}

func (m Model) buildMethodSection(req *postman.Request) []string {
	var lines []string
	lines = append(lines, requestStyle.Render("Method:"))
	lines = append(lines, "  "+req.Method)
	lines = append(lines, "")
	return lines
}

func (m Model) buildURLSection(req *postman.Request, variables []postman.VariableSource) []string {
	var lines []string

	lines = append(lines, requestStyle.Render("URL:"))
	url := req.URL.Raw
	if url == "" && len(req.URL.Host) > 0 {
		url = "https://" + strings.Join(req.URL.Host, ".")
		if len(req.URL.Path) > 0 {
			url += "/" + strings.Join(req.URL.Path, "/")
		}
	}
	lines = append(lines, "  "+url)

	resolvedURL := postman.ResolveVariables(url, variables)

	// Apply stored path params for this item
	var storedParams map[string]string
	if m.currentInfoItem != nil && m.collection != nil {
		itemID := m.requestItemID(m.breadcrumb, m.currentInfoItem.Name)
		storedParams = m.requestPathParams[itemID]
		for name, val := range storedParams {
			if val != "" {
				resolvedVal := postman.ResolveVariables(val, variables)
				resolvedURL = strings.ReplaceAll(resolvedURL, ":"+name, resolvedVal)
			}
		}
	}
	resolvedURL = postman.ResolveVariables(resolvedURL, variables)

	if url != resolvedURL {
		resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
		lines = append(lines, "  → "+resolvedStyle.Render(resolvedURL))
	}
	lines = append(lines, "")

	// Path parameters section
	paramNames := postman.ExtractPathParams(req.URL)
	if len(paramNames) > 0 {
		lines = append(lines, requestStyle.Render("Path Parameters:"))
		dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
		for _, name := range paramNames {
			val := storedParams[name]
			if val == "" {
				lines = append(lines, fmt.Sprintf("  :%s  %s", name, dimStyle.Render("(not set)")))
			} else {
				resolvedVal := postman.ResolveVariables(val, variables)
				if val != resolvedVal {
					lines = append(lines, fmt.Sprintf("  :%s = %s  → %s", name, val, resolvedStyle.Render(resolvedVal)))
				} else {
					lines = append(lines, fmt.Sprintf("  :%s = %s", name, resolvedStyle.Render(val)))
				}
			}
		}
		lines = append(lines, "")
	}

	return lines
}

func (m Model) buildHeadersSection(req *postman.Request, variables []postman.VariableSource) []string {
	return buildResolvedHeaderLines("Headers:", req.Header, variables)
}

// buildResolvedHeaderLines lists headers under title, each followed by its
// resolved value when variables change it.
func buildResolvedHeaderLines(title string, headers []postman.Header, variables []postman.VariableSource) []string {
	var lines []string

	if len(headers) > 0 {
		lines = append(lines, requestStyle.Render(title))
		for _, header := range headers {
			originalValue := header.Value
			resolvedValue := postman.ResolveVariables(originalValue, variables)

			lines = append(lines, fmt.Sprintf("  %s: %s", header.Key, originalValue))
			if originalValue != resolvedValue {
				resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
				lines = append(lines, "    → "+resolvedStyle.Render(resolvedValue))
			}
		}
		lines = append(lines, "")
	}

	return lines
}

func (m Model) buildBodySection(req *postman.Request, variables []postman.VariableSource) []string {
	var lines []string

	if req.Body != nil && req.Body.Raw != "" {
		lines = append(lines, requestStyle.Render("Body:"))
		lines = append(lines, fmt.Sprintf("  Mode: %s", req.Body.Mode))

		originalBody := req.Body.Raw
		resolvedBody := postman.ResolveVariables(originalBody, variables)

		if originalBody != resolvedBody {
			lines = append(lines, "")
			lines = append(lines, folderStyle.Render("  Template:"))
			lines = append(lines, m.formatBodyLines(originalBody, 5)...)

			lines = append(lines, "")
			resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
			lines = append(lines, resolvedStyle.Render("  Resolved:"))
			lines = append(lines, m.formatBodyLines(resolvedBody, 5)...)
		} else {
			bodyLines := strings.Split(req.Body.Raw, "\n")
			for _, line := range bodyLines {
				lines = append(lines, "  "+line)
			}
		}
		lines = append(lines, "")
	}

	return lines
}

// buildBashInfoSection shows where a bash script runs, the environment its
// headers export and the whole script, each with its resolved form.
func (m Model) buildBashInfoSection(req *postman.Request) []string {
	variables := m.variablesAt(m.breadcrumb)
	resolvedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))

	lines := []string{requestStyle.Render("Working Directory:")}
	workingDir := strings.TrimPrefix(req.URL.Raw, postman.SchemeBash)
	if workingDir == "" {
		lines = append(lines, "  "+subtleStyle.Render(bashDefaultWorkingDirLabel))
	} else {
		lines = append(lines, "  "+workingDir)
		if resolved := postman.ResolveVariables(workingDir, variables); resolved != workingDir {
			lines = append(lines, "  → "+resolvedStyle.Render(resolved))
		}
	}
	lines = append(lines, "")

	lines = append(lines, buildResolvedHeaderLines("Environment:", req.Header, variables)...)

	lines = append(lines, requestStyle.Render("Script:"))
	if req.Body == nil || req.Body.Raw == "" {
		return append(lines, "  "+subtleStyle.Render(bashEmptyScriptLabel), "")
	}
	script := req.Body.Raw
	resolvedScript := postman.ResolveVariables(script, variables)
	if script == resolvedScript {
		return append(append(lines, indentLines(script, "  ")...), "")
	}
	lines = append(lines, folderStyle.Render("  Template:"))
	lines = append(lines, indentLines(script, "    ")...)
	lines = append(lines, "")
	lines = append(lines, resolvedStyle.Render("  Resolved:"))
	lines = append(lines, indentLines(resolvedScript, "    ")...)
	return append(lines, "")
}

func indentLines(text, indent string) []string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = indent + line
	}
	return lines
}

func (m Model) formatBodyLines(body string, maxLines int) []string {
	var lines []string
	bodyLines := strings.Split(body, "\n")
	for i, line := range bodyLines {
		if i >= maxLines {
			lines = append(lines, "    ...")
			break
		}
		lines = append(lines, "    "+line)
	}
	return lines
}

func (m Model) buildScriptsSection() []string {
	var lines []string

	if len(m.currentInfoItem.Events) == 0 {
		return lines
	}

	for _, event := range m.currentInfoItem.Events {
		if event.Listen == "prerequest" && len(event.Script.Exec) > 0 {
			lines = append(lines, requestStyle.Render("Pre-Request Scripts:"))
			scriptCode := strings.Join(event.Script.Exec, "\n")
			scriptLines := strings.Split(scriptCode, "\n")
			for i, line := range scriptLines {
				lineNum := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(fmt.Sprintf("%3d", i+1))
				lines = append(lines, fmt.Sprintf("  %s │ %s", lineNum, line))
			}
			lines = append(lines, "")
		}
	}

	for _, event := range m.currentInfoItem.Events {
		if event.Listen == "test" && len(event.Script.Exec) > 0 {
			lines = append(lines, requestStyle.Render("Test Scripts:"))
			scriptCode := strings.Join(event.Script.Exec, "\n")
			scriptLines := strings.Split(scriptCode, "\n")
			for i, line := range scriptLines {
				lineNum := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(fmt.Sprintf("%3d", i+1))
				lines = append(lines, fmt.Sprintf("  %s │ %s", lineNum, line))
			}
			lines = append(lines, "")
		}
	}

	return lines
}

// buildDocumentationSection is the info item's Postman documentation (its
// description) wrapped to width, or nothing when it has none.
func (m Model) buildDocumentationSection(width int) []string {
	if strings.TrimSpace(m.currentInfoItem.Description) == "" {
		return nil
	}

	lines := []string{requestStyle.Render(documentationHeading)}
	wrapped := wrapLines(splitLines(m.currentInfoItem.Description), max(width-len(infoIndent), minPaneSize))
	for _, line := range wrapped {
		lines = append(lines, infoIndent+line)
	}
	return lines
}

func (m Model) renderJSONPopup(availableHeight int) string {
	if m.jsonContent == "" {
		return m.renderEmptyPopup("No JSON available", availableHeight)
	}

	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(popupBorderColor).
		Height(availableHeight).
		Width(m.width-4).
		Padding(1, 2).
		Render(m.jsonViewport.View())
}

func (m Model) renderJSONView() string {
	if m.jsonContent == "" {
		metrics := m.calculateLayout()
		return mainWindowStyle.
			Height(metrics.contentHeight).
			Width(m.width - 4).
			Render("No JSON content available")
	}

	return mainWindowStyle.
		Height(m.calculateLayout().contentHeight).
		Width(m.width - 4).
		Render(m.jsonViewport.View())
}
