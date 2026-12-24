package history

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/jaforsgren/postOffice/internal/configdir"
	"github.com/jaforsgren/postOffice/internal/logger"
)

const (
	// MaxEntries caps the history; the oldest entries are dropped first.
	MaxEntries = 200
)

// Store keeps a chronological, size-capped request history.
// A Store with an empty path keeps history in memory only.
type Store struct {
	path    string
	entries []Entry
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

// DefaultPath returns the history file location in the config directory.
func DefaultPath() (string, error) {
	path, err := configdir.Path(configdir.History)
	if err != nil {
		logger.LogError("HistoryDefaultPath", configdir.History, err)
		return "", fmt.Errorf("locate the request history: %w", err)
	}
	return path, nil
}

// Load replaces the in-memory history with the persisted one. A missing file is not an error.
func (s *Store) Load() error {
	if s.path == "" {
		return nil
	}

	logger.Log("read %s", s.path)
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		logger.LogError("LoadHistory", s.path, err)
		return fmt.Errorf("read request history %s: %w", s.path, err)
	}

	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		logger.LogError("LoadHistory", s.path, err)
		return fmt.Errorf("parse request history %s: %w", s.path, err)
	}

	s.entries = trimToMax(entries)
	return nil
}

// Add appends entry, drops the oldest entries beyond MaxEntries and persists the result.
// The entry is kept in memory even when persisting fails.
func (s *Store) Add(entry Entry) error {
	s.entries = trimToMax(append(s.entries, entry))
	return s.save()
}

// Entries returns a copy of the history, newest first.
func (s *Store) Entries() []Entry {
	newestFirst := make([]Entry, len(s.entries))
	for i, entry := range s.entries {
		newestFirst[len(s.entries)-1-i] = entry
	}
	return newestFirst
}

// EntriesForItem returns the history of one request, newest first.
func (s *Store) EntriesForItem(itemID string) []Entry {
	matching := make([]Entry, 0, len(s.entries))
	for _, entry := range s.Entries() {
		if entry.ItemID == itemID {
			matching = append(matching, entry)
		}
	}
	return matching
}

// Remove deletes the newest entry recorded for the same request at the same time as
// entry and persists the result. It reports false when no such entry exists. Unlike Add,
// a failed write keeps the entry, so a deleted secret never silently returns on restart.
func (s *Store) Remove(entry Entry) (bool, error) {
	i := s.indexOf(entry)
	if i < 0 {
		return false, nil
	}
	previous := s.entries
	s.entries = slices.Delete(slices.Clone(previous), i, i+1)
	if err := s.restoreOnFailedSave(previous); err != nil {
		return false, err
	}
	return true, nil
}

// SetPinned pins or unpins the newest entry that is the Same as entry and
// persists the result. It reports false when no such entry exists. An
// unpinned entry may be dropped at once when the history is over MaxEntries.
func (s *Store) SetPinned(entry Entry, pinned bool) (bool, error) {
	i := s.indexOf(entry)
	if i < 0 {
		return false, nil
	}
	previous := s.entries
	s.entries = slices.Clone(previous)
	s.entries[i].Pinned = pinned
	s.entries = trimToMax(s.entries)
	if err := s.restoreOnFailedSave(previous); err != nil {
		return false, err
	}
	return true, nil
}

// ClearUnpinned deletes the entries that are the Same as one of targets,
// except pinned ones, persists the result and returns how many it deleted.
func (s *Store) ClearUnpinned(targets []Entry) (int, error) {
	previous := s.entries
	s.entries = slices.DeleteFunc(slices.Clone(previous), func(candidate Entry) bool {
		return !candidate.Pinned && slices.ContainsFunc(targets, candidate.Same)
	})
	removed := len(previous) - len(s.entries)
	if err := s.restoreOnFailedSave(previous); err != nil {
		return 0, err
	}
	return removed, nil
}

// restoreOnFailedSave persists the entries, putting previous back when that
// fails, so a change that didn't reach the file isn't shown as made.
func (s *Store) restoreOnFailedSave(previous []Entry) error {
	if err := s.save(); err != nil {
		s.entries = previous
		return err
	}
	return nil
}

// indexOf is the position of the newest entry that is the Same as entry, or -1.
func (s *Store) indexOf(entry Entry) int {
	for i := len(s.entries) - 1; i >= 0; i-- {
		if s.entries[i].Same(entry) {
			return i
		}
	}
	return -1
}

func (s *Store) Len() int {
	return len(s.entries)
}

func (s *Store) save() error {
	if s.path == "" {
		return nil
	}

	data, err := json.MarshalIndent(s.entries, "", "  ")
	if err != nil {
		logger.LogError("SaveHistory", s.path, err)
		return fmt.Errorf("encode request history: %w", err)
	}

	logger.Log("wrote %s", s.path)
	// Entries contain resolved secrets (auth headers, connection strings), hence owner-only.
	if err := configdir.WriteFile(s.path, data, configdir.FileMode); err != nil {
		logger.LogError("SaveHistory", s.path, err)
		return fmt.Errorf("write request history %s: %w", s.path, err)
	}
	return nil
}

// trimToMax drops the oldest unpinned entries beyond MaxEntries. Pinned
// entries are kept even when they alone exceed it.
func trimToMax(entries []Entry) []Entry {
	overflow := len(entries) - MaxEntries
	if overflow <= 0 {
		return entries
	}
	kept := make([]Entry, 0, MaxEntries)
	for _, entry := range entries {
		if overflow > 0 && !entry.Pinned {
			overflow--
			continue
		}
		kept = append(kept, entry)
	}
	return kept
}
