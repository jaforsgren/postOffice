package ui

import (
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/testutil"
	"github.com/jaforsgren/postOffice/internal/ui/kit"
)

func TestMain(m *testing.M) {
	// Commands returned by Update are run by the tests; the status clearing tick would block them.
	scheduleStatusClear = func(int) tea.Cmd { return nil }
	kit.CopyToClipboard = func(string) error { return nil }
	os.Exit(testutil.RunWithIsolatedHome(m))
}
