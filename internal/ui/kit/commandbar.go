// Kit file: keep in sync with LGTMFaster/internal/ui/kit/commandbar.go.

package kit

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	commandPrefix       = ":"
	commandPlaceholder  = "Enter command..."
	commandCharLimit    = 256
	commandInputInset   = 10
	commandBarMinWidth  = 10
	commandBarPaddingLR = 2
)

// CommandBarStyles colour the command bar; Suggestion is the not yet typed rest of a completion.
type CommandBarStyles struct {
	Bar        lipgloss.Style
	Suggestion lipgloss.Style
}

// CommandBar is the vim-style ":" input, CommandBarHeight rows whether active or not.
type CommandBar struct {
	styles     CommandBarStyles
	textInput  textinput.Model
	width      int
	active     bool
	completion string
}

func NewCommandBar(styles CommandBarStyles) *CommandBar {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = commandPlaceholder
	ti.CharLimit = commandCharLimit
	return &CommandBar{styles: styles, textInput: ti}
}

func (b *CommandBar) SetWidth(width int) {
	b.width = width
	if width > commandBarMinWidth {
		b.textInput.Width = width - commandInputInset
	}
}

func (b *CommandBar) Activate() {
	b.active = true
	b.completion = ""
	b.textInput.Focus()
	b.textInput.SetValue(commandPrefix)
}

func (b *CommandBar) Deactivate() {
	b.active = false
	b.completion = ""
	b.textInput.Blur()
	b.textInput.SetValue("")
}

func (b *CommandBar) IsActive() bool {
	return b.active
}

// Value is the typed text with the command prefix.
func (b *CommandBar) Value() string {
	return b.textInput.Value()
}

// Input is the typed text without the command prefix.
func (b *CommandBar) Input() string {
	return strings.TrimPrefix(b.textInput.Value(), commandPrefix)
}

// SetInput replaces the typed text, keeping the cursor at its end.
func (b *CommandBar) SetInput(input string) {
	b.textInput.SetValue(commandPrefix + input)
	b.textInput.CursorEnd()
}

// SetCompletion sets the whole input the typed text completes to; the part still to type is shown
// faded after the input.
func (b *CommandBar) SetCompletion(completion string) {
	b.completion = completion
}

// AcceptCompletion replaces the input with the completion and reports whether there was one.
func (b *CommandBar) AcceptCompletion() bool {
	if b.completion == "" || b.completion == b.Input() {
		return false
	}
	b.SetInput(b.completion)
	b.completion = ""
	return true
}

func (b *CommandBar) remainingCompletion() string {
	input := b.Input()
	if !strings.HasPrefix(b.completion, input) {
		return ""
	}
	return b.completion[len(input):]
}

func (b *CommandBar) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	b.textInput, cmd = b.textInput.Update(msg)
	return cmd
}

func (b *CommandBar) View() string {
	bar := b.styles.Bar.Padding(0, commandBarPaddingLR).Width(b.width)
	if !b.active {
		return bar.Render("")
	}
	return bar.Render(b.textInput.View() + b.styles.Suggestion.Render(b.remainingCompletion()))
}
