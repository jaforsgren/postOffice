// Kit file: keep in sync with LGTMFaster/internal/ui/kit/clipboard_test.go.

package kit

import "testing"

func TestCopiedMessage(t *testing.T) {
	if got := CopiedMessage("the link to #42"); got != "Copied the link to #42" {
		t.Errorf("CopiedMessage() = %q", got)
	}
}
