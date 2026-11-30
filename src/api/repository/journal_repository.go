package repository

import (
	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// JournalRepository encapsulates all journal-related database operations.
type JournalRepository struct {
	db *gorm.DB
}

// NewJournalRepository creates a new JournalRepository.
func NewJournalRepository(db *gorm.DB) *JournalRepository {
	return &JournalRepository{db: db}
}

// CreateEntry inserts a new journal entry.
func (r *JournalRepository) CreateEntry(entry *models.CoinJournal) error {
	return r.db.Create(entry).Error
}
