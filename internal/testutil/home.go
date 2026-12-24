// Package testutil holds helpers shared by test packages.
package testutil

import (
	"fmt"
	"os"
	"testing"

	"github.com/jaforsgren/postOffice/internal/configdir"
)

const isolatedHomePattern = "postoffice-test-home-*"

// RunWithIsolatedHome points HOME at a throwaway directory for the whole test
// binary and clears $POSTOFFICE_CONFIG_DIR, so no test can read or write the
// real ~/.postoffice config files (they may be symlinks into a dotfiles repo).
// Call it from TestMain:
//
//	func TestMain(m *testing.M) { os.Exit(testutil.RunWithIsolatedHome(m)) }
func RunWithIsolatedHome(m *testing.M) int {
	home, err := os.MkdirTemp("", isolatedHomePattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testutil: failed to create isolated HOME: %v\n", err)
		return 1
	}
	defer os.RemoveAll(home)

	if err := os.Setenv("HOME", home); err != nil {
		fmt.Fprintf(os.Stderr, "testutil: failed to set HOME: %v\n", err)
		return 1
	}
	if err := os.Unsetenv(configdir.EnvVar); err != nil {
		fmt.Fprintf(os.Stderr, "testutil: failed to clear %s: %v\n", configdir.EnvVar, err)
		return 1
	}
	return m.Run()
}
