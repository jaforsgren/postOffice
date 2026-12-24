package configdir

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/jaforsgren/postOffice/internal/fsutil"
)

const content = `{"collection_paths":[]}`

// tempHome points HOME at an empty directory and clears the config dir override.
func tempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(EnvVar, "")
	return home
}

func legacyPath(home, name string) string { return filepath.Join(home, legacyPrefix+name) }

func newPath(home, name string) string { return filepath.Join(home, dirName, name) }

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func assertSymlinkTo(t *testing.T, path, target string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("%s is not a symlink", path)
	}
	if got, err := os.Readlink(path); err != nil || got != target {
		t.Errorf("%s points at %q (%v), want %q", path, got, err, target)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s still exists (%v)", path, err)
	}
}

func TestMigrate_MovesRegularFiles(t *testing.T) {
	home := tempHome(t)
	writeFile(t, legacyPath(home, History), content)

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, newPath(home, History)); got != content {
		t.Errorf("moved history = %q", got)
	}
	assertMissing(t, legacyPath(home, History))
}

func TestMigrate_MovesAnAbsoluteSymlinkAsALink(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(t.TempDir(), "dotfiles", "collections.json")
	writeFile(t, target, content)
	if err := os.Symlink(target, legacyPath(home, Collections)); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, newPath(home, Collections), target)
	assertMissing(t, legacyPath(home, Collections))
	if got := readFile(t, target); got != content {
		t.Errorf("the target changed: %q", got)
	}
}

func TestMigrate_RepointsARelativeSymlink(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(home, "dotfiles", "session.json")
	writeFile(t, target, content)
	if err := os.Symlink(filepath.Join("dotfiles", "session.json"), legacyPath(home, Session)); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, newPath(home, Session), target)
	if got := readFile(t, newPath(home, Session)); got != content {
		t.Errorf("reading through the moved link = %q", got)
	}
}

func TestMigrate_MovesADanglingSymlinkAsItIs(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(t.TempDir(), "gone.json")
	if err := os.Symlink(target, legacyPath(home, Favorites)); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, newPath(home, Favorites), target)
	assertMissing(t, legacyPath(home, Favorites))
}

func TestMigrate_NeverOverwritesAnExistingFile(t *testing.T) {
	home := tempHome(t)
	writeFile(t, legacyPath(home, Aliases), "old")
	writeFile(t, newPath(home, Aliases), "new")

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, newPath(home, Aliases)); got != "new" {
		t.Errorf("the existing file was overwritten: %q", got)
	}
	if got := readFile(t, legacyPath(home, Aliases)); got != "old" {
		t.Errorf("the old file was lost: %q", got)
	}
}

func TestMigrate_UsesASymlinkedConfigDirectory(t *testing.T) {
	home := tempHome(t)
	realDir := filepath.Join(t.TempDir(), "postoffice")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, filepath.Join(home, dirName)); err != nil {
		t.Fatal(err)
	}
	writeFile(t, legacyPath(home, WorkflowRuns), content)

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, filepath.Join(home, dirName), realDir)
	if got := readFile(t, filepath.Join(realDir, WorkflowRuns)); got != content {
		t.Errorf("workflow runs in the linked directory = %q", got)
	}
}

func TestMigrate_LeavesFilesAloneWithTheOverride(t *testing.T) {
	home := tempHome(t)
	t.Setenv(EnvVar, t.TempDir())
	writeFile(t, legacyPath(home, SavedResponses), content)

	if err := Migrate(); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, legacyPath(home, SavedResponses)); got != content {
		t.Errorf("the old file moved despite %s: %q", EnvVar, got)
	}
}

func TestDir_HonoursTheOverride(t *testing.T) {
	tempHome(t)
	override := t.TempDir()
	t.Setenv(EnvVar, override)

	if dir, err := Dir(); err != nil || dir != override {
		t.Errorf("Dir() = %q, %v; want %q", dir, err, override)
	}
}

func TestWriteFile_KeepsASymlinkALink(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(t.TempDir(), "history.json")
	writeFile(t, target, "old")
	link := newPath(home, History)
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := WriteFile(link, []byte("new")); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, link, target)
	if got := readFile(t, target); got != "new" {
		t.Errorf("target content = %q, want the new content", got)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != fsutil.PrivateFileMode {
		t.Errorf("target mode = %v, want %v", info.Mode().Perm(), fsutil.PrivateFileMode)
	}
}

func TestWriteFile_CreatesTheTargetOfADanglingLink(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(t.TempDir(), "favorites.json")
	link := newPath(home, Favorites)
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := WriteFile(link, []byte(content)); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, link, target)
	if got := readFile(t, target); got != content {
		t.Errorf("target content = %q", got)
	}
}

func TestWriteFile_CreatesTheConfigDirectory(t *testing.T) {
	home := tempHome(t)
	path := newPath(home, Collections)

	if err := WriteFile(path, []byte(content)); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, path); got != content {
		t.Errorf("content = %q", got)
	}
}

func TestWriteFile_NeedsOtherDirectoriesToExist(t *testing.T) {
	tempHome(t)
	if err := WriteFile(filepath.Join(t.TempDir(), "missing", "file.json"), []byte(content)); err == nil {
		t.Error("expected writing into a missing directory outside the config directory to fail")
	}
}
