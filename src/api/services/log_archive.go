package services

import (
	"log"
	"sync"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// LogArchiveKeep is how many warnings and errors are kept over restarts.
const LogArchiveKeep = 500

// logArchiveMessageMax caps a kept message, as a runaway one is no use.
const logArchiveMessageMax = 4000

// LogArchive keeps the app's warnings and errors in the database, so Admin ›
// Registos still shows them after a restart, and puts back those from before
// when the app starts. It writes in the background: logging never waits for
// the database, and an entry is dropped rather than block when it is busy.
type LogArchive struct {
	repo    *repository.LogArchiveRepository
	entries chan LogEntry
	done    sync.WaitGroup
	added   int
}

// StartLogArchive restores the kept entries into logger and keeps its new
// warnings and errors from now on.
func StartLogArchive(repo *repository.LogArchiveRepository, logger *Logger) *LogArchive {
	a := &LogArchive{repo: repo, entries: make(chan LogEntry, 256)}
	if err := repo.Prune(LogArchiveKeep); err != nil {
		log.Printf("[WARN] [logs] Could not prune the kept log entries: %v", err)
	}
	// Read before anything of this run is kept, and put back after: what
	// comes back is not kept a second time.
	kept, err := repo.Recent(LogArchiveKeep)
	if err != nil {
		log.Printf("[WARN] [logs] Could not read the kept log entries: %v", err)
	}
	a.done.Add(1)
	go a.run()
	logger.ArchiveTo(a.add)
	earlier := make([]LogEntry, 0, len(kept))
	for _, entry := range kept {
		earlier = append(earlier, LogEntry{Timestamp: entry.Timestamp, Level: entry.Level, Message: entry.Message})
	}
	logger.Restore(earlier)
	return a
}

func (a *LogArchive) add(entry LogEntry) {
	select {
	case a.entries <- entry:
	default:
		// The database is behind: this one is only in memory.
	}
}

func (a *LogArchive) run() {
	defer a.done.Done()
	for entry := range a.entries {
		message := entry.Message
		if len(message) > logArchiveMessageMax {
			message = message[:logArchiveMessageMax]
		}
		// Not through the logger: a failure would be archived again.
		if err := a.repo.Add(&models.AppLogEntry{Timestamp: entry.Timestamp, Level: entry.Level, Message: message}); err != nil {
			log.Printf("[WARN] [logs] Could not keep a log entry: %v", err)
			continue
		}
		a.added++
		if a.added%50 == 0 {
			if err := a.repo.Prune(LogArchiveKeep); err != nil {
				log.Printf("[WARN] [logs] Could not prune the kept log entries: %v", err)
			}
		}
	}
}

// Close writes what is waiting and stops. Nothing may be logged to the
// archive afterwards.
func (a *LogArchive) Close() {
	close(a.entries)
	a.done.Wait()
}
