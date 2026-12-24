// Kit file: keep in sync with LGTMFaster/internal/ui/kit/searchfield.go.

package kit

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// A view's "/" field either searches (SearchField: the text stays, n/N jump between matches) or
// filters (ListFilter: rows that do not match are hidden).
const (
	searchFieldCharLimit = 200
	searchFieldLabel     = "Search: "
	searchMatchCountFmt  = " %d/%d"
	listFilterCharLimit  = 100
	listFilterLabel      = "Filter: "
	// ListFilterRows is the filter line and the blank row under it.
	ListFilterRows = 2
)

// FieldStyles colour the search and filter fields: the label, the kept query and its match count.
type FieldStyles struct {
	Label lipgloss.Style
	Query lipgloss.Style
	Muted lipgloss.Style
}

// SearchField is the vim-style "/" search of a text view: typed while active, kept afterwards so
// n/N can move between its matches.
type SearchField struct {
	styles FieldStyles
	input  textinput.Model
	active bool
}

func NewSearchField(styles FieldStyles, placeholder string) SearchField {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = placeholder
	input.CharLimit = searchFieldCharLimit
	return SearchField{styles: styles, input: input}
}

func (f *SearchField) Activate() {
	f.active = true
	f.input.Focus()
}

func (f *SearchField) Deactivate() {
	f.active = false
	f.input.Blur()
}

func (f *SearchField) Clear() {
	f.input.SetValue("")
	f.Deactivate()
}

func (f *SearchField) IsActive() bool {
	return f.active
}

func (f *SearchField) Query() string {
	return strings.TrimSpace(f.input.Value())
}

func (f *SearchField) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return cmd
}

// Matches reports a case-insensitive match of the query; an empty query matches nothing.
func (f *SearchField) Matches(text string) bool {
	query := f.Query()
	return query != "" && ContainsFold(text, query)
}

// View is the input while typing, else the kept query with the match position, else nothing.
func (f *SearchField) View(position, count int) string {
	if f.active {
		return f.styles.Label.Render(searchFieldLabel) + f.input.View()
	}
	query := f.Query()
	if query == "" {
		return ""
	}
	return f.styles.Label.Render(searchFieldLabel) + f.styles.Query.Render(query) +
		f.styles.Muted.Render(fmt.Sprintf(searchMatchCountFmt, position, count))
}

// ListFilter is the "/" filter of a list: rows whose fields do not contain the text are hidden.
type ListFilter struct {
	styles FieldStyles
	input  textinput.Model
	active bool
	text   string
}

func NewListFilter(styles FieldStyles, placeholder string) ListFilter {
	input := textinput.New()
	input.Placeholder = placeholder
	input.CharLimit = listFilterCharLimit
	return ListFilter{styles: styles, input: input}
}

func (f *ListFilter) Activate() {
	f.active = true
	f.input.SetValue(f.text)
	f.input.Focus()
}

func (f *ListFilter) Deactivate() {
	f.active = false
	f.input.Blur()
}

func (f *ListFilter) Clear() {
	f.text = ""
	f.input.SetValue("")
	f.Deactivate()
}

func (f *ListFilter) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	f.text = f.input.Value()
	return cmd
}

func (f *ListFilter) IsActive() bool {
	return f.active
}

func (f *ListFilter) Text() string {
	return f.text
}

// Matches reports whether any field contains the text, ignoring case; an empty filter matches
// everything.
func (f *ListFilter) Matches(fields ...string) bool {
	if f.text == "" {
		return true
	}
	for _, field := range fields {
		if ContainsFold(field, f.text) {
			return true
		}
	}
	return false
}

// View is the input while typing, else nothing.
func (f *ListFilter) View() string {
	if !f.active {
		return ""
	}
	return f.styles.Label.Render(listFilterLabel) + f.input.View()
}

// ContainsFold reports whether substr is in s, ignoring case.
func ContainsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
