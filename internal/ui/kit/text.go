// Kit file: keep in sync with LGTMFaster/internal/ui/kit/text.go.

// Package kit holds the TUI building blocks LGTMFaster, cmdban and postOffice share. Each
// repository keeps a verbatim copy of this directory (make kit-diff), so it imports nothing from
// the app: colours come in through the Styles structs.
package kit

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

const (
	// TruncationMarker ends (or starts) text that was cut to fit.
	TruncationMarker = "..."
	// EmptyPlaceholder stands in for a missing value.
	EmptyPlaceholder = "-"

	hoursPerDay = 24
)

// TruncateEnd cuts s to maxWidth display columns, ending it with TruncationMarker when it was cut.
// ANSI styling in s is kept and not counted.
func TruncateEnd(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= maxWidth {
		return s
	}
	if maxWidth <= len(TruncationMarker) {
		return ansi.Truncate(s, maxWidth, "")
	}
	return ansi.Truncate(s, maxWidth, TruncationMarker)
}

// TruncateStart keeps the end of s, which for a path is the file name, cutting from the start
// instead. It also returns how many bytes of s were cut, so byte positions in s can be mapped onto
// the result. s must be plain text.
func TruncateStart(s string, maxWidth int) (string, int) {
	if ansi.StringWidth(s) <= maxWidth {
		return s, 0
	}
	if maxWidth <= len(TruncationMarker) {
		return "", len(s)
	}
	cut := 0
	for _, r := range s {
		if ansi.StringWidth(s[cut:]) <= maxWidth-len(TruncationMarker) {
			break
		}
		cut += len(string(r))
	}
	return TruncationMarker + s[cut:], cut
}

// PadToWidth pads s with spaces to exactly width display columns, cutting it when it is wider.
func PadToWidth(s string, width int) string {
	w := ansi.StringWidth(s)
	if w >= width {
		return ansi.Truncate(s, width, "")
	}
	return s + strings.Repeat(" ", width-w)
}

// ValueOrPlaceholder returns value, or EmptyPlaceholder when it is empty.
func ValueOrPlaceholder(value string) string {
	if value == "" {
		return EmptyPlaceholder
	}
	return value
}

// FormatAge describes how long ago t was, like "5 minutes ago".
func FormatAge(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return pluralAgo(int(d.Minutes()), "minute")
	case d < hoursPerDay*time.Hour:
		return pluralAgo(int(d.Hours()), "hour")
	default:
		return pluralAgo(int(d.Hours()/hoursPerDay), "day")
	}
}

// FormatOptionalAge is FormatAge, or EmptyPlaceholder for the zero time.
func FormatOptionalAge(t time.Time) string {
	if t.IsZero() {
		return EmptyPlaceholder
	}
	return FormatAge(t)
}

func pluralAgo(count int, unit string) string {
	if count == 1 {
		return fmt.Sprintf("1 %s ago", unit)
	}
	return fmt.Sprintf("%d %ss ago", count, unit)
}
