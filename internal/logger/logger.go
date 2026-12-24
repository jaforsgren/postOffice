// Package logger keeps the session log: the last ringCapacity entries in memory (shown by :logs)
// and, when Init is given a path, every entry appended to that file too.
package logger

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

type Level int

const (
	LevelInfo Level = iota
	LevelError
)

const ringCapacity = 1000

const logFileMode = 0o600

var levelNames = map[Level]string{
	LevelInfo:  "INFO",
	LevelError: "ERROR",
}

func (l Level) String() string {
	return levelNames[l]
}

type LogEntry struct {
	Timestamp time.Time
	Level     Level
	Message   string
}

type sessionLog struct {
	mu      sync.Mutex
	entries []LogEntry
	// oldest is the index of the oldest entry once the ring is full.
	oldest int
	file   *log.Logger
}

var (
	currentMu sync.Mutex
	current   *sessionLog
)

// Init starts the session log; a non-empty path also appends every entry to that file. Calling it
// again starts over with an empty log.
func Init(path string) error {
	next := &sessionLog{entries: make([]LogEntry, 0, ringCapacity)}
	if path != "" {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logFileMode)
		if err != nil {
			return fmt.Errorf("open log file %s: %w", path, err)
		}
		next.file = log.New(file, "", log.LstdFlags)
	}
	currentMu.Lock()
	current = next
	currentMu.Unlock()
	return nil
}

// EnsureInit starts an in-memory session log unless one is running.
func EnsureInit() {
	currentMu.Lock()
	defer currentMu.Unlock()
	if current == nil {
		current = &sessionLog{entries: make([]LogEntry, 0, ringCapacity)}
	}
}

func Log(format string, args ...any) {
	add(LevelInfo, fmt.Sprintf(format, args...))
}

// LogError logs a failed operation on path (a file, URL or other subject; may be empty).
func LogError(op, path string, err error) {
	if path == "" {
		add(LevelError, fmt.Sprintf("%s: %v", op, err))
		return
	}
	add(LevelError, fmt.Sprintf("%s: %s - %v", op, path, err))
}

// GetLogs returns the entries in memory, oldest first.
func GetLogs() []LogEntry {
	return session().snapshot()
}

func session() *sessionLog {
	EnsureInit()
	currentMu.Lock()
	defer currentMu.Unlock()
	return current
}

func add(level Level, message string) {
	session().append(LogEntry{Timestamp: time.Now(), Level: level, Message: message})
}

func (s *sessionLog) append(entry LogEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.entries) < ringCapacity {
		s.entries = append(s.entries, entry)
	} else {
		s.entries[s.oldest] = entry
		s.oldest = (s.oldest + 1) % ringCapacity
	}
	if s.file != nil {
		s.file.Printf("%s %s", entry.Level, entry.Message)
	}
}

func (s *sessionLog) snapshot() []LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	logs := make([]LogEntry, 0, len(s.entries))
	logs = append(logs, s.entries[s.oldest:]...)
	return append(logs, s.entries[:s.oldest]...)
}
