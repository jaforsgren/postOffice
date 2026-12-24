package ui

import (
	"testing"

	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/session"
)

func TestSessionSelection_RestoresTheRowByItsKey(t *testing.T) {
	m := createTestModel()
	if len(m.currentItems) < 2 {
		t.Fatalf("need two requests, got %d", len(m.currentItems))
	}
	m.cursor = 1
	want := m.currentItems[1].Name

	saved := m.captureSession()
	if saved.View != sessionViewNames[ViewRequests] || saved.Selection(saved.View) != want {
		t.Fatalf("expected the requests view with %q selected, got %+v", want, saved.Common)
	}

	m.cursor = 0
	m = m.restoreSessionSelection(&saved)
	if m.cursor != 1 {
		t.Errorf("expected the cursor back on %q, got row %d", want, m.cursor)
	}
}

func TestSessionSelection_AGoneRowLeavesTheCursorOnTheFirst(t *testing.T) {
	m := createTestModel()
	m.cursor = 1
	saved := postman.Session{Common: session.Common{View: sessionViewNames[ViewRequests]}}
	saved.Select(saved.View, "deleted request")

	m = m.restoreSessionSelection(&saved)

	if m.cursor != 0 {
		t.Errorf("expected the first row, got %d", m.cursor)
	}
}

func TestSessionView_ReadsTheLegacyModeAndCursor(t *testing.T) {
	m := createTestModel()
	mode, cursor := int(ViewRequests), 1
	legacy := postman.Session{LegacyMode: &mode, LegacyCursor: &cursor}

	if got := savedViewState(&legacy); got != ViewRequests {
		t.Errorf("expected the requests view from the legacy mode, got %v", got)
	}
	m.cursor = 0
	if m = m.restoreSessionSelection(&legacy); m.cursor != cursor {
		t.Errorf("expected the legacy cursor row %d, got %d", cursor, m.cursor)
	}
}

func TestSessionView_OverlaysAreSavedAsTheRequestsList(t *testing.T) {
	if got := sessionViewName(ViewResponse); got != sessionViewNames[ViewRequests] {
		t.Errorf("expected an overlay saved as the requests list, got %q", got)
	}
}

func TestSaveSessionIfChanged_ThrottlesSaves(t *testing.T) {
	m := newTestModel(t)
	m.saveSession()
	savedAt := m.sessionSavedAt

	m.topBarHidden = !m.topBarHidden
	m.saveSessionIfChanged(savedAt)
	if stored, _ := m.parser.LoadSession(); stored.TopBarHidden == m.topBarHidden {
		t.Error("expected no save within the interval")
	}

	m.saveSessionIfChanged(savedAt.Add(sessionSaveInterval))
	if stored, _ := m.parser.LoadSession(); stored.TopBarHidden != m.topBarHidden {
		t.Error("expected the change saved after the interval")
	}
}
