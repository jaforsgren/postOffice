// Shared file: keep in sync with cmdban/internal/fsutil/atomic.go.

package fsutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	tempFilePrefix = "."
	tempFileSuffix = ".tmp"
	// PrivateFileMode is for secret-bearing and state files: owner read and write only.
	PrivateFileMode os.FileMode = 0o600
	// maxLinkHops bounds symlink resolution on a loop, like the kernel's own limit.
	maxLinkHops = 40
)

// ErrTooManyLinks is returned when a path's symlinks do not end in a file within maxLinkHops.
var ErrTooManyLinks = errors.New("too many levels of symbolic links")

// WriteFileAtomic replaces path with data so readers (auto-refresh, editors,
// sync tools) only ever see the old or the new content, never a partial
// write. The data goes to a hidden temp file in the same directory, is
// fsynced, then renamed over path; the directory is fsynced so the rename
// itself survives a crash. Symlinks are resolved first, also a dangling one,
// since renaming onto a symlink would replace the link rather than the file
// it points to. An existing file keeps its mode; perm applies to a new one.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	target, err := resolveLinks(path)
	if err != nil {
		return err
	}
	if info, err := os.Stat(target); err == nil {
		perm = info.Mode().Perm()
	}
	return replaceFile(target, data, perm)
}

// WriteFilePrivate is WriteFileAtomic for secret-bearing and state files: the
// file always ends up with PrivateFileMode, also when an older copy was
// readable by others.
func WriteFilePrivate(path string, data []byte) error {
	target, err := resolveLinks(path)
	if err != nil {
		return err
	}
	return replaceFile(target, data, PrivateFileMode)
}

// resolveLinks follows path through its symlinks to the file to replace,
// which need not exist yet.
func resolveLinks(path string) (string, error) {
	for range maxLinkHops {
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", fmt.Errorf("inspecting %s: %w", path, err)
		}
		if info.Mode()&fs.ModeSymlink == 0 {
			return path, nil
		}
		target, err := os.Readlink(path)
		if err != nil {
			return "", fmt.Errorf("reading link %s: %w", path, err)
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		path = target
	}
	return "", fmt.Errorf("%w: %s", ErrTooManyLinks, path)
}

func replaceFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, tempFilePrefix+filepath.Base(path)+".*"+tempFileSuffix)
	if err != nil {
		return fmt.Errorf("creating temp file for %s: %w", path, err)
	}
	tmpPath := tmp.Name()

	if err := writeAndSync(tmp, data, perm); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("writing temp file for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("closing temp file for %s: %w", path, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("replacing %s: %w", path, err)
	}
	return syncDir(dir)
}

func writeAndSync(f *os.File, data []byte, perm os.FileMode) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return err
	}
	return f.Sync()
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("opening directory %s for sync: %w", dir, err)
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("syncing directory %s: %w", dir, err)
	}
	return nil
}
