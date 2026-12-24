package ui

import (
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/postOffice/internal/testutil"
)

func TestMain(m *testing.M) {
	// Commands returned by Update are run by the tests; the status clearing tick would block them.
	scheduleStatusClear = func(int) tea.Cmd { return nil }
	os.Exit(testutil.RunWithIsolatedHome(m))
}
