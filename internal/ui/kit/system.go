// Kit file: keep in sync with LGTMFaster/internal/ui/kit/system.go.

package kit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	goosDarwin  = "darwin"
	goosWindows = "windows"
)

// OpenURL hands a URL or file to the system's default application without waiting for it. It is
// a variable so tests can replace it; otherwise every test of an "open" key launches a browser.
var OpenURL = func(target string) error {
	return startCommand(openURLCommand(runtime.GOOS, target), target)
}

// RevealPath shows path in the system's file manager: a folder is opened, a file is selected in
// its folder (on Linux its folder is opened, since there is no common "select" command). It is a
// variable so tests can replace it.
var RevealPath = func(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("reveal %s: %w", path, err)
	}
	return startCommand(revealCommand(runtime.GOOS, path, info.IsDir()), path)
}

func openURLCommand(goos, target string) *exec.Cmd {
	switch goos {
	case goosDarwin:
		return exec.Command("open", target)
	case goosWindows:
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		return exec.Command("xdg-open", target)
	}
}

func revealCommand(goos, path string, isDir bool) *exec.Cmd {
	switch {
	case goos == goosDarwin && isDir:
		return exec.Command("open", path)
	case goos == goosDarwin:
		return exec.Command("open", "-R", path)
	case goos == goosWindows && isDir:
		return exec.Command("explorer", path)
	case goos == goosWindows:
		return exec.Command("explorer", "/select,"+path)
	case isDir:
		return exec.Command("xdg-open", path)
	default:
		return exec.Command("xdg-open", filepath.Dir(path))
	}
}

func startCommand(cmd *exec.Cmd, target string) error {
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open %s with %s: %w", target, cmd.Args[0], err)
	}
	// Reap the process once the application has been handed the target.
	go func() { _ = cmd.Wait() }()
	return nil
}
