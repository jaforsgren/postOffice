// Kit file: keep in sync with LGTMFaster/internal/ui/kit/colorchord.go.

package kit

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// The colour chord: the app's colour prefix key, then a digit picks a preset by its position and
// ColorChordClearKey clears the colour.
const (
	ColorChordClearKey = "0"
	// ColorChordGlyph is the marker drawn in a preset's colour.
	ColorChordGlyph = "◆"
	// MaxColorPresets is how many presets the digit keys reach.
	MaxColorPresets = 6
	// NoColor is the preset name of an item without a colour.
	NoColor = ""

	firstColorPresetNumber = 1
	colorChordTitle        = "Color: "
	colorChordClearLabel   = " clear"
	colorChordSeparator    = "  "
)

// ColorPreset is a named colour an item can be coloured with; items store the name, so changing
// the preset's Color recolours them.
type ColorPreset struct {
	Name  string
	Color string
}

// selectableColorPresets returns the presets the digit keys reach, in key order.
func selectableColorPresets(presets []ColorPreset) []ColorPreset {
	return presets[:min(len(presets), MaxColorPresets)]
}

// ColorChordShortHelp is the chord's hint, such as "C 0-6".
func ColorChordShortHelp(prefixKey string) string {
	return fmt.Sprintf("%s %s-%d", prefixKey, ColorChordClearKey, MaxColorPresets)
}

// ColorChordPrompt lists each selectable preset with its key, so the chord's second key doesn't
// have to be memorised, each glyph drawn in its preset's colour. Every text fragment is styled on
// its own: a glyph's colour reset would otherwise drop the text after it back to the status
// line's colour.
func ColorChordPrompt(presets []ColorPreset, textColor lipgloss.TerminalColor) string {
	text := lipgloss.NewStyle().Foreground(textColor)
	parts := []string{text.Render(ColorChordClearKey + colorChordClearLabel)}
	for i, preset := range selectableColorPresets(presets) {
		glyph := lipgloss.NewStyle().Foreground(lipgloss.Color(preset.Color)).Render(ColorChordGlyph)
		parts = append(parts, text.Render(strconv.Itoa(firstColorPresetNumber+i)+" ")+glyph+text.Render(" "+preset.Name))
	}
	return text.Render(colorChordTitle) + strings.Join(parts, text.Render(colorChordSeparator))
}

// ParseColorChord maps the chord's second key to the name of the preset it picks, NoColor for
// ColorChordClearKey. It reports false for any other key, which then acts as an ordinary key.
func ParseColorChord(key string, presets []ColorPreset) (string, bool) {
	if key == ColorChordClearKey {
		return NoColor, true
	}
	selectable := selectableColorPresets(presets)
	number, err := strconv.Atoi(key)
	if err != nil || number < firstColorPresetNumber || number > len(selectable) {
		return NoColor, false
	}
	return selectable[number-firstColorPresetNumber].Name, true
}
