// Shared file: keep in sync with LGTMFaster/internal/session/session_test.go.

package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jaforsgren/postOffice/internal/fsutil"
)

type appSession struct {
	Common
	Extra string `json:"extra,omitempty"`
}

func TestLoadMissingFileIsTheZeroSession(t *testing.T) {
	got, err := Load[appSession](filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.View != "" || got.Selections != nil || got.TopBarHidden || got.Extra != "" {
		t.Errorf("expected the zero session, got %+v", got)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	want := appSession{Common: Common{View: "list", TopBarHidden: true}, Extra: "kept"}
	want.Select("list", "item-7")

	if err := Save(path, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := Load[appSession](path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.View != want.View || got.Selection("list") != "item-7" || !got.TopBarHidden || got.Extra != "kept" {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestSaveWritesOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Save(path, appSession{}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != fsutil.PrivateFileMode {
		t.Errorf("expected mode %v, got %v", fsutil.PrivateFileMode, info.Mode().Perm())
	}
}

func TestSaveKeepsASymlinkALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles-session.json")
	link := filepath.Join(dir, FileName)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := Save(link, appSession{Common: Common{View: "board"}}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("expected %s to remain a symlink", link)
	}
	got, err := Load[appSession](target)
	if err != nil || got.View != "board" {
		t.Errorf("expected the target to hold the session, got %+v (%v)", got, err)
	}
}

func TestLoadRejectsACorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load[appSession](path); err == nil {
		t.Error("expected an error for a corrupt session file")
	}
}

func TestSelectionOfAnUnselectedViewIsEmpty(t *testing.T) {
	var common Common
	if got := common.Selection("list"); got != "" {
		t.Errorf("expected no selection, got %q", got)
	}
}
