// Shared file: keep in sync with cmdban/internal/fsutil/atomic_test.go.

package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomicCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task.md")

	if err := WriteFileAtomic(path, []byte("hello"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading written file: %v", err)
	}
	if string(content) != "hello" {
		t.Errorf("expected %q, got %q", "hello", content)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0644 {
		t.Errorf("expected mode 0644, got %v", info.Mode().Perm())
	}
}

func TestWriteFileAtomicReplacesContentAndKeepsMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task.md")
	if err := os.WriteFile(path, []byte("old content that is longer"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := WriteFileAtomic(path, []byte("new"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "new" {
		t.Errorf("expected %q, got %q", "new", content)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected existing mode 0600 to be kept, got %v", info.Mode().Perm())
	}
}

func TestWriteFileAtomicLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "task.md")

	if err := WriteFileAtomic(path, []byte("x"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "task.md" {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Errorf("expected only task.md in dir, got %v", names)
	}
}

func TestWriteFileAtomicWritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.md")
	link := filepath.Join(dir, "link.md")
	if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := WriteFileAtomic(link, []byte("new"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected link.md to remain a symlink")
	}
	content, _ := os.ReadFile(target)
	if string(content) != "new" {
		t.Errorf("expected target to contain %q, got %q", "new", content)
	}
}

func TestWriteFileAtomicMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "task.md")

	if err := WriteFileAtomic(path, []byte("x"), 0644); err == nil {
		t.Error("expected an error when the directory does not exist")
	}
}

func TestWriteFileAtomicCreatesTheTargetOfADanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := WriteFileAtomic(link, []byte("new"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	assertSymlink(t, link)
	content, _ := os.ReadFile(target)
	if string(content) != "new" {
		t.Errorf("expected target to contain %q, got %q", "new", content)
	}
}

func TestWriteFileAtomicFollowsARelativeSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "dotfiles"), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "dotfiles", "config.yaml")
	if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config.yaml")
	if err := os.Symlink(filepath.Join("dotfiles", "config.yaml"), link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := WriteFileAtomic(link, []byte("new"), 0644); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	assertSymlink(t, link)
	content, _ := os.ReadFile(target)
	if string(content) != "new" {
		t.Errorf("expected target to contain %q, got %q", "new", content)
	}
}

func TestWriteFileAtomicRejectsASymlinkLoop(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")
	if err := os.Symlink(second, first); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	if err := os.Symlink(first, second); err != nil {
		t.Fatal(err)
	}

	if err := WriteFileAtomic(first, []byte("x"), 0644); !errors.Is(err, ErrTooManyLinks) {
		t.Errorf("expected ErrTooManyLinks, got %v", err)
	}
}

func TestWriteFilePrivateTightensAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pats.yaml")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := WriteFilePrivate(path, []byte("new")); err != nil {
		t.Fatalf("WriteFilePrivate failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "new" {
		t.Errorf("expected %q, got %q", "new", content)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != PrivateFileMode {
		t.Errorf("expected mode %v, got %v", PrivateFileMode, info.Mode().Perm())
	}
}

func TestWriteFilePrivateWritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	link := filepath.Join(dir, "link.json")
	if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := WriteFilePrivate(link, []byte("new")); err != nil {
		t.Fatalf("WriteFilePrivate failed: %v", err)
	}

	assertSymlink(t, link)
	info, _ := os.Stat(target)
	if info.Mode().Perm() != PrivateFileMode {
		t.Errorf("expected target mode %v, got %v", PrivateFileMode, info.Mode().Perm())
	}
}

func assertSymlink(t *testing.T, path string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("expected %s to remain a symlink", path)
	}
}
