package kit

import (
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestTruncateEnd(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		maxWidth int
		want     string
	}{
		{"fits", "short", 10, "short"},
		{"cut with marker", "a long title", 8, "a lon..."},
		{"too narrow for the marker", "abcdef", 2, "ab"},
		{"no room", "abc", 0, ""},
		{"wide runes", "日本語テキスト", 7, "日本..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TruncateEnd(tt.in, tt.maxWidth); got != tt.want {
				t.Errorf("TruncateEnd(%q, %d) = %q, want %q", tt.in, tt.maxWidth, got, tt.want)
			}
		})
	}
}

func TestTruncateEnd_KeepsStylingAndIgnoresItsWidth(t *testing.T) {
	styled := lipgloss.NewStyle().Bold(true).Render("hello world")
	got := TruncateEnd(styled, 8)
	if ansi.StringWidth(got) != 8 {
		t.Errorf("width = %d, want 8", ansi.StringWidth(got))
	}
	if ansi.Strip(got) != "hello..." {
		t.Errorf("text = %q, want %q", ansi.Strip(got), "hello...")
	}
}

func TestTruncateStart_KeepsTheEndAndReportsTheCut(t *testing.T) {
	got, cut := TruncateStart("src/very/long/path/file.go", 14)
	if got != "...ath/file.go" {
		t.Errorf("got %q", got)
	}
	if want := len("src/very/long/p"); cut != want {
		t.Errorf("cut = %d, want %d", cut, want)
	}

	if got, cut := TruncateStart("file.go", 20); got != "file.go" || cut != 0 {
		t.Errorf("fitting path changed: %q, %d", got, cut)
	}
	if got, cut := TruncateStart("file.go", 2); got != "" || cut != len("file.go") {
		t.Errorf("too narrow: %q, %d", got, cut)
	}
}

func TestPadToWidth(t *testing.T) {
	if got := PadToWidth("ab", 4); got != "ab  " {
		t.Errorf("pad = %q", got)
	}
	if got := PadToWidth("abcdef", 3); got != "abc" {
		t.Errorf("cut = %q", got)
	}
	if got := PadToWidth("日本", 5); ansi.StringWidth(got) != 5 {
		t.Errorf("wide runes padded to %d columns", ansi.StringWidth(got))
	}
}

func TestValueOrPlaceholder(t *testing.T) {
	if got := ValueOrPlaceholder(""); got != EmptyPlaceholder {
		t.Errorf("empty = %q", got)
	}
	if got := ValueOrPlaceholder("x"); got != "x" {
		t.Errorf("value = %q", got)
	}
}

func TestFormatAge(t *testing.T) {
	now := time.Now()
	tests := map[time.Duration]string{
		10 * time.Second: "just now",
		time.Minute:      "1 minute ago",
		5 * time.Minute:  "5 minutes ago",
		time.Hour:        "1 hour ago",
		3 * time.Hour:    "3 hours ago",
		24 * time.Hour:   "1 day ago",
		72 * time.Hour:   "3 days ago",
	}
	for ago, want := range tests {
		if got := FormatAge(now.Add(-ago - time.Second)); got != want {
			t.Errorf("FormatAge(-%s) = %q, want %q", ago, got, want)
		}
	}
	if got := FormatAge(now); got != "just now" {
		t.Errorf("now = %q", got)
	}
}

func TestFormatOptionalAge(t *testing.T) {
	if got := FormatOptionalAge(time.Time{}); got != EmptyPlaceholder {
		t.Errorf("zero = %q", got)
	}
	if got := FormatOptionalAge(time.Now()); got != "just now" {
		t.Errorf("now = %q", got)
	}
}
