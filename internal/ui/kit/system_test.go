package kit

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestOpenURLCommand(t *testing.T) {
	tests := map[string][]string{
		goosDarwin:  {"open", "https://x"},
		goosWindows: {"rundll32", "url.dll,FileProtocolHandler", "https://x"},
		"linux":     {"xdg-open", "https://x"},
		"freebsd":   {"xdg-open", "https://x"},
	}
	for goos, want := range tests {
		if got := openURLCommand(goos, "https://x").Args; !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", goos, got, want)
		}
	}
}

func TestRevealCommand(t *testing.T) {
	file := filepath.Join("repo", "main.go")
	tests := []struct {
		goos  string
		path  string
		isDir bool
		want  []string
	}{
		{goosDarwin, "repo", true, []string{"open", "repo"}},
		{goosDarwin, file, false, []string{"open", "-R", file}},
		{goosWindows, "repo", true, []string{"explorer", "repo"}},
		{goosWindows, file, false, []string{"explorer", "/select," + file}},
		{"linux", "repo", true, []string{"xdg-open", "repo"}},
		{"linux", file, false, []string{"xdg-open", "repo"}},
	}
	for _, tt := range tests {
		if got := revealCommand(tt.goos, tt.path, tt.isDir).Args; !slices.Equal(got, tt.want) {
			t.Errorf("%s %s: %v, want %v", tt.goos, tt.path, got, tt.want)
		}
	}
}

func TestRevealPath_FailsForAMissingPath(t *testing.T) {
	if err := RevealPath(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error")
	}
}
