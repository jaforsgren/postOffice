package kit

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var testColorPresets = []ColorPreset{
	{Name: "blue", Color: "#6c9bd2"},
	{Name: "red", Color: "#c96a6a"},
}

func manyColorPresets(count int) []ColorPreset {
	presets := make([]ColorPreset, count)
	for i := range presets {
		presets[i] = ColorPreset{Name: fmt.Sprintf("preset%d", i), Color: "#000000"}
	}
	return presets
}

func TestSelectableColorPresetsCapsAtMax(t *testing.T) {
	if got := selectableColorPresets(manyColorPresets(MaxColorPresets + 2)); len(got) != MaxColorPresets {
		t.Errorf("len = %d, want %d", len(got), MaxColorPresets)
	}
	if got := selectableColorPresets(testColorPresets); len(got) != len(testColorPresets) {
		t.Errorf("len = %d, want all %d presets", len(got), len(testColorPresets))
	}
}

func TestColorChordShortHelp(t *testing.T) {
	want := "C " + ColorChordClearKey + "-" + strconv.Itoa(MaxColorPresets)
	if got := ColorChordShortHelp("C"); got != want {
		t.Errorf("ColorChordShortHelp() = %q, want %q", got, want)
	}
}

func TestColorChordPromptListsClearAndEveryPreset(t *testing.T) {
	prompt := ansi.Strip(ColorChordPrompt(testColorPresets, lipgloss.Color("#ffffff")))

	want := "Color: 0 clear  1 ◆ blue  2 ◆ red"
	if prompt != want {
		t.Errorf("prompt = %q, want %q", prompt, want)
	}
}

func TestColorChordPromptOmitsUnreachablePresets(t *testing.T) {
	presets := manyColorPresets(MaxColorPresets + 1)
	prompt := ansi.Strip(ColorChordPrompt(presets, lipgloss.Color("#ffffff")))

	if strings.Contains(prompt, presets[MaxColorPresets].Name) {
		t.Errorf("prompt %q lists a preset no digit reaches", prompt)
	}
}

func TestParseColorChord(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		want   string
		wantOK bool
	}{
		{"clear", ColorChordClearKey, NoColor, true},
		{"first preset", "1", "blue", true},
		{"last preset", "2", "red", true},
		{"digit past the presets", "3", NoColor, false},
		{"not a digit", "x", NoColor, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseColorChord(tt.key, testColorPresets)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ParseColorChord(%q) = (%q, %v), want (%q, %v)", tt.key, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestParseColorChordIgnoresUnreachablePresets(t *testing.T) {
	presets := manyColorPresets(MaxColorPresets + 1)
	if _, ok := ParseColorChord(strconv.Itoa(MaxColorPresets+1), presets); ok {
		t.Error("ParseColorChord() picked a preset past MaxColorPresets")
	}
}
