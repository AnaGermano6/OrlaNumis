package services

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

type LogLevel int

const (
	LevelTrace LogLevel = iota
	LevelDebug
	LevelInfo
	LevelWarn
	LevelError
)

var levelNames = map[LogLevel]string{
	LevelTrace: "TRACE",
	LevelDebug: "DEBUG",
	LevelInfo:  "INFO",
	LevelWarn:  "WARN",
	LevelError: "ERROR",
}

var levelFromString = map[string]LogLevel{
	"trace": LevelTrace,
	"debug": LevelDebug,
	"info":  LevelInfo,
	"warn":  LevelWarn,
	"error": LevelError,
}

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

type Logger struct {
	mu       sync.RWMutex
	level    LogLevel
	buffer   []LogEntry
	maxSize  int
	writeIdx int
	count    int
	// archive, when set, keeps each warning and error beyond a restart.
	archive func(LogEntry)
}

func NewLogger(bufferSize int) *Logger {
	return &Logger{
		level:   LevelInfo,
		buffer:  make([]LogEntry, bufferSize),
		maxSize: bufferSize,
	}
}

func (l *Logger) SetLevel(levelStr string) {
	if lvl, ok := levelFromString[strings.ToLower(levelStr)]; ok {
		l.mu.Lock()
		l.level = lvl
		l.mu.Unlock()
		l.Info("logger", "Log level changed to %s", strings.ToUpper(levelStr))
	}
}

func (l *Logger) GetLevel() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return levelNames[l.level]
}

func (l *Logger) shouldLog(level LogLevel) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return level >= l.level
}

func (l *Logger) write(level LogLevel, component, format string, args ...interface{}) {
	if !l.shouldLog(level) {
		return
	}

	msg := fmt.Sprintf(format, args...)
	levelName := levelNames[level]
	now := time.Now().UTC().Format(time.RFC3339)

	fullMsg := fmt.Sprintf("[%s] %s", component, msg)

	// Write to console via standard log
	log.Printf("[%s] %s", levelName, fullMsg)

	// Write to ring buffer
	entry := LogEntry{
		Timestamp: now,
		Level:     levelName,
		Message:   fullMsg,
	}

	l.mu.Lock()
	l.push(entry)
	archive := l.archive
	l.mu.Unlock()

	if archive != nil && level >= LevelWarn {
		archive(entry)
	}
}

// push adds an entry to the ring buffer; the caller holds the lock.
func (l *Logger) push(entry LogEntry) {
	l.buffer[l.writeIdx] = entry
	l.writeIdx = (l.writeIdx + 1) % l.maxSize
	if l.count < l.maxSize {
		l.count++
	}
}

// Restore puts entries kept from before this start (the oldest first) ahead
// of those logged since, as long as they fit.
func (l *Logger) Restore(earlier []LogEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	since := l.entries(l.count)
	all := append(append([]LogEntry{}, earlier...), since...)
	if len(all) > l.maxSize {
		all = all[len(all)-l.maxSize:]
	}
	l.writeIdx, l.count = 0, 0
	for _, entry := range all {
		l.push(entry)
	}
}

// ArchiveTo keeps each warning and error from now on with archive, and the
// ones already logged since the start.
func (l *Logger) ArchiveTo(archive func(LogEntry)) {
	l.mu.Lock()
	l.archive = archive
	logged := l.entries(l.count)
	l.mu.Unlock()
	for _, entry := range logged {
		if LogLevelRank(entry.Level) >= int(LevelWarn) {
			archive(entry)
		}
	}
}

// LogLevelRank orders level names, the app's and the AI agent's (Python's
// WARNING and CRITICAL); -1 for a name it does not know.
func LogLevelRank(name string) int {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "TRACE":
		return int(LevelTrace)
	case "DEBUG":
		return int(LevelDebug)
	case "INFO":
		return int(LevelInfo)
	case "WARN", "WARNING":
		return int(LevelWarn)
	case "ERROR", "CRITICAL", "FATAL":
		return int(LevelError)
	default:
		return -1
	}
}

// AtLeast keeps the entries of level or above ("WARN": warnings and errors).
func AtLeast(entries []LogEntry, level string) []LogEntry {
	least := LogLevelRank(level)
	if least < 0 {
		return entries
	}
	kept := make([]LogEntry, 0, len(entries))
	for _, entry := range entries {
		if LogLevelRank(entry.Level) >= least {
			kept = append(kept, entry)
		}
	}
	return kept
}

func (l *Logger) Trace(component, format string, args ...interface{}) {
	l.write(LevelTrace, component, format, args...)
}

func (l *Logger) Debug(component, format string, args ...interface{}) {
	l.write(LevelDebug, component, format, args...)
}

func (l *Logger) Info(component, format string, args ...interface{}) {
	l.write(LevelInfo, component, format, args...)
}

func (l *Logger) Warn(component, format string, args ...interface{}) {
	l.write(LevelWarn, component, format, args...)
}

func (l *Logger) Error(component, format string, args ...interface{}) {
	l.write(LevelError, component, format, args...)
}

// GetLogs returns the most recent log entries, ordered oldest-first
func (l *Logger) GetLogs(limit int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if limit <= 0 || limit > l.count {
		limit = l.count
	}
	return l.entries(limit)
}

// entries returns the last limit entries, the oldest first; the caller holds the lock.
func (l *Logger) entries(limit int) []LogEntry {
	result := make([]LogEntry, 0, limit)
	// Calculate start index: oldest entry within the requested limit
	start := (l.writeIdx - limit + l.maxSize) % l.maxSize
	for i := 0; i < limit; i++ {
		idx := (start + i) % l.maxSize
		result = append(result, l.buffer[idx])
	}
	return result
}

// (SyncLogLevel moved to SettingsService.SyncLogLevel)
