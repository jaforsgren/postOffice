package workflow

import (
	"os"
	"testing"

	"github.com/jaforsgren/postOffice/internal/testutil"
)

func TestMain(m *testing.M) { os.Exit(testutil.RunWithIsolatedHome(m)) }
