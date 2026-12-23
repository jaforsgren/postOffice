package ui

import (
	"testing"
	"time"

	"github.com/jaforsgren/postOffice/internal/logger"
)

func TestFormatLogEntry_ColoursErrorsOnly(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	info := formatLogEntry(logger.LogEntry{Timestamp: at, Level: logger.LevelInfo, Message: "read a.json"})
	if info != "2026/01/02 03:04:05 INFO  read a.json" {
		t.Errorf("info line = %q", info)
	}

	failed := logger.LogEntry{Timestamp: at, Level: logger.LevelError, Message: "SAVE: a.json - disk full"}
	if got := formatLogEntry(failed); got != errorMessageStyle.Render("2026/01/02 03:04:05 ERROR SAVE: a.json - disk full") {
		t.Errorf("error line = %q", got)
	}
}
