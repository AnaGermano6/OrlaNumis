package repository

import (
	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// UserRepository encapsulates all user-related database operations.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByID returns a user by primary key.
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail returns a user with the given email, excluding the specified user ID.
func (r *UserRepository) FindByEmail(email string, excludeID uint) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ? AND id != ?", email, excludeID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateField updates a single field on a user.
func (r *UserRepository) UpdateField(user *models.User, field string, value interface{}) error {
	return r.db.Model(user).Update(field, value).Error
}

// UpdateFields updates multiple fields on a user using a map.
func (r *UserRepository) UpdateFields(user *models.User, updates map[string]interface{}) error {
	return r.db.Model(user).Updates(updates).Error
}

// Reload re-fetches a user from the database.
func (r *UserRepository) Reload(user *models.User) error {
	return r.db.First(user, user.ID).Error
}

// GetCoinsWithImages returns all coins for a user with export-related relations preloaded.
func (r *UserRepository) GetCoinsWithImages(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Where("user_id = ?", userID).Preload("Images").Preload("References").Find(&coins).Error
	return coins, err
}

// CreateCoin inserts a new coin record, its face value and mint written the
// way the user's other items write them and linked to the mint location its
// mint names.
func (r *UserRepository) CreateCoin(coin *models.Coin) error {
	if err := writeSpellingsLikeOthers(r.db, coin); err != nil {
		return err
	}
	if err := linkMintLocation(r.db, coin); err != nil {
		return err
	}
	return r.db.Create(coin).Error
}
