package repository

import (
	"fmt"
	"sort"
	"strings"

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
// references and images, by country, name and id, alphabetically without
// case or accents ("Áustria" with the A's, "Bélgica" before "Bulgária"), as
// the app's menus list them; SQLite would put an accented letter after z.
func (r *CoinRepository) ListLacking(userID uint, item string) ([]models.Coin, error) {
	condition, ok := lackingConditions[item]
	if !ok {
		return nil, fmt.Errorf("unknown item %q", item)
	}
	return r.listCollectionWhere(userID, condition)
}

// ListCollectionItems lists every item of userID's collection (coins and
// banknotes, not the wishlist), with their references and images, in
// ListLacking's order.
func (r *CoinRepository) ListCollectionItems(userID uint) ([]models.Coin, error) {
	return r.listCollectionWhere(userID, "1 = 1")
}

func (r *CoinRepository) listCollectionWhere(userID uint, condition string) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID)).
		Where(condition).
		Preload("References").
		Preload("Images").
		Order("id").
		Find(&coins).Error
	if err != nil {
		return nil, err
	}
	sort.SliceStable(coins, func(i, j int) bool {
		if a, b := alphabetical(coins[i].Country), alphabetical(coins[j].Country); a != b {
			return a < b
		}
		if a, b := alphabetical(coins[i].Name), alphabetical(coins[j].Name); a != b {
			return a < b
		}
		return coins[i].ID < coins[j].ID
	})
	return coins, nil
}

// alphabetical is text to sort by, without case or accents.
func alphabetical(text string) string {
	return denominationAccents.Replace(strings.ToLower(strings.TrimSpace(text)))
}
