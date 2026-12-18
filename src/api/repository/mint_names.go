package repository

import (
	"strings"

	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// MintNames tells which mint a text names in a user's collection, and writes
// a mint the way the collection writes it: what a mint suggestion is made of.
type MintNames struct {
	userID    uint
	index     mintLocationIndex
	locations map[uint]models.MintLocation
	// The spelling most of the user's items have, by mintSpellingKey.
	written map[string]string
}

// MintNames reads the mint locations userID sees and how the user's items
// write their mints.
func (r *CoinRepository) MintNames(userID uint) (*MintNames, error) {
	var locations []models.MintLocation
	if err := r.db.Where("user_id IS NULL OR user_id = ?", userID).Order("id").Find(&locations).Error; err != nil {
		return nil, err
	}
	var spellings []struct {
		Spelling string
		Count    int64
	}
	err := r.db.Model(&models.Coin{}).
		Select("TRIM(mint) AS spelling, COUNT(*) AS count").
		Where("user_id = ? AND TRIM(COALESCE(mint, '')) <> ''", userID).
		Group("TRIM(mint)").Scan(&spellings).Error
	if err != nil {
		return nil, err
	}
	names := &MintNames{userID: userID, index: newMintLocationIndex(locations), locations: map[uint]models.MintLocation{}, written: map[string]string{}}
	for _, location := range locations {
		names.locations[location.ID] = location
	}
	counts := map[string]int64{}
	for _, spelling := range spellings {
		key := mintSpellingKey(spelling.Spelling)
		if best, seen := names.written[key]; !seen || preferredSpelling(spelling.Spelling, spelling.Count, best, counts[key]) {
			names.written[key], counts[key] = spelling.Spelling, spelling.Count
		}
	}
	return names, nil
}

// Location is the mint location text names on a coin of country: by a name
// or alias ("INCM"), or by a mint mark alone ("B" on a Swiss coin).
func (n *MintNames) Location(text, country string) (models.MintLocation, bool) {
	id, ok := n.index.match(n.userID, text, country)
	if !ok {
		return models.MintLocation{}, false
	}
	location, ok := n.locations[id]
	return location, ok
}

// SameMint tells whether two ways of writing a mint are one ("Imprensa
// Nacional - Casa da Moeda (INCM)" and "imprensa nacional – casa da moeda").
func SameMint(a, b string) bool {
	key := mintSpellingKey(a)
	return key != "" && key == mintSpellingKey(b)
}

// Written is a mint as the user's collection writes it: the spelling most of
// its items have, or else its Portuguese name ("Royal Mint" is "Casa da
// Moeda Real do Reino Unido").
func (n *MintNames) Written(mint string) string {
	typed := portugueseMintName(strings.Join(strings.Fields(mint), " "))
	if best, ok := n.written[mintSpellingKey(typed)]; ok {
		return portugueseMintName(best)
	}
	return typed
}

// ListWithoutMint lists the coins of userID's collection (not the wishlist,
// nor the banknotes) with no mint, with their references.
func (r *CoinRepository) ListWithoutMint(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID), OfKind(models.CoinKindCoin)).
		Where("TRIM(COALESCE(mint, '')) = ''").
		Select("id", "kind", "name", "denomination", "country", "year", "mint").
		Preload("References").
		Order("id").
		Find(&coins).Error
	return coins, err
}

// bulkSetMint sets the mint of the user's coins among coinIDs and links each
// to the mint location it names (in its country), or to none; "" takes the
// mint off. It returns how many changed.
func (r *CoinRepository) bulkSetMint(coinIDs []uint, userID uint, mint string) (int64, error) {
	mint = strings.Join(strings.Fields(mint), " ")
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Select("id", "country").
		Where("id IN ? AND user_id = ? AND COALESCE(mint, '') <> ?", coinIDs, userID, mint).
		Find(&coins).Error
	if err != nil || len(coins) == 0 {
		return 0, err
	}
	var index mintLocationIndex
	if mint != "" {
		if index, err = mintLocationsOf(r.db, userID); err != nil {
			return 0, err
		}
	}
	var changed int64
	err = r.db.Transaction(func(tx *gorm.DB) error {
		for _, coin := range coins {
			var location *uint
			if id, ok := index.match(userID, mint, coin.Country); ok {
				location = &id
			}
			result := tx.Model(&models.Coin{}).Where("id = ?", coin.ID).
				Updates(map[string]any{"mint": mint, "mint_location_id": location})
			if result.Error != nil {
				return result.Error
			}
			changed += result.RowsAffected
		}
		return nil
	})
	return changed, err
}
