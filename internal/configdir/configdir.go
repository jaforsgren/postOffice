// Package configdir locates postOffice's config and state files in one directory (~/.postoffice,
// or $POSTOFFICE_CONFIG_DIR), moves the old ~/.postoffice_*.json files into it once, and writes
// files there without turning a symlinked file into a regular one.
package configdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jaforsgren/postOffice/internal/fsutil"
	"github.com/jaforsgren/postOffice/internal/logger"
)

// EnvVar overrides the config directory.
const EnvVar = "POSTOFFICE_CONFIG_DIR"

const (
	dirName = ".postoffice"
	// legacyPrefix is how the files were named directly in $HOME before the directory existed.
	legacyPrefix = ".postoffice_"
	dirMode      = 0o700
)

// The files in the config directory.
const (
	Collections    = "collections.json"
	Session        = "session.json"
	Favorites      = "favorites.json"
	Aliases        = "aliases.json"
	History        = "history.json"
	SavedResponses = "saved_responses.json"
	WorkflowRuns   = "workflow_runs.json"
)

var files = []string{Collections, Session, Favorites, Aliases, History, SavedResponses, WorkflowRuns}

// Dir is the config directory: $POSTOFFICE_CONFIG_DIR, else ~/.postoffice.
func Dir() (string, error) {
	if dir := os.Getenv(EnvVar); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve the home directory: %w", err)
	}
	return filepath.Join(home, dirName), nil
}

// Path is where the config file name lives.
func Path(name string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// Migrate moves the old ~/.postoffice_<name> files into ~/.postoffice once. A symlink is moved
// as a link (re-pointed when relative), never followed; a file whose new path already exists
// stays where it is. With $POSTOFFICE_CONFIG_DIR set nothing moves, so a test or scratch
// directory never takes the real files.
func Migrate() error {
	if os.Getenv(EnvVar) != "" {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve the home directory: %w", err)
	}
	dir := filepath.Join(home, dirName)
	var errs []error
	for _, name := range files {
		if err := migrateFile(filepath.Join(home, legacyPrefix+name), filepath.Join(dir, name), dir); err != nil {
			logger.LogError("MigrateConfig", name, err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func migrateFile(oldPath, newPath, dir string) error {
	info, err := os.Lstat(oldPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Lstat(newPath); err == nil {
		logger.Log("config: kept %s, %s already exists", oldPath, newPath)
		return nil
	}
	// MkdirAll follows a symlinked directory, so a linked ~/.postoffice is used as it is.
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		if err := os.Rename(oldPath, newPath); err != nil {
			return err
		}
		logger.Log("config: moved %s to %s", oldPath, newPath)
		return nil
	}
	return moveSymlink(oldPath, newPath)
}

// moveSymlink recreates the link at newPath pointing at the same target, then removes the old
// link. A relative target is made absolute so it still resolves from the new directory.
func moveSymlink(oldPath, newPath string) error {
	target, err := linkTarget(oldPath)
	if err != nil {
		return err
	}
	if err := os.Symlink(target, newPath); err != nil {
		return err
	}
	if err := os.Remove(oldPath); err != nil {
		return err
	}
	if _, err := os.Stat(newPath); err != nil {
		logger.Log("config: moved the link %s to %s; its target %s is missing", oldPath, newPath, target)
		return nil
	}
	logger.Log("config: moved the link %s to %s (-> %s)", oldPath, newPath, target)
	return nil
}

// linkTarget is the absolute path the symlink at path points at.
func linkTarget(path string) (string, error) {
	target, err := os.Readlink(path)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return target, nil
}

// WriteFile atomically replaces the file at path with data through fsutil.WriteFilePrivate:
// owner-only, and when path is a symlink the file it points at is replaced, so the link stays a
// link. The config directory is created when missing; any other directory must exist.
func WriteFile(path string, data []byte) error {
	configDir, err := Dir()
	if err == nil && filepath.Clean(filepath.Dir(path)) == filepath.Clean(configDir) {
		if err := EnsureDir(); err != nil {
			return err
		}
	}
	return fsutil.WriteFilePrivate(path, data)
}

// EnsureDir creates the config directory when it is missing. MkdirAll follows a symlinked
// directory, so a linked ~/.postoffice is used as it is.
func EnsureDir() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, dirMode)
}
