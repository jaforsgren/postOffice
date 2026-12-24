// Kit file: keep in sync with LGTMFaster/internal/ui/kit/picker.go.

package kit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

// PickerAction is what a key press in a picker asks the app to do.
type PickerAction int

const (
	PickerActionNone PickerAction = iota
	PickerActionPick
	PickerActionCancel
)

const (
	pickerPrompt   = "> "
	pickerHelp     = "↑/↓ ctrl+n/p: move | enter: open | esc: close"
	pickerCountFmt = "%d/%d"
	pickerMaxWidth = 160
	// PickerWidthPercent is the share of the screen the picker takes, up to pickerMaxWidth.
	PickerWidthPercent = 80
	pickerMaxRows      = 12
	pickerCharLimit    = 200
	// pickerChromeRows is the box's border and padding, title, prompt, divider, blank and help.
	pickerChromeRows = 9
	// pickerBoxInset is the box's border and horizontal padding.
	pickerBoxInset         = 6
	pickerBoxPaddingRows   = 1
	pickerBoxPaddingCols   = 2
	pickerDetailSeparation = 1
)

// PickerStyles colour the picker; Box is the modal's style, which gets its border and padding
// from the picker.
type PickerStyles struct {
	Box         lipgloss.Style
	Title       lipgloss.Style
	Row         lipgloss.Style
	SelectedRow lipgloss.Style
	Match       lipgloss.Style
	Muted       lipgloss.Style
	Divider     lipgloss.Style
}

// PickerConfig describes the items: Label is what the query fuzzy-matches and the row shows, cut
// from the start when long (it keeps a path's file name); Detail, when set, is rendered in a
// right-hand column DetailWidth wide.
type PickerConfig[T any] struct {
	Title       string
	NoMatch     string
	Label       func(T) string
	Detail      func(T) string
	DetailWidth int
}

type pickerResult struct {
	index   int
	matched []int
}

// Picker is a centred modal that fuzzy-finds one of its items, like telescope's find_files.
type Picker[T any] struct {
	config  PickerConfig[T]
	styles  PickerStyles
	items   []T
	results []pickerResult
	input   textinput.Model
	cursor  ListCursor
	active  bool
	width   int
	height  int
}

func NewPicker[T any](styles PickerStyles, config PickerConfig[T]) *Picker[T] {
	input := textinput.New()
	input.Prompt = pickerPrompt
	input.CharLimit = pickerCharLimit
	return &Picker[T]{config: config, styles: styles, input: input, cursor: NewListCursor()}
}

// SetSize sets the area the picker is centred in.
func (p *Picker[T]) SetSize(width, height int) {
	p.width = width
	p.height = height
	p.input.Width = max(p.boxWidth()-len(pickerPrompt)-pickerBoxInset, MinPaneSize)
	p.cursor.SetVisibleRows(p.resultRows())
}

func (p *Picker[T]) boxWidth() int {
	return max(min(p.width*PickerWidthPercent/percentScale, pickerMaxWidth), MinPaneSize)
}

func (p *Picker[T]) resultRows() int {
	return max(min(p.height-pickerChromeRows, pickerMaxRows), MinPaneSize)
}

// Activate lists items with the one at selected selected and an empty query.
func (p *Picker[T]) Activate(items []T, selected int) {
	p.items = items
	p.input.SetValue("")
	p.input.Focus()
	p.active = true
	p.rebuild()
	p.cursor.SetIndex(selected, len(p.results))
}

func (p *Picker[T]) Deactivate() {
	p.active = false
	p.input.Blur()
}

func (p *Picker[T]) IsActive() bool {
	return p.active
}

// Selected is the selected item and its index in the items, false when nothing matches.
func (p *Picker[T]) Selected() (T, int, bool) {
	var none T
	index := p.cursor.Index()
	if index < 0 || index >= len(p.results) {
		return none, 0, false
	}
	itemIndex := p.results[index].index
	return p.items[itemIndex], itemIndex, true
}

func (p *Picker[T]) HandleKey(msg tea.KeyMsg) (PickerAction, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if _, _, ok := p.Selected(); !ok {
			return PickerActionNone, nil
		}
		return PickerActionPick, nil
	case "esc":
		return PickerActionCancel, nil
	case "down", "ctrl+n", "ctrl+j":
		p.cursor.MoveDown(len(p.results))
		return PickerActionNone, nil
	case "up", "ctrl+p", "ctrl+k":
		p.cursor.MoveUp()
		return PickerActionNone, nil
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	p.rebuild()
	p.cursor.Reset()
	return PickerActionNone, cmd
}

