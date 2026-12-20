package repository

import (
	"fmt"

	"github.com/briandenicola/ancient-coins-api/models"
)

// What the collection's health check finds lacking, as it names it (see
// services.HealthService), among the items Saúde › Completar dados helps to
// fill.
const (
	LackingDenomination = "metadata.denomination"
	LackingCountry      = "metadata.country"
	LackingMaterial     = "metadata.material"
	LackingMintLocation = "metadata.mintLocation"
	LackingGrade        = "metadata.grade"
	LackingValue        = "valuation.value"
	// LackingValueAge lists every item with a value: which of them are too
	// old is the health check's to tell (services.ValuationStale).
	LackingValueAge      = "valuation.freshness"
	LackingImages        = "images.any"
	LackingImageCoverage = "images.coverage"
)

// lackingConditions are the SQL conditions of each item, the health check's.
var lackingConditions = map[string]string{
	LackingDenomination:  "COALESCE(denomination, '') = ''",
	LackingCountry:       "COALESCE(country, '') = ''",
	LackingMaterial:      "COALESCE(material, '') = ''",
	LackingMintLocation:  "COALESCE(mint, '') <> '' AND mint_location_id IS NULL AND kind <> '" + models.CoinKindBanknote + "'",
	LackingGrade:         "COALESCE(grade, '') = ''",
	LackingValue:         "current_value IS NULL",
	LackingValueAge:      "current_value IS NOT NULL",
	LackingImages:        "(SELECT COUNT(*) FROM coin_images WHERE coin_images.coin_id = coins.id) = 0",
	LackingImageCoverage: "(SELECT COUNT(*) FROM coin_images WHERE coin_images.coin_id = coins.id) = 1",
}

// ListLacking lists the items of userID's collection (coins and banknotes,
// not the wishlist) that lack item (one of the Lacking… keys), with their
// references and images, by country, name and id.
func (r *CoinRepository) ListLacking(userID uint, item string) ([]models.Coin, error) {
	condition, ok := lackingConditions[item]
	if !ok {
		return nil, fmt.Errorf("unknown item %q", item)
	}
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID)).
		Where(condition).
		Preload("References").
		Preload("Images").
		Order("country, name, id").
		Find(&coins).Error
	return coins, err
}
