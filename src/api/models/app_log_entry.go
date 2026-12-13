package models

// AppLogEntry is a warning or an error the app logged, kept so that Admin ›
// Registos still shows it after the app restarts (the log itself is only in
// memory). Only the most recent ones are kept.
type AppLogEntry struct {
	ID        uint   `gorm:"primaryKey" json:"-"`
	Timestamp string `gorm:"type:varchar(32);not null" json:"timestamp"`
	Level     string `gorm:"type:varchar(16);not null" json:"level"`
	Message   string `gorm:"type:text;not null" json:"message"`
}
