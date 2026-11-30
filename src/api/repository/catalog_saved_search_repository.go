package repository

import (
	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// CatalogSavedSearchRepository keeps the catalogue searches each user saved.
type CatalogSavedSearchRepository struct {
	db *gorm.DB
}

func NewCatalogSavedSearchRepository(db *gorm.DB) *CatalogSavedSearchRepository {
	return &CatalogSavedSearchRepository{db: db}
}

// List is the user's saved searches of a category, the latest first.
func (r *CatalogSavedSearchRepository) List(userID uint, category string) ([]models.CatalogSavedSearch, error) {
	searches := []models.CatalogSavedSearch{}
	err := r.db.Where("user_id = ? AND category = ?", userID, category).Order("created_at DESC, id DESC").Find(&searches).Error
	return searches, err
}

// SavedTotal is how many searches the user saved, of every category.
func (r *CatalogSavedSearchRepository) SavedTotal(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.CatalogSavedSearch{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

// Same is the user's saved search with the same country, words, years and
// kind as this one, if there is one.
func (r *CatalogSavedSearchRepository) Same(search models.CatalogSavedSearch) (*models.CatalogSavedSearch, error) {
	query := r.db.Where("user_id = ? AND category = ? AND issuer_code = ? AND LOWER(query) = LOWER(?) AND souvenir = ?",
		search.UserID, search.Category, search.IssuerCode, search.Query, search.Souvenir)
	query = whereYear(query, "year_from", search.YearFrom)
	query = whereYear(query, "year_to", search.YearTo)
	var found models.CatalogSavedSearch
	err := query.Limit(1).Find(&found).Error
	if err != nil || found.ID == 0 {
		return nil, err
	}
	return &found, nil
}

func whereYear(query *gorm.DB, column string, year *int) *gorm.DB {
	if year == nil {
		return query.Where(column + " IS NULL")
	}
	return query.Where(column+" = ?", *year)
}

// Create saves a search.
func (r *CatalogSavedSearchRepository) Create(search *models.CatalogSavedSearch) error {
	return r.db.Create(search).Error
}

// Delete forgets one of the user's saved searches; false when it has none with that id.
func (r *CatalogSavedSearchRepository) Delete(userID, id uint) (bool, error) {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.CatalogSavedSearch{})
	return result.RowsAffected > 0, result.Error
}
