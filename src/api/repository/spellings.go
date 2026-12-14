package repository

import (
	"sort"
	"strings"

	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
)

// spellingRule is a free-text field kept in one spelling in each user's
// collection (coins, banknotes and the wishlist's alike): the ways of
// writing one thing (the same key) are saved the way most of the user's
// items write it. A one-off migration writes the items already saved that
// way, and every item saved after it takes that spelling.
type spellingRule struct {
	field  string              // the Go field, "Denomination"
	column string              // its column, "denomination"
	key    func(string) string // what tells two spellings as one
	finish func(string) string // the spelling as it is saved
}

var (
	// The face value: "2 euro", "2 Euros" and "2 EURO" are "2 Euro".
	denominationSpelling = spellingRule{"Denomination", "denomination", denominationSpellingKey, capitalizeDenomination}
	// The mint: "Imprensa Nacional - Casa da Moeda (INCM)" and "(incm)" are
	// "Imprensa Nacional - Casa da Moeda" when most coins write that, and a
	// mint everyone has is written by its Portuguese name ("Austrian Mint"
	// is "Casa da Moeda da Áustria").
	mintSpelling = spellingRule{"Mint", "mint", mintSpellingKey, portugueseMintName}

	spellingRules = []spellingRule{denominationSpelling, mintSpelling}
)

func (rule spellingRule) of(coin *models.Coin) *string {
	if rule.field == "Mint" {
		return &coin.Mint
	}
	return &coin.Denomination
}

// writtenLikeOthers is value written the way the user's other items already
// write it, by rule: the spelling most of them have, or, when none has it,
// value as typed with its spaces tidied. exceptID leaves out the item being
// saved, so that editing it follows the others.
func writtenLikeOthers(db *gorm.DB, rule spellingRule, userID uint, value string, exceptID uint) (string, error) {
	typed := rule.finish(strings.Join(strings.Fields(value), " "))
	if typed == "" || userID == 0 {
		return typed, nil
	}
	var spellings []struct {
		Spelling string
		Count    int64
	}
	column := rule.column
	query := db.Model(&models.Coin{}).
		Select("TRIM("+column+") AS spelling, COUNT(*) AS count").
		Where("user_id = ? AND TRIM(COALESCE("+column+", '')) <> ''", userID)
	if exceptID != 0 {
		query = query.Where("id <> ?", exceptID)
	}
	if err := query.Group("TRIM(" + column + ")").Scan(&spellings).Error; err != nil {
		return "", err
	}
	key := rule.key(typed)
	best, bestCount := "", int64(0)
	for _, spelling := range spellings {
		if rule.key(spelling.Spelling) != key {
			continue
		}
		if best == "" || preferredSpelling(spelling.Spelling, spelling.Count, best, bestCount) {
			best, bestCount = spelling.Spelling, spelling.Count
		}
	}
	if best == "" {
		return typed, nil
	}
	return rule.finish(best), nil
}

// writeSpellingsLikeOthers writes a coin's face value and mint, before it is
// saved, the way the owner's other items write them.
func writeSpellingsLikeOthers(db *gorm.DB, coin *models.Coin) error {
	for _, rule := range spellingRules {
		value := rule.of(coin)
		written, err := writtenLikeOthers(db, rule, coin.UserID, *value, coin.ID)
		if err != nil {
			return err
		}
		*value = written
	}
	return nil
}

// writeColumnsSpellings does the same for the columns of a patch to coin
// that set its face value or its mint.
func writeColumnsSpellings(db *gorm.DB, coin *models.Coin, columns map[string]any) error {
	for _, rule := range spellingRules {
		for _, key := range []string{rule.column, rule.field} {
			value, ok := columns[key].(string)
			if !ok {
				continue
			}
			written, err := writtenLikeOthers(db, rule, coin.UserID, value, coin.ID)
			if err != nil {
				return err
			}
			columns[key] = written
		}
	}
	return nil
}

// UnifyDenominationSpellings writes each face value of a user's items the
// way most of them write it, its first letter a capital: "2 euro" beside "2
// Euros" becomes "2 Euro", "1 florim" "1 Florim". Only case, accents,
// plural and fractions differ ("de euro" stays). The items' update time is
// left alone. It returns how many items changed.
func (r *CoinRepository) UnifyDenominationSpellings() (int64, error) {
	return r.unifySpellings(denominationSpelling)
}

// UnifyMintSpellings writes each mint of a user's items the way most of them
// write it: "Imprensa Nacional - Casa da Moeda (INCM)" and "(incm)" become
// "Imprensa Nacional - Casa da Moeda" beside 113 of those. Only case,
// accents, punctuation and a short mint mark in brackets at the end differ;
// "Royal Mint (Tower Hill)" stays apart from "Royal Mint". The items' update
// time is left alone. It returns how many items changed.
func (r *CoinRepository) UnifyMintSpellings() (int64, error) {
	return r.unifySpellings(mintSpelling)
}

func (r *CoinRepository) unifySpellings(rule spellingRule) (int64, error) {
	type spelling struct {
		UserID   uint
		Spelling string
		Count    int64
	}
	column := rule.column
	var spellings []spelling
	err := r.db.Model(&models.Coin{}).
		Select("user_id, TRIM(" + column + ") AS spelling, COUNT(*) AS count").
		Where("TRIM(COALESCE(" + column + ", '')) <> ''").
		Group("user_id, TRIM(" + column + ")").
		Scan(&spellings).Error
	if err != nil {
		return 0, err
	}
	type group struct {
		userID uint
		key    string
	}
	groups := map[group][]spelling{}
	order := []group{}
	for _, s := range spellings {
		g := group{s.UserID, rule.key(s.Spelling)}
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], s)
	}
	var changed int64
	for _, g := range order {
		same := groups[g]
		sort.SliceStable(same, func(i, j int) bool {
			return preferredSpelling(same[i].Spelling, same[i].Count, same[j].Spelling, same[j].Count)
		})
		written := rule.finish(same[0].Spelling)
		for _, other := range same {
			if other.Spelling == written {
				continue
			}
			result := r.db.Model(&models.Coin{}).
				Where("user_id = ? AND TRIM("+column+") = ?", g.userID, other.Spelling).
				UpdateColumn(column, written)
			if result.Error != nil {
				return changed, result.Error
			}
			changed += result.RowsAffected
		}
	}
	return changed, nil
}
