package services

import (
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func logMessages(entries []LogEntry) string {
	out := []string{}
	for _, entry := range entries {
		out = append(out, entry.Level+" "+entry.Message)
	}
	return strings.Join(out, " | ")
}

// The warnings and errors of one run come back in the next, ahead of what
// it logs; information is not kept.
func TestLogArchive_KeepsWarningsAndErrorsOverARestart(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.AppLogEntry{}); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewLogArchiveRepository(db)

	first := NewLogger(10)
	first.Warn("startup", "logged before the archive")
	archive := StartLogArchive(repo, first)
	first.Info("numista", "a search")
	first.Error("numista", "key refused")
	archive.Close()

	second := NewLogger(10)
	second.Info("startup", "second run")
	StartLogArchive(repo, second).Close()
	if got := logMessages(second.GetLogs(0)); got != "WARN [startup] logged before the archive | ERROR [numista] key refused | INFO [startup] second run" {
		t.Fatalf("second run's logs = %s", got)
	}
	var kept int64
	db.Model(&models.AppLogEntry{}).Count(&kept)
	if kept != 2 {
		t.Fatalf("kept %d entries, want 2 (restoring keeps none twice)", kept)
	}
}

// Only the last ones are kept.
func TestLogArchiveRepository_PruneKeepsTheLast(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.AppLogEntry{}); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewLogArchiveRepository(db)
	for _, message := range []string{"a", "b", "c", "d"} {
		if err := repo.Add(&models.AppLogEntry{Timestamp: "2026-12-13T10:00:00Z", Level: "WARN", Message: message}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Prune(2); err != nil {
		t.Fatal(err)
	}
	entries, err := repo.Recent(10)
	if err != nil || len(entries) != 2 || entries[0].Message != "c" || entries[1].Message != "d" {
		t.Fatalf("entries = %v, %v", entries, err)
	}
}

// A level keeps it and those above, the agent's Python names included.
func TestAtLeast(t *testing.T) {
	entries := []LogEntry{{Level: "DEBUG"}, {Level: "INFO"}, {Level: "WARN"}, {Level: "WARNING"}, {Level: "ERROR"}, {Level: "CRITICAL"}}
	levels := func(kept []LogEntry) string {
		out := []string{}
		for _, entry := range kept {
			out = append(out, entry.Level)
		}
		return strings.Join(out, " ")
	}
	if got := levels(AtLeast(entries, "WARN")); got != "WARN WARNING ERROR CRITICAL" {
		t.Fatalf("WARN and above = %s", got)
	}
	if got := levels(AtLeast(entries, "error")); got != "ERROR CRITICAL" {
		t.Fatalf("ERROR = %s", got)
	}
	if got := levels(AtLeast(entries, "")); got != "DEBUG INFO WARN WARNING ERROR CRITICAL" {
		t.Fatalf("all = %s", got)
	}
}

// Entries restored ahead of those logged since keep only what fits.
func TestLogger_RestoreKeepsWhatFits(t *testing.T) {
	logger := NewLogger(3)
	logger.Info("now", "one")
	logger.Restore([]LogEntry{{Level: "WARN", Message: "old 1"}, {Level: "WARN", Message: "old 2"}, {Level: "WARN", Message: "old 3"}})
	logger.Info("now", "two")
	if got := logMessages(logger.GetLogs(0)); got != "WARN old 3 | INFO [now] one | INFO [now] two" {
		t.Fatalf("logs = %s", got)
	}
}
