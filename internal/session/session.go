// Shared file: keep in sync with LGTMFaster/internal/session/session.go.

// Package session stores where an app was when it quit, as session.json in its config directory,
// so the next start can resume there. Each app embeds Common in its own struct and keeps its
// app-specific fields beside it.
package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/jaforsgren/postOffice/internal/fsutil"
)

// FileName is the session file in each app's config directory.
const FileName = "session.json"

const jsonIndent = "  "

// Common is the part of the session every app shares. Restore it in this order: view, then
// selections, then the top bar.
type Common struct {
	View string `json:"view"`
	// Selections maps a view to the key of the item selected in it.
	Selections   map[string]string `json:"selections"`
	TopBarHidden bool              `json:"top_bar_hidden"`
}

// Select records key as the selection in view.
func (c *Common) Select(view, key string) {
	if c.Selections == nil {
		c.Selections = make(map[string]string)
	}
	c.Selections[view] = key
}

// Selection is the key selected in view, "" when none is.
func (c Common) Selection(view string) string {
	return c.Selections[view]
}

// Load reads the session at path. A missing file is no session yet: the zero T and no error.
func Load[T any](path string) (T, error) {
	var value T
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return value, nil
	}
	if err != nil {
		return value, fmt.Errorf("reading session %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("parsing session %s: %w", path, err)
	}
	return value, nil
}

// Save writes value to path atomically and owner-only, keeping a symlinked file a link.
func Save[T any](path string, value T) error {
	data, err := json.MarshalIndent(value, "", jsonIndent)
	if err != nil {
		return fmt.Errorf("encoding session %s: %w", path, err)
	}
	if err := fsutil.WriteFilePrivate(path, data); err != nil {
		return fmt.Errorf("saving session %s: %w", path, err)
	}
	return nil
}
