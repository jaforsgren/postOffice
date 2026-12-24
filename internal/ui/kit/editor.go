// Kit file: keep in sync with LGTMFaster/internal/ui/kit/editor.go.

package kit

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	envVisual      = "VISUAL"
	envEditor      = "EDITOR"
	preferredVim   = "nvim"
	fallbackEditor = "vim"
)

// lookPath is exec.LookPath, replaced in tests.
var lookPath = exec.LookPath

// EditorBin is the editor command line to use: $VISUAL, then $EDITOR, then nvim when it is
// installed, else vim.
func EditorBin() string {
	if editor := os.Getenv(envVisual); editor != "" {
		return editor
	}
	if editor := os.Getenv(envEditor); editor != "" {
		return editor
	}
	if _, err := lookPath(preferredVim); err == nil {
		return preferredVim
	}
	return fallbackEditor
}

// EditorCommand opens path in EditorBin. An editor configured with arguments, like
// "code --wait", keeps them.
func EditorCommand(path string) *exec.Cmd {
	fields := strings.Fields(EditorBin())
	return exec.Command(fields[0], append(fields[1:], path)...)
}

// OpenInEditor suspends the program, opens path in the editor and reports through done once the
// editor exits.
func OpenInEditor(path string, done func(error) tea.Msg) tea.Cmd {
	return tea.ExecProcess(EditorCommand(path), done)
}

// EditResult is the text the editor left behind; Changed is false when the user quit without
// changing it. An editor that exits with an error (vim's :cq) sets Err.
type EditResult struct {
	Content string
	Changed bool
	Err     error
}

// EditTempFile writes content to a temp file named after pattern (as in os.CreateTemp), opens it
// in the editor and, once the editor exits, removes it and reports what it held through done.
func EditTempFile(pattern, content string, done func(EditResult) tea.Msg) tea.Cmd {
	path, err := writeTempFile(pattern, content)
	if err != nil {
		return func() tea.Msg { return done(EditResult{Err: err}) }
	}
	return OpenInEditor(path, func(editorErr error) tea.Msg {
		return done(readEditedFile(path, content, editorErr))
	})
}

// EditText is EditTempFile for a program without a TUI: the editor runs attached to this
// terminal, and EditText returns once it exits.
func EditText(pattern, content string) (EditResult, error) {
	path, err := writeTempFile(pattern, content)
	if err != nil {
		return EditResult{}, err
	}
	cmd := EditorCommand(path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	result := readEditedFile(path, content, cmd.Run())
	return result, result.Err
}

func writeTempFile(pattern, content string) (string, error) {
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	_, err = file.WriteString(content)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(file.Name())
		return "", fmt.Errorf("write temp file %s: %w", file.Name(), err)
	}
	return file.Name(), nil
}

// readEditedFile reads and removes the temp file the editor exited from.
func readEditedFile(path, original string, editorErr error) EditResult {
	defer func() { _ = os.Remove(path) }()
	if editorErr != nil {
		return EditResult{Err: fmt.Errorf("editor exited with an error, nothing was saved: %w", editorErr)}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return EditResult{Err: fmt.Errorf("read edited file %s: %w", path, err)}
	}
	return EditResult{Content: string(data), Changed: string(data) != original}
}