// rebuild lists every item in order without a query, else the fuzzy matches, best first.
func (p *Picker[T]) rebuild() {
	query := strings.TrimSpace(p.input.Value())
	p.results = p.results[:0]
	if query == "" {
		for i := range p.items {
			p.results = append(p.results, pickerResult{index: i})
		}
	} else {
		labels := make([]string, len(p.items))
		for i, item := range p.items {
			labels[i] = p.config.Label(item)
		}
		for _, match := range fuzzy.Find(query, labels) {
			p.results = append(p.results, pickerResult{index: match.Index, matched: match.MatchedIndexes})
		}
	}
	p.cursor.Clamp(len(p.results))
}

func (p *Picker[T]) View() string {
	if !p.active {
		return ""
	}
	innerWidth := p.boxWidth() - pickerBoxInset

	var b strings.Builder
	count := p.styles.Muted.Render(fmt.Sprintf(pickerCountFmt, len(p.results), len(p.items)))
	title := p.styles.Title.Render(p.config.Title)
	b.WriteString(title + strings.Repeat(" ", max(innerWidth-lipgloss.Width(title)-lipgloss.Width(count), 1)) + count)
	b.WriteString("\n")
	b.WriteString(p.input.View())
	b.WriteString("\n")
	b.WriteString(p.styles.Divider.Render(strings.Repeat(ListDividerGlyph, innerWidth)))
	b.WriteString("\n")

	rows := make([]string, p.resultRows())
	if len(p.results) == 0 {
		rows[0] = p.styles.Muted.Render(p.config.NoMatch)
	}
	start, end := p.cursor.VisibleRange(len(p.results))
	for i := start; i < end; i++ {
		rows[i-start] = p.renderResult(p.results[i], i == p.cursor.Index(), innerWidth)
	}
	b.WriteString(strings.Join(rows, "\n"))
	b.WriteString("\n\n")
	b.WriteString(p.styles.Muted.Render(TruncateEnd(pickerHelp, innerWidth)))

	// lipgloss widths leave out the border, so the box is boxWidth wide with it.
	box := p.styles.Box.
		Border(lipgloss.RoundedBorder()).
		Padding(pickerBoxPaddingRows, pickerBoxPaddingCols).
		Width(p.boxWidth() - PaneBorderSize).
		Render(b.String())
	return lipgloss.Place(p.width, p.height, lipgloss.Center, lipgloss.Center, box)
}

func (p *Picker[T]) renderResult(result pickerResult, selected bool, width int) string {
	marker, style := UnselectedRowMarker, p.styles.Row
	if selected {
		marker, style = SelectedRowMarker, p.styles.SelectedRow
	}
	item := p.items[result.index]
	labelWidth := max(width-len(marker), MinPaneSize)
	detail := ""
	if p.config.Detail != nil {
		labelWidth = max(labelWidth-p.config.DetailWidth-pickerDetailSeparation, MinPaneSize)
		detail = strings.Repeat(" ", pickerDetailSeparation) + p.config.Detail(item)
	}
	shown, cut := TruncateStart(p.config.Label(item), labelWidth)
	label := p.highlightMatches(shown, shiftMatches(result.matched, cut), style)
	padding := strings.Repeat(" ", max(labelWidth-lipgloss.Width(label), 0))
	return style.Render(marker) + label + padding + detail
}

// shiftMatches maps matched byte positions of a label onto the label with its first cut bytes
// replaced by the truncation marker, dropping the ones that were cut.
func shiftMatches(matched []int, cut int) []int {
	if cut == 0 {
		return matched
	}
	shifted := make([]int, 0, len(matched))
	for _, position := range matched {
		if position >= cut {
			shifted = append(shifted, position-cut+len(TruncationMarker))
		}
	}
	return shifted
}

// highlightMatches styles the matched characters of s; positions are byte offsets, as fuzzy
// reports them.
func (p *Picker[T]) highlightMatches(s string, matched []int, style lipgloss.Style) string {
	if len(matched) == 0 {
		return style.Render(s)
	}
	var b strings.Builder
	for i, r := range s {
		if slices.Contains(matched, i) {
			b.WriteString(p.styles.Match.Render(string(r)))
		} else {
			b.WriteString(style.Render(string(r)))
		}
	}
	return b.String()
}
