package kit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func stubLookPath(t *testing.T, found bool) {
	t.Helper()
	previous := lookPath
	lookPath = func(file string) (string, error) {
		if found {
			return "/usr/bin/" + file, nil
		}
		return "", errors.New("not found")
	}
	t.Cleanup(func() { lookPath = previous })
}

func TestEditorBin_Chain(t *testing.T) {
	tests := []struct {
		name      string
		visual    string
		editor    string
		nvimFound bool
		want      string
	}{
		{"visual wins", "code --wait", "nano", true, "code --wait"},
		{"then editor", "", "nano", true, "nano"},
		{"then nvim", "", "", true, preferredVim},
		{"else vim", "", "", false, fallbackEditor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(envVisual, tt.visual)
			t.Setenv(envEditor, tt.editor)
			stubLookPath(t, tt.nvimFound)
			if got := EditorBin(); got != tt.want {
				t.Errorf("EditorBin() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEditorCommand_KeepsTheEditorsArguments(t *testing.T) {
	t.Setenv(envVisual, "code --wait")
	got := EditorCommand("/tmp/x.md").Args
	if want := []string{"code", "--wait", "/tmp/x.md"}; !slices.Equal(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
}

func TestReadEditedFile(t *testing.T) {
	path, err := writeTempFile("kit_*.md", "before")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("after"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := readEditedFile(path, "before", nil)
	if result.Err != nil || result.Content != "after" || !result.Changed {
		t.Errorf("result = %+v", result)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("the temp file was not removed")
	}
}

func TestReadEditedFile_UnchangedAndFailedEdits(t *testing.T) {
	path, err := writeTempFile("kit_*.md", "same")
	if err != nil {
		t.Fatal(err)
	}
	if result := readEditedFile(path, "same", nil); result.Changed || result.Content != "same" {
		t.Errorf("unchanged = %+v", result)
	}

	path, err = writeTempFile("kit_*.md", "x")
	if err != nil {
		t.Fatal(err)
	}
	if result := readEditedFile(path, "x", errors.New("exit status 1")); result.Err == nil {
		t.Error("an editor error was not reported")
	}
}

func TestEditText_RunsTheEditor(t *testing.T) {
	script := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf edited > \"$1\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envVisual, script)
	result, err := EditText("kit_*.md", "draft")
	if err != nil {
		t.Fatal(err)
	}
	if result.Content != "edited" || !result.Changed {
		t.Errorf("result = %+v", result)
	}
}

type editDoneMsg struct{ result EditResult }

func TestEditTempFile_ReportsAFailedWrite(t *testing.T) {
	cmd := EditTempFile(filepath.Join("missing-dir", "x_*.md"), "x", func(r EditResult) tea.Msg { return editDoneMsg{r} })
	msg, ok := cmd().(editDoneMsg)
	if !ok || msg.result.Err == nil {
		t.Fatalf("msg = %#v, want an error", msg)
	}
}
