package history

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jaforsgren/postOffice/internal/fsutil"
)

// legacyHistoryJSON is a history file written before entries recorded
// replays, collections, tests, timing or pins.
const legacyHistoryJSON = `[
  {
    "item_id": "Collection/old",
    "item_name": "old",
    "protocol": "HTTP",
    "snapshot": {
      "saved_at": "2025-03-04T05:06:07Z",
      "request_method": "GET",
      "request_url": "https://api.example.com/old",
      "status_code": 200,
      "status": "200 OK",
      "body": "{}",
      "duration_ms": 12
    }
  }
]`

func TestStore_LoadsFilesWithoutNewerFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte(legacyHistoryJSON), fsutil.PrivateFileMode); err != nil {
		t.Fatal(err)
	}

	store := NewStore(path)
	if err := store.Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	entries := store.Entries()
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	old := entries[0]
	if old.ItemName != "old" || old.Snapshot.DurationMS != 12 || old.Replayed || old.Pinned || old.Tests != nil || old.Timing != nil || old.CollectionName != "" {
		t.Errorf("legacy entry = %+v", old)
	}
	if !old.Succeeded() {
		t.Error("a 200 without tests must count as succeeded")
	}
}

func TestStore_PinnedEntriesSurviveTheCap(t *testing.T) {
	store := NewStore("")
	pinned := newEntry("pinned")
	pinned.Pinned = true
	_ = store.Add(pinned)
	for i := 0; i < MaxEntries+5; i++ {
		_ = store.Add(newEntry(fmt.Sprintf("req-%d", i)))
	}

	if store.Len() != MaxEntries {
		t.Fatalf("Len() = %d, want %d", store.Len(), MaxEntries)
	}
	entries := store.Entries()
	if oldest := entries[len(entries)-1]; oldest.ItemName != "pinned" {
		t.Errorf("oldest kept = %s, want the pinned entry", oldest.ItemName)
	}
}

func TestStore_SetPinnedPersistsAndUnpinnedEntriesAreDroppedAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	store := NewStore(path)
	first := newEntry("first")
	_ = store.Add(first)
	if ok, err := store.SetPinned(first, true); !ok || err != nil {
		t.Fatalf("SetPinned() = %v, %v", ok, err)
	}
	for i := 0; i < MaxEntries; i++ {
		_ = store.Add(newEntry(fmt.Sprintf("req-%d", i)))
	}

	reloaded := NewStore(path)
	if err := reloaded.Load(); err != nil {
		t.Fatal(err)
	}
	entries := reloaded.Entries()
	if len(entries) != MaxEntries || !entries[len(entries)-1].Pinned || entries[len(entries)-1].ItemName != "first" {
		t.Fatalf("reloaded %d entries, oldest %+v; want %d with the pinned first kept", len(entries), entries[len(entries)-1], MaxEntries)
	}
	if ok, err := reloaded.SetPinned(first, false); !ok || err != nil {
		t.Fatalf("SetPinned(false) = %v, %v", ok, err)
	}
	_ = reloaded.Add(newEntry("newest"))
	entries = reloaded.Entries()
	if len(entries) != MaxEntries || entries[len(entries)-1].ItemName == "first" {
		t.Errorf("after unpinning and adding: %d entries, oldest %s; want %d without first", len(entries), entries[len(entries)-1].ItemName, MaxEntries)
	}
}

func TestStore_SetPinnedUnknownEntry(t *testing.T) {
	store := NewStore("")
	if ok, err := store.SetPinned(newEntry("missing"), true); ok || err != nil {
		t.Errorf("SetPinned() = %v, %v; want false, nil", ok, err)
	}
}

func TestStore_ClearUnpinnedKeepsPinnedAndOthers(t *testing.T) {
	store := NewStore("")
	pinned, cleared, other := newEntry("pinned"), newEntry("cleared"), newEntry("other")
	pinned.Pinned = true
	for _, entry := range []Entry{pinned, cleared, other} {
		_ = store.Add(entry)
	}

	removed, err := store.ClearUnpinned([]Entry{pinned, cleared})
	if err != nil || removed != 1 {
		t.Fatalf("ClearUnpinned() = %d, %v; want 1", removed, err)
	}
	var names []string
	for _, entry := range store.Entries() {
		names = append(names, entry.ItemName)
	}
	if want := []string{"other", "pinned"}; !reflect.DeepEqual(names, want) {
		t.Errorf("kept = %v, want %v", names, want)
	}
}

func TestStore_ClearUnpinnedKeepsEntriesWhenWriteFails(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "no-such-dir", "history.json"))
	entry := newEntry("one")
	_ = store.Add(entry)

	if _, err := store.ClearUnpinned([]Entry{entry}); err == nil {
		t.Fatal("ClearUnpinned() error = nil, want write error")
	}
	if store.Len() != 1 {
		t.Errorf("Len() = %d, want 1", store.Len())
	}
}

func TestEntry_SucceededCountsFailedTests(t *testing.T) {
	entry := newEntry("tested")
	entry.Tests = &TestSummary{Passed: 2, Failed: 1}
	if entry.Succeeded() {
		t.Error("an entry with a failed test must not count as succeeded")
	}
	entry.Tests = nil
	entry.Snapshot.StatusCode = 404
	if entry.Succeeded() {
		t.Error("a 404 must not count as succeeded")
	}
}
