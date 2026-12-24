package ui

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jaforsgren/postOffice/internal/postman"
)

func TestConfigCommand_OpensTheEditor(t *testing.T) {
	m := newTestModel(t, withState(ViewCollections))
	if _, cmd := handleConfigCommand(m, nil); cmd == nil {
		t.Error("expected :config to start the editor")
	}
}

func TestApplyConfigEdit_ReloadsTheEditedState(t *testing.T) {
	m := newTestModel(t, withState(ViewCollections))
	collectionPath := writeJSONFile(t, "a.json", postman.Collection{Info: postman.Info{Name: combinedA}})
	statePath, err := postman.StateFilePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
		t.Fatal(err)
	}
	writeJSONFileAt(t, statePath, postman.PersistenceConfig{
		CollectionPaths:       []string{collectionPath},
		ActiveCollectionNames: []string{combinedA},
	})

	m = m.applyConfigEdit(configEditFinishedMsg{path: statePath})

	if !slices.Contains(m.items, combinedA) || !m.parser.IsCollectionActive(combinedA) {
		t.Errorf("expected %s loaded and active after the edit, got items %v", combinedA, m.items)
	}
	if m.statusIsError {
		t.Errorf("unexpected error status %q", m.statusMessage)
	}
}

func TestApplyConfigEdit_ReportsEditorErrors(t *testing.T) {
	m := newTestModel(t)
	m = m.applyConfigEdit(configEditFinishedMsg{err: errors.New("editor crashed")})
	if !m.statusIsError {
		t.Error("expected an editor failure to show as an error")
	}
}
