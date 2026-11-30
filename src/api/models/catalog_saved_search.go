package models

import "time"

// CatalogSavedSearch is a search of the Numista catalogue a user saved, to
// run again: its country, words and years, of coins or of banknotes.
type CatalogSavedSearch struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"not null;index" json:"-"`
	Category string `gorm:"type:varchar(16);not null;default:'coin'" json:"category" enums:"coin,banknote"`
	// IssuerCode is Numista's code of the country; IssuerName its name as shown.
	IssuerCode string `gorm:"type:varchar(120);not null;default:''" json:"issuerCode,omitempty"`
	IssuerName string `gorm:"type:varchar(200);not null;default:''" json:"issuerName,omitempty"`
	Query      string `gorm:"type:varchar(200);not null;default:''" json:"query,omitempty"`
	YearFrom   *int   `json:"yearFrom,omitempty"`
	YearTo     *int   `json:"yearTo,omitempty"`
	// Souvenir is a search of the 0 euro notes (banknotes only).
	Souvenir  bool      `gorm:"not null;default:false" json:"souvenir,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}
