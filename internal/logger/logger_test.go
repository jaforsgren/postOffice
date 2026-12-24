package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestLog_KeepsEntriesInOrderWithLevels(t *testing.T) {
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	Log("loaded %d PRs", 3)
	LogError("SAVE", "/tmp/config.json", errors.New("disk full"))

	logs := GetLogs()
	if len(logs) != 2 {
		t.Fatalf("got %d entries, want 2", len(logs))
	}
	if logs[0].Level != LevelInfo || logs[0].Message != "loaded 3 PRs" {
		t.Errorf("first entry = %+v", logs[0])
	}
	if logs[1].Level != LevelError || logs[1].Message != "SAVE: /tmp/config.json - disk full" {
		t.Errorf("second entry = %+v", logs[1])
	}
}

func TestLogError_LeavesOutAnEmptyPath(t *testing.T) {
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	LogError("Failed to save", "", errors.New("disk full"))
	if got := GetLogs()[0].Message; got != "Failed to save: disk full" {
		t.Errorf("message = %q", got)
	}
}

func TestLog_DropsTheOldestBeyondCapacity(t *testing.T) {
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	extra := 5
	for i := range ringCapacity + extra {
		Log("entry %d", i)
	}

	logs := GetLogs()
	if len(logs) != ringCapacity {
		t.Fatalf("got %d entries, want %d", len(logs), ringCapacity)
	}
	if want := fmt.Sprintf("entry %d", extra); logs[0].Message != want {
		t.Errorf("oldest = %q, want %q", logs[0].Message, want)
	}
	if want := fmt.Sprintf("entry %d", ringCapacity+extra-1); logs[len(logs)-1].Message != want {
		t.Errorf("newest = %q, want %q", logs[len(logs)-1].Message, want)
	}
}

func TestInit_WritesEntriesToTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "debug.log")
	if err := Init(path); err != nil {
		t.Fatal(err)
	}
	Log("hello")
	LogError("LOAD", "x", errors.New("boom"))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"INFO hello", "ERROR LOAD: x - boom"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("log file lacks %q:\n%s", want, data)
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != logFileMode {
		t.Errorf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(logFileMode))
	}
}

func TestInit_FailsOnAnUnwritablePath(t *testing.T) {
	if err := Init(filepath.Join(t.TempDir(), "missing", "debug.log")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEnsureInit_KeepsARunningLog(t *testing.T) {
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	Log("kept")
	EnsureInit()
	if logs := GetLogs(); len(logs) != 1 {
		t.Fatalf("got %d entries, want 1", len(logs))
	}
}

func TestLog_IsSafeForConcurrentUse(t *testing.T) {
	if err := Init(""); err != nil {
		t.Fatal(err)
	}
	const writers = 8
	var wg sync.WaitGroup
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Log("writer %d", i)
			_ = GetLogs()
		}()
	}
	wg.Wait()
	if logs := GetLogs(); len(logs) != writers {
		t.Fatalf("got %d entries, want %d", len(logs), writers)
	}
}
