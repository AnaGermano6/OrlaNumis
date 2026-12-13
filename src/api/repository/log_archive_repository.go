package repository

import (
	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// LogArchiveRepository keeps the app's recent warnings and errors.
type LogArchiveRepository struct {
	db *gorm.DB
}

// NewLogArchiveRepository creates a new LogArchiveRepository.
func NewLogArchiveRepository(db *gorm.DB) *LogArchiveRepository {
	return &LogArchiveRepository{db: db}
}

// Add keeps one entry.
func (r *LogArchiveRepository) Add(entry *models.AppLogEntry) error {
	return r.db.Create(entry).Error
}

// Recent returns the last limit entries, the oldest first.
func (r *LogArchiveRepository) Recent(limit int) ([]models.AppLogEntry, error) {
	var entries []models.AppLogEntry
	if err := r.db.Order("id DESC").Limit(limit).Find(&entries).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	return entries, nil
}

// Prune keeps only the last keep entries.
func (r *LogArchiveRepository) Prune(keep int) error {
	var cutoff uint
	err := r.db.Model(&models.AppLogEntry{}).Order("id DESC").Offset(keep).Limit(1).Pluck("id", &cutoff).Error
	if err != nil || cutoff == 0 {
		return err
	}
	return r.db.Where("id <= ?", cutoff).Delete(&models.AppLogEntry{}).Error
}
