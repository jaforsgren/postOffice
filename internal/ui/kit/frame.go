// Kit file: keep in sync with LGTMFaster/internal/ui/kit/frame.go.

package kit

import "github.com/charmbracelet/lipgloss"

// A pane is content framed by a rounded border and padding. Sizes passed around are inner sizes,
// what the content may fill; OuterSize adds the frame back.
const (
	PaneBorderSize        = 2
	PaneVerticalPadding   = 1
	PaneHorizontalPadding = 2
	MinPaneSize           = 1
)

// InnerSize is what is left of outer once the border and padding on both sides are taken.
func InnerSize(outer, padding int) int {
	return max(outer-PaneBorderSize-2*padding, MinPaneSize)
}

// OuterSize is inner with the border and padding on both sides.
func OuterSize(inner, padding int) int {
	return inner + PaneBorderSize + 2*padding
}

// PaneContentSize is the room left for content in a pane of outerWidth x outerHeight.
func PaneContentSize(outerWidth, outerHeight int) (int, int) {
	return InnerSize(outerWidth, PaneHorizontalPadding), InnerSize(outerHeight, PaneVerticalPadding)
}

// RenderPane frames content laid out for innerWidth x innerHeight. Content is cut to that size
// first, so long lines are truncated rather than wrapped and the pane never outgrows its layout.
func RenderPane(content string, innerWidth, innerHeight int, borderColor lipgloss.TerminalColor) string {
	return RenderPaddedPane(content, innerWidth, innerHeight, PaneVerticalPadding, borderColor)
}

// RenderPaddedPane is RenderPane with its own vertical padding, for panes collapsed to one line.
func RenderPaddedPane(content string, innerWidth, innerHeight, verticalPadding int, borderColor lipgloss.TerminalColor) string {
	inner := lipgloss.NewStyle().MaxWidth(innerWidth).MaxHeight(innerHeight).Render(content)
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(verticalPadding, PaneHorizontalPadding).
		Width(innerWidth + 2*PaneHorizontalPadding).
		Height(innerHeight + 2*verticalPadding).
		Render(inner)
}
