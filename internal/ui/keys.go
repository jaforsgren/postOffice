package ui

// Shared keys: the same key means the same thing in every app (postOffice, cmdban, LGTMFaster).
// postOffice has no open-in-browser or auto-refresh key: ctrl+o is vim's jump back here (with
// ctrl+] jumping forward), the one documented exception to ctrl+o opening in the browser/OS.
const (
	keyQuit = "q"
	// keyInterrupt quits from every view, including text inputs and prompts.
	keyInterrupt      = "ctrl+c"
	keyBack           = "h"
	keyHelp           = "?"
	keyOpenEditor     = "ctrl+g"
	keyToggleTopBar   = "T"
	keyRefresh        = "r"
	keyToggleSidePane = "tab"
	keyFilter         = "/"
	keyNextMatch      = "n"
	keyPrevMatch      = "N"
	keyYank           = "y"
	keyTop            = "g"
	keyBottom         = "G"
	keyHalfPageUp     = "ctrl+u"
	keyHalfPageDown   = "ctrl+d"
	keyCommandMode    = ":"
)

// postOffice's own keys used by several views.
const (
	keyEnter         = "enter"
	keySpace         = " "
	keyEsc           = "esc"
	keyLeft          = "left"
	keyBackspace     = "backspace"
	keyUp            = "up"
	keyUpVim         = "k"
	keyDown          = "down"
	keyDownVim       = "j"
	keyAdd           = "a"
	keyEdit          = "e"
	keyEditScripts   = "E"
	keyDelete        = "d"
	keyDuplicate     = "D"
	keyDiscardAll    = "D"
	keyFavorite      = "f"
	keyFavoritesOnly = "F"
	keyInfo          = "i"
	keyJSON          = "J"
	keyPasteCurl     = "ctrl+v"
	keyRunWorkflow   = "R"
	keySavedResponse = "H"
	// keySidePaneDown and keySidePaneUp scroll the side pane a split view shows beside its list.
	keySidePaneDown = "]"
	keySidePaneUp   = "["
	// keyOpenReadOnly opens a read-only report (request info and response, or a workflow run) in
	// the editor; keyOpenEditor edits the selected file and writes it back.
	keyOpenReadOnly = "o"
)

const spaceShortHelp = "space"

// topShortHelp is how the top and bottom keys are shown: gg jumps to the top, G to the bottom.
const topShortHelp = keyTop + keyTop + "/" + keyBottom

const halfPageShortHelp = keyHalfPageUp + "/" + keyHalfPageDown

const matchShortHelp = keyNextMatch + "/" + keyPrevMatch
