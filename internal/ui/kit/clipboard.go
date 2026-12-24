// Kit file: keep in sync with LGTMFaster/internal/ui/kit/clipboard.go.

package kit

import "github.com/atotto/clipboard"

const copiedPrefix = "Copied "

// CopyToClipboard writes text to the system clipboard. It is a variable so tests can replace it;
// otherwise every test of a yank key overwrites the developer's clipboard.
var CopyToClipboard = clipboard.WriteAll

// CopiedMessage is the status text after copying what, the same in every app: "Copied <what>".
func CopiedMessage(what string) string {
	return copiedPrefix + what
}
