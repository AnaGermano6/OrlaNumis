package repository

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// mintMarkInBrackets is a mint mark written in brackets after a mint's
// name, as Numista writes it: "(INCM)", "(M)", "(BP.)", "(So)". A longer
// note, "(Tower Hill)", is part of the name.
var mintMarkInBrackets = regexp.MustCompile(`\s*\(\s*[\p{L}.]{1,5}\s*\)\s*$`)

// mintSpellingKey is what tells two ways of writing a mint as one: without
// case, accents, punctuation or a mint mark in brackets at the end.
// "Imprensa Nacional - Casa da Moeda (INCM)" and "imprensa nacional – casa
// da moeda" are one, "Royal Mint (Tower Hill)" and "Royal Mint" two.
func mintSpellingKey(mint string) string {
	name := mintMarkInBrackets.ReplaceAllString(strings.TrimSpace(mint), "")
	if strings.TrimSpace(name) == "" {
		name = mint
	}
	var b strings.Builder
	for _, r := range denominationAccents.Replace(strings.ToLower(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// mintMarkCities are the mints a country's coins name by their letter
// alone: a German coin's "D" is struck in Munich, an American one's in
// Denver. Each city is a name or alias of a mint location; each country is
// known by the words of its names (Portuguese and English, folded). The
// collection map reads the same marks (src/web/src/utils/modernMints.ts).
var mintMarkCities = []struct {
	countries []string
	marks     map[string]string
}{
	{[]string{"alemanha", "germany", "deutschland"}, map[string]string{"A": "Berlin", "D": "Munich", "F": "Stuttgart", "G": "Karlsruhe", "J": "Hamburg"}},
	{[]string{"estados unidos", "united states"}, map[string]string{"P": "Philadelphia", "D": "Denver", "S": "San Francisco", "W": "West Point"}},
	{[]string{"suica", "switzerland"}, map[string]string{"B": "Bern"}},
	{[]string{"espanha", "spain"}, map[string]string{"M": "Madrid"}},
	{[]string{"mexico"}, map[string]string{"MO": "Mexico City"}},
	{[]string{"italia", "italy"}, map[string]string{"R": "Rome"}},
}

func countryIs(folded string, words []string) bool {
	for _, word := range words {
		if strings.Contains(folded, word) {
			return true
		}
	}
	return false
}

// mintLocationIndex finds the mint location a coin's mint text names, by
// each location's name and aliases: the owner's own locations first, then
// the ones everyone has (owner 0).
type mintLocationIndex map[uint]map[string]uint

func newMintLocationIndex(locations []models.MintLocation) mintLocationIndex {
	index := mintLocationIndex{}
	for _, location := range locations {
		var owner uint
		if location.UserID != nil {
			owner = *location.UserID
		}
		if index[owner] == nil {
			index[owner] = map[string]uint{}
		}
		names := append([]string{location.DisplayName}, location.Aliases...)
		keys := []string{location.NormalizedName}
		for _, name := range names {
			keys = append(keys, models.NormalizeMintLocationName(name), mintSpellingKey(name))
		}
		for _, key := range keys {
			if _, taken := index[owner][key]; key != "" && !taken {
				index[owner][key] = location.ID
			}
		}
	}
	return index
}

// match is the mint location of a coin of userID's, from its mint text and
// its country: by name ("Imprensa Nacional - Casa da Moeda (INCM)") or by a
// mint mark alone ("D" on a German coin).
func (index mintLocationIndex) match(userID uint, mint, country string) (uint, bool) {
	mint = strings.TrimSpace(mint)
	if mint == "" {
		return 0, false
	}
	find := func(key string) (uint, bool) {
		if key == "" {
			return 0, false
		}
		for _, owner := range []uint{userID, 0} {
			if id, ok := index[owner][key]; ok {
				return id, true
			}
		}
		return 0, false
	}
	for _, key := range []string{models.NormalizeMintLocationName(mint), mintSpellingKey(mint)} {
		if id, ok := find(key); ok {
			return id, true
		}
	}
	folded := denominationAccents.Replace(strings.ToLower(strings.TrimSpace(country)))
	for _, marks := range mintMarkCities {
		if city, ok := marks.marks[strings.ToUpper(mint)]; ok && countryIs(folded, marks.countries) {
			return find(mintSpellingKey(city))
		}
	}
	return 0, false
}

// mintLocationsOf are the mint locations userID sees, oldest first.
func mintLocationsOf(db *gorm.DB, userID uint) (mintLocationIndex, error) {
	var locations []models.MintLocation
	err := db.Where("user_id IS NULL OR user_id = ?", userID).Order("id").Find(&locations).Error
	return newMintLocationIndex(locations), err
}

// linkMintLocation links a coin about to be saved with no mint location to
// the one its mint text names, so a coin added from Numista, "Imprensa
// Nacional - Casa da Moeda", is on the map of mints like one picked from the
// list.
func linkMintLocation(db *gorm.DB, coin *models.Coin) error {
	if coin.MintLocationID != nil || strings.TrimSpace(coin.Mint) == "" || coin.UserID == 0 {
		return nil
	}
	index, err := mintLocationsOf(db, coin.UserID)
	if err != nil {
		return err
	}
	if id, ok := index.match(coin.UserID, coin.Mint, coin.Country); ok {
		coin.MintLocationID = &id
	}
	return nil
}

// LinkMintLocations links every saved coin with a mint written and no mint
// location to the one its mint names (see mintLocationIndex.match): a
// user's own location or one everyone has, never another user's. The
// coins' update time is left alone. It returns how many were linked.
func (r *CoinRepository) LinkMintLocations() (int64, error) {
	var locations []models.MintLocation
	if err := r.db.Order("id").Find(&locations).Error; err != nil {
		return 0, err
	}
	index := newMintLocationIndex(locations)
	var coins []models.Coin
	err := r.db.Select("id", "user_id", "mint", "country").
		Where("mint_location_id IS NULL AND TRIM(COALESCE(mint, '')) <> ''").
		Find(&coins).Error
	if err != nil {
		return 0, err
	}
	var linked int64
	for _, coin := range coins {
		id, ok := index.match(coin.UserID, coin.Mint, coin.Country)
		if !ok {
			continue
		}
		if err := r.db.Model(&models.Coin{}).Where("id = ?", coin.ID).UpdateColumn("mint_location_id", id).Error; err != nil {
			return linked, err
		}
		linked++
	}
	return linked, nil
}
