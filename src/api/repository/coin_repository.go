package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CoinListFilters holds optional filters for listing coins.
type CoinListFilters struct {
	// Kind keeps the coins or the banknotes; every item when "".
	Kind     string
	Category string
	// Theme keeps the coins of one theme.
	Theme   string
	Era     string
	Country string
	// Period keeps the coins of one period ("República Portuguesa 1986–2001").
	Period string
	// Denomination keeps the coins of one face value, however each writes
	// it ("2 euro" keeps "2 Euros" too).
	Denomination string
	// Countries, when not nil, keeps only coins of these countries (none
	// when empty), e.g. the collection's extinct countries.
	Countries []string
	// IDs, when not nil, keeps only these coins (none when empty), e.g. the
	// ones still legal tender.
	IDs []uint
	// Repeated keeps the coins held more than once (a quantity above one).
	Repeated bool
	// Trade keeps the coins on the trade list: held more than once, or
	// offered to trade (ForTrade).
	Trade bool
	// Ungraded keeps the coins without a grade.
	Ungraded bool
	// Year, when not nil, keeps the coins of that year.
	Year         *int
	Presentation string
	Rarity       string
	Search       string
	Wishlist     *bool
	SetID        *uint
	SortField    string
	SortOrder    string
	Seed         *int // for SortField == "random"; deterministic per-seed shuffle
	Page         int
	Limit        int
}

// OwnedCoinFilters are lightweight scoped filters used by collection chat tools.
type OwnedCoinFilters struct {
	Category      string
	Material      string
	Era           string
	Ruler         string
	Wishlist      *bool
	Search        string
	MissingFields []string
}

// CategoryCount holds a category name and its coin count.
type CategoryCount struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// ThemeCount holds a theme and its coin count.
type ThemeCount struct {
	Theme string `json:"theme" example:"Sport"`
	Count int64  `json:"count" example:"12"`
	// Coins and Banknotes split Count by kind (in the statistics only).
	Coins     int64 `json:"coins,omitempty"`
	Banknotes int64 `json:"banknotes,omitempty"`
}

// MaterialCount holds a material name and its coin count.
type MaterialCount struct {
	Material string `json:"material"`
	Count    int64  `json:"count"`
}

// GradeCount holds a grade and its coin count.
type GradeCount struct {
	Grade string `json:"grade"`
	Count int64  `json:"count"`
}

// EraCount holds an era and its coin count.
type EraCount struct {
	Era   string `json:"era"`
	Count int64  `json:"count"`
	// Coins and Banknotes split Count by kind (in the statistics only).
	Coins     int64 `json:"coins,omitempty"`
	Banknotes int64 `json:"banknotes,omitempty"`
}

// MonetarySystemCount is how many coins a monetary system has.
type MonetarySystemCount struct {
	MonetarySystem string `json:"monetarySystem"`
	Count          int64  `json:"count"`
}

// RulerCount holds a ruler name and its coin count.
type RulerCount struct {
	Ruler string `json:"ruler"`
	Count int64  `json:"count"`
}

// RulerCountryCount is a ruler (or regime) of one country, as written on the
// coins, and how many coins of the collection are of it.
type RulerCountryCount struct {
	Ruler   string `json:"ruler" example:"Terceira República"`
	Country string `json:"country" example:"Portugal"`
	Count   int64  `json:"count" example:"119"`
}

// PriceRange holds a price range label and its coin count.
type PriceRange struct {
	Range string `json:"range"`
	Count int64  `json:"count"`
}

// ValueSummary holds aggregate value metrics.
type ValueSummary struct {
	TotalPurchasePrice float64 `json:"totalPurchasePrice"`
	TotalCurrentValue  float64 `json:"totalCurrentValue"`
	AvgPurchasePrice   float64 `json:"avgPurchasePrice"`
	AvgCurrentValue    float64 `json:"avgCurrentValue"`
}

// CollectionStats holds all aggregate statistics for a user's collection.
type CollectionStats struct {
	TotalCoins    int64           `json:"totalCoins"`
	TotalWishlist int64           `json:"totalWishlist"`
	ByCategory    []CategoryCount `json:"byCategory"`
	// ByTheme counts the coins of each theme (those without one left out).
	ByTheme    []ThemeCount    `json:"byTheme"`
	ByMaterial []MaterialCount `json:"byMaterial"`
	ByGrade    []GradeCount    `json:"byGrade"`
	ByEra      []EraCount      `json:"byEra"`
	// ByPeriod counts the coins of each period of each country, most first
	// (banknotes have none).
	ByPeriod []CountryPeriodCount `json:"byPeriod"`
	// ByMonetarySystem counts the coins of each monetary system, most first.
	ByMonetarySystem []MonetarySystemCount `json:"byMonetarySystem"`
	ByRuler          []RulerCount          `json:"byRuler"`
	ByPriceRange     []PriceRange          `json:"byPriceRange"`
	Values           ValueSummary          `json:"values"`
	// ByDecade counts the coins of each decade they were issued in (1990
	// for 1990–1999; negative before Christ), oldest first.
	ByDecade []DecadeCount `json:"byDecade"`
	// Rulers counts the coins of every ruler, each of its country (the same
	// name in two countries is two rulers), most first.
	Rulers []RulerCountryCount `json:"rulers"`
}

// DecadeCount holds a decade and how many coins were issued in it.
type DecadeCount struct {
	Decade int   `json:"decade" example:"1990"`
	Count  int64 `json:"count" example:"75"`
}

// CountryPeriodCount is how many coins a period of a country has.
type CountryPeriodCount struct {
	Country string `json:"country" example:"Portugal"`
	Period  string `json:"period" example:"República Portuguesa 1986–2001"`
	Count   int64  `json:"count" example:"48"`
}

// DistributionCell holds a single cell in the era × theme heat map, or the
// period × theme one: then Era is empty, and Period and its Country say the
// row.
type DistributionCell struct {
	Era     string `json:"era"`
	Period  string `json:"period,omitempty"`
	Country string `json:"country,omitempty"`
	Theme   string `json:"theme"`
	Count   int    `json:"count"`
}

// CoinRepository encapsulates all coin-related database operations.
type CoinRepository struct {
	db *gorm.DB
}

// NewCoinRepository creates a new CoinRepository.
func NewCoinRepository(db *gorm.DB) *CoinRepository {
	return &CoinRepository{db: db}
}

// WithTx returns a shallow copy of the repository that uses tx for all queries.
func (r *CoinRepository) WithTx(tx *gorm.DB) *CoinRepository {
	return &CoinRepository{db: tx}
}

// DB exposes the underlying *gorm.DB so callers can create transactions.
func (r *CoinRepository) DB() *gorm.DB {
	return r.db
}

func omitCoinRelationships(db *gorm.DB) *gorm.DB {
	return db.Omit("Sets")
}

func applyOwnedFilterConditions(query *gorm.DB, filters OwnedCoinFilters) *gorm.DB {
	if filters.Category != "" {
		query = query.Where("category = ?", filters.Category)
	}
	if filters.Material != "" {
		query = query.Where("material = ?", filters.Material)
	}
	if filters.Era != "" {
		query = query.Where("era = ?", filters.Era)
	}
	if filters.Ruler != "" {
		query = query.Where("LOWER(ruler) LIKE LOWER(?)", "%"+filters.Ruler+"%")
	}
	if filters.Wishlist != nil {
		query = query.Where("is_wishlist = ?", *filters.Wishlist)
	}
	if filters.Search != "" {
		term := "%" + strings.TrimSpace(filters.Search) + "%"
		query = query.Where(
			"name LIKE ? OR denomination LIKE ? OR ruler LIKE ? OR notes LIKE ?",
			term, term, term, term,
		)
	}
	missingConditions := make([]string, 0, len(filters.MissingFields))
	for _, field := range filters.MissingFields {
		if condition, ok := ownedMissingFieldConditions[field]; ok {
			missingConditions = append(missingConditions, "("+condition+")")
		}
	}
	if len(missingConditions) > 0 {
		query = query.Where(strings.Join(missingConditions, " OR "))
	}
	return query
}

var ownedMissingFieldConditions = map[string]string{
	"denomination":  "denomination = ''",
	"ruler":         "ruler = ''",
	"era":           "era = ''",
	"theme":         "theme = ''",
	"mint":          "mint = ''",
	"mintLocation":  "mint_location_id IS NULL",
	"material":      "material = '' OR material = 'Other'",
	"weightGrams":   "weight_grams IS NULL OR weight_grams <= 0",
	"diameterMm":    "diameter_mm IS NULL OR diameter_mm <= 0",
	"grade":         "grade = ''",
	"purchasePrice": "purchase_price IS NULL",
	"currentValue":  "current_value IS NULL",
	"purchaseDate":  "purchase_date IS NULL",
	"notes":         "notes = ''",
	"referenceUrl":  "reference_url = ''",
	"referenceText": "reference_text = ''",
}

var allowedSortFields = map[string]string{
	"created_at":    "created_at",
	"updated_at":    "updated_at",
	"current_value": "current_value",
	"purchase_date": "purchase_date",
	"name":          "name",
	"quantity":      "quantity",
}

// nullableSortFields are the sort fields a coin may lack.
var nullableSortFields = map[string]bool{"current_value": true, "purchase_date": true}

var searchFields = []string{
	"name", "denomination", "ruler", "era", "mint",
	"obverse_inscription", "reverse_inscription", "notes", "rarity_rating", "country",
	// Banknotes: a serial number, its series and signatories.
	"serial_number", "series", "signatures",
}

// List returns a paginated, filtered list of coins for a user.
// listQuery is the user's coins the filters keep (not paged or sorted),
// shared by List and ListIDs.
func (r *CoinRepository) listQuery(userID uint, filters CoinListFilters) (*gorm.DB, error) {
	query := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(filters.Kind))

	if filters.Category != "" {
		query = query.Where("category = ?", filters.Category)
	}
	if filters.Theme != "" {
		query = query.Where("theme = ?", filters.Theme)
	}
	if filters.IDs != nil {
		if len(filters.IDs) == 0 {
			query = query.Where("1 = 0")
		} else {
			query = query.Where("coins.id IN ?", filters.IDs)
		}
	}
	if filters.Countries != nil {
		if len(filters.Countries) == 0 {
			query = query.Where("1 = 0")
		} else {
			query = query.Where("TRIM(country) IN ?", filters.Countries)
		}
	}
	if filters.Country != "" {
		query = query.Where("country = ?", filters.Country)
	}
	if filters.Period != "" {
		query = query.Where("period = ?", filters.Period)
	}
	if denomination := strings.TrimSpace(filters.Denomination); denomination != "" {
		written, err := r.denominationsWrittenAs(userID, filters.Kind, denomination)
		if err != nil {
			return nil, err
		}
		query = query.Where("TRIM(denomination) IN ?", written)
	}
	if filters.Presentation != "" {
		query = query.Where("presentation = ?", filters.Presentation)
	}
	if filters.Repeated {
		query = query.Where("quantity > 1")
	}
	if filters.Trade {
		query = query.Where(tradeListSQL)
	}
	if filters.Ungraded {
		query = query.Where("TRIM(COALESCE(grade, '')) = ''")
	}
	if filters.Year != nil {
		query = query.Where("year = ?", *filters.Year)
	}
	if filters.Rarity != "" {
		query = query.Where("rarity = ?", filters.Rarity)
	}
	if filters.Era != "" {
		query = query.Where("era = ?", filters.Era)
	}
	if filters.Wishlist != nil {
		query = query.Where("is_wishlist = ?", *filters.Wishlist)
	}
	if filters.SetID != nil {
		query = query.Where("id IN (SELECT coin_id FROM coin_set_memberships WHERE set_id = ?)", *filters.SetID)
	}
	if filters.Search != "" {
		term := "%" + filters.Search + "%"
		sub := r.db.Where("name LIKE ?", term)
		for _, f := range searchFields[1:] {
			sub = sub.Or(f+" LIKE ?", term)
		}
		query = query.Where(sub)
	}

	return query, nil
}

func (r *CoinRepository) List(userID uint, filters CoinListFilters) ([]models.Coin, int64, error) {
	query, err := r.listQuery(userID, filters)
	if err != nil {
		return nil, 0, err
	}
	query = query.Preload("Images").Preload("Sets").Preload("References").Preload("MintLocation")

	var total int64
	if err := query.Model(&models.Coin{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	var coins []models.Coin

	// Seeded deterministic random sort: same seed produces the same order across pages.
	// Hash mixes id with the seed and Knuth's golden-ratio multiplier (2654435761) so
	// the modulo wraps for every row, producing a true permutation. Without the large
	// multiplier, `id*seed + seed` is monotonic in id and degenerates to insertion
	// order. abs() protects against any 64-bit overflow.
	// Seed is bound via %d after being validated by strconv.Atoi in the handler — safe
	// from SQL injection. Note: gorm.Expr placeholders inside Order() are silently
	// dropped by this GORM build, so the int is formatted directly into the SQL.
	if filters.SortField == "random" && filters.Seed != nil {
		seed := *filters.Seed
		orderExpr := fmt.Sprintf("abs((id * 2654435761) + (id * %d) + %d) %% 1000000", seed, seed)
		if err := query.Order(orderExpr).Offset(offset).Limit(limit).Find(&coins).Error; err != nil {
			return nil, 0, err
		}
		return coins, total, nil
	}

	col, ok := allowedSortFields[filters.SortField]
	if !ok {
		col = "updated_at"
	}
	order := filters.SortOrder
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	// The coins without a value (or a purchase date) come last either way,
	// not first from the cheapest; coins alike keep one order from page to
	// page.
	if nullableSortFields[col] {
		query = query.Order(col + " IS NULL")
	}
	if err := query.
		Order(clause.OrderByColumn{
			Column: clause.Column{Name: col},
			Desc:   order != "asc",
		}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: order != "asc"}).
		Offset(offset).
		Limit(limit).
		Find(&coins).Error; err != nil {
		return nil, 0, err
	}
	return coins, total, nil
}

// ListIDs is the ids of the user's coins the filters keep (the first limit
// of them, by id), and how many there are in all: to select every coin a
// search finds, not only one page.
func (r *CoinRepository) ListIDs(userID uint, filters CoinListFilters, limit int) ([]uint, int64, error) {
	query, err := r.listQuery(userID, filters)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	ids := []uint{}
	err = query.Order("coins.id").Limit(limit).Pluck("coins.id", &ids).Error
	return ids, total, err
}

// FindByID returns a single coin owned by the user, with images preloaded.
func (r *CoinRepository) FindByID(id uint, userID uint) (*models.Coin, error) {
	var coin models.Coin
	err := r.db.Scopes(OwnedByID(id, userID)).Preload("Images").Preload("Sets").Preload("References").Preload("MintLocation").First(&coin).Error
	if err != nil {
		return nil, err
	}
	return &coin, nil
}

// CoinsForPeriods lists every user's coins (not banknotes) with what their
// period is worked out from: country, year, monetary system, notes and
// catalogue references.
func (r *CoinRepository) CoinsForPeriods() ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Select("id", "user_id", "kind", "country", "year", "monetary_system", "notes", "period").
		Where("kind <> ?", models.CoinKindBanknote).
		Preload("References").Order("id").Find(&coins).Error
	return coins, err
}

// FindOwnedByNameCandidates returns up to limit owned coins with name matches.
func (r *CoinRepository) FindOwnedByNameCandidates(userID uint, name string, limit int) ([]models.Coin, error) {
	if limit < 1 {
		limit = 5
	}
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(OwnedBy(userID)).
		Where("LOWER(name) LIKE LOWER(?)", "%"+strings.TrimSpace(name)+"%").
		Order("name ASC").
		Limit(limit).
		Find(&coins).Error
	return coins, err
}

// ListOwnedByFilters returns owner-scoped coins filtered for collection chat queries.
func (r *CoinRepository) ListOwnedByFilters(userID uint, filters OwnedCoinFilters, limit int) ([]models.Coin, error) {
	if limit < 1 {
		limit = 5
	}
	var coins []models.Coin
	query := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID))
	query = applyOwnedFilterConditions(query, filters)
	err := query.
		Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true}).
		Limit(limit).
		Find(&coins).Error
	return coins, err
}

// CountOwnedByFilters counts owner-scoped coins matching collection chat filters.
func (r *CoinRepository) CountOwnedByFilters(userID uint, filters OwnedCoinFilters) (int64, error) {
	var count int64
	query := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID))
	query = applyOwnedFilterConditions(query, filters)
	err := query.Count(&count).Error
	return count, err
}

// TopOwnedByCurrentValue returns the top N active collection coins by current value.
func (r *CoinRepository) TopOwnedByCurrentValue(userID uint, limit int) ([]models.Coin, error) {
	if limit < 1 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID)).
		Where("current_value IS NOT NULL").
		Order(clause.OrderByColumn{Column: clause.Column{Name: "current_value"}, Desc: true}).
		Limit(limit).
		Find(&coins).Error
	return coins, err
}

// ListWithoutTheme lists userID's collection items (coins and banknotes, not
// the wishlist) that have no theme, with what tells one: the name, face
// value and sides' descriptions; oldest first.
func (r *CoinRepository) ListWithoutTheme(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID)).
		Select("id", "kind", "name", "denomination", "country", "year", "theme", "obverse_description", "reverse_description").
		Where("TRIM(COALESCE(theme, '')) = ''").
		Order("id").
		Find(&coins).Error
	return coins, err
}

// ListForMonetarySystems lists the user's collection (not the wishlist),
// with what a monetary system is told by: its country, year, face value and
// Numista link, to suggest one to the items that have none.
func (r *CoinRepository) ListForMonetarySystems(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Model(&models.Coin{}).
		Scopes(ActiveCollection(userID)).
		Select("id", "kind", "name", "denomination", "country", "year", "monetary_system").
		Preload("References").
		Order("id").
		Find(&coins).Error
	return coins, err
}

// Create inserts a new coin, its face value and mint written the way the
// user's other items write them and linked to the mint location its mint
// names, and returns it with images preloaded.
func (r *CoinRepository) Create(coin *models.Coin) error {
	if err := writeSpellingsLikeOthers(r.db, coin); err != nil {
		return err
	}
	if err := linkMintLocation(r.db, coin); err != nil {
		return err
	}
	if err := r.db.Omit("References").Create(coin).Error; err != nil {
		return err
	}

	return r.db.Preload("Images").Preload("References").Preload("MintLocation").First(coin, coin.ID).Error
}

// Update applies a scalar patch to an existing coin and reloads read associations.
// When selectFields are supplied, only those fields are persisted, including
// explicit zero values; relationship changes stay on their dedicated paths.
// A face value or mint it sets is written the way the user's other items
// write it, and a mint written with no mint location is linked to the one
// it names.
func (r *CoinRepository) Update(existing *models.Coin, updates *models.Coin, selectFields ...string) error {
	writes := func(field string) bool {
		if len(selectFields) == 0 {
			return true
		}
		for _, selected := range selectFields {
			if strings.EqualFold(selected, field) {
				return true
			}
		}
		return false
	}
	// Without selectFields only the fields that are set are saved.
	for _, rule := range spellingRules {
		value := rule.of(updates)
		if !writes(rule.field) || (len(selectFields) == 0 && *value == "") {
			continue
		}
		written, err := writtenLikeOthers(r.db, rule, existing.UserID, *value, existing.ID)
		if err != nil {
			return err
		}
		*value = written
	}
	if writes("Mint") && updates.Mint != "" {
		location := existing.MintLocationID
		if writes("MintLocationID") && (len(selectFields) > 0 || updates.MintLocationID != nil) {
			location = updates.MintLocationID
		}
		country := existing.Country
		if writes("Country") && updates.Country != "" {
			country = updates.Country
		}
		if location == nil {
			linked := models.Coin{UserID: existing.UserID, Mint: updates.Mint, Country: country}
			if err := linkMintLocation(r.db, &linked); err != nil {
				return err
			}
			if linked.MintLocationID != nil {
				updates.MintLocationID = linked.MintLocationID
				if len(selectFields) > 0 && !writes("MintLocationID") {
					selectFields = append(selectFields, "MintLocationID")
				}
			}
		}
	}
	// Relationship changes are managed through dedicated tag/set methods.
	// Coin sets require explicit membership writes because AddedAt is NOT NULL.
	query := omitCoinRelationships(r.db.Model(existing))
	if len(selectFields) > 0 {
		query = query.Select(selectFields)
	}
	if err := query.Updates(updates).Error; err != nil {
		return err
	}
	return r.db.Preload("Images").Preload("References").Preload("MintLocation").First(existing, existing.ID).Error
}

// UpdateField updates one explicit column without syncing loaded associations.
func (r *CoinRepository) UpdateField(coin *models.Coin, field string, value interface{}) error {
	columns := map[string]any{field: value}
	if err := writeColumnsSpellings(r.db, coin, columns); err != nil {
		return err
	}
	value = columns[field]
	if err := omitCoinRelationships(r.db.Model(coin)).Update(field, value).Error; err != nil {
		return err
	}
	return r.db.Preload("Images").Preload("References").Preload("MintLocation").First(coin, coin.ID).Error
}

// UpdateFields updates multiple explicit columns, including zero/nil values, without syncing loaded associations.
func (r *CoinRepository) UpdateFields(coin *models.Coin, updates map[string]interface{}) error {
	if err := writeColumnsSpellings(r.db, coin, updates); err != nil {
		return err
	}
	if err := omitCoinRelationships(r.db.Model(coin)).Updates(updates).Error; err != nil {
		return err
	}
	return r.db.Preload("Images").Preload("References").Preload("MintLocation").First(coin, coin.ID).Error
}

// Delete removes a coin and all associated data (images, journals, value
// history) in a single transaction. Returns rows affected for the coin delete.
func (r *CoinRepository) Delete(id uint, userID uint) (int64, error) {
	var rowsAffected int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var err error
		rowsAffected, err = r.WithTx(tx).DeleteInTx(id, userID)
		return err
	})
	return rowsAffected, err
}

func (r *CoinRepository) DeleteInTx(id uint, userID uint) (int64, error) {
	var owned int64
	if err := r.db.Model(&models.Coin{}).Scopes(OwnedByID(id, userID)).Count(&owned).Error; err != nil {
		return 0, err
	}
	if owned == 0 {
		return 0, nil
	}
	// Rows pointing at the coin go first: SQLite enforces the foreign keys of
	// images and catalogue references, so deleting the coin before them fails.
	for _, model := range []interface{}{&models.CoinImage{}, &models.CoinReference{}, &models.CoinJournal{}, &models.CoinValueHistory{}, &models.AvailabilityResult{}} {
		if err := r.db.Where("coin_id = ?", id).Delete(model).Error; err != nil {
			return 0, err
		}
	}
	result := r.db.Scopes(OwnedByID(id, userID)).Delete(&models.Coin{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// BulkDelete removes multiple coins and all associated data in a single transaction.
func (r *CoinRepository) BulkDelete(coinIDs []uint, userID uint) (int64, error) {
	var rowsAffected int64
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var err error
		rowsAffected, err = r.WithTx(tx).BulkDeleteInTx(coinIDs, userID)
		return err
	})
	return rowsAffected, err
}

func (r *CoinRepository) BulkDeleteInTx(coinIDs []uint, userID uint) (int64, error) {
	var ownedIDs []uint
	if err := r.db.Model(&models.Coin{}).Where("id IN ? AND user_id = ?", coinIDs, userID).Pluck("id", &ownedIDs).Error; err != nil {
		return 0, err
	}
	if len(ownedIDs) == 0 {
		return 0, nil
	}
	// Dependent rows first, as in DeleteInTx.
	for _, model := range []interface{}{&models.CoinImage{}, &models.CoinReference{}, &models.CoinJournal{}, &models.CoinValueHistory{}, &models.AvailabilityResult{}} {
		if err := r.db.Where("coin_id IN ?", ownedIDs).Delete(model).Error; err != nil {
			return 0, err
		}
	}
	result := r.db.Where("id IN ? AND user_id = ?", ownedIDs, userID).Delete(&models.Coin{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// GetByIDs returns coins matching the given IDs for the given user.
func (r *CoinRepository) GetByIDs(coinIDs []uint, userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Where("id IN ? AND user_id = ?", coinIDs, userID).
		Preload("Images").Preload("References").Preload("MintLocation").Find(&coins).Error
	return coins, err
}

// GetStats returns aggregate collection statistics for a user: of every
// item, or only of the coins or the banknotes (kind, see models.CoinKind…).
func (r *CoinRepository) GetStats(userID uint, kind string) (*CollectionStats, error) {
	stats := &CollectionStats{}
	active := ActiveCollection(userID)
	ofKind := OfKind(kind)

	r.db.Model(&models.Coin{}).Scopes(ofKind).Scopes(active).Count(&stats.TotalCoins)
	r.db.Model(&models.Coin{}).Scopes(ofKind).Where("user_id = ? AND is_wishlist = ?", userID, true).Count(&stats.TotalWishlist)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("category, count(*) as count").
		Scopes(active).Group("category").
		Scan(&stats.ByCategory)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("theme, count(*) as count, "+
			"SUM(CASE WHEN kind = ? THEN 1 ELSE 0 END) AS banknotes, "+
			"SUM(CASE WHEN kind = ? THEN 0 ELSE 1 END) AS coins", models.CoinKindBanknote, models.CoinKindBanknote).
		Where("user_id = ? AND is_wishlist = ? AND theme <> ''", userID, false).
		Group("theme").Order("count DESC, theme").
		Scan(&stats.ByTheme)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("material, count(*) as count").
		Scopes(active).Group("material").
		Scan(&stats.ByMaterial)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("grade, count(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND grade != ''", userID, false).
		Group("grade").Order("count DESC").
		Scan(&stats.ByGrade)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("era, count(*) as count, "+
			"SUM(CASE WHEN kind = ? THEN 1 ELSE 0 END) AS banknotes, "+
			"SUM(CASE WHEN kind = ? THEN 0 ELSE 1 END) AS coins", models.CoinKindBanknote, models.CoinKindBanknote).
		Where("user_id = ? AND is_wishlist = ? AND era != ''", userID, false).
		Group("era").Order("count DESC").
		Scan(&stats.ByEra)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("country, period, count(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND period != ''", userID, false).
		Group("country, period").Order("count DESC, country, period").
		Scan(&stats.ByPeriod)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("monetary_system, count(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND monetary_system != ''", userID, false).
		Group("monetary_system").Order("count DESC, monetary_system").
		Scan(&stats.ByMonetarySystem)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("ruler, count(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND ruler != ''", userID, false).
		Group("ruler").Order("count DESC").Limit(10).
		Scan(&stats.ByRuler)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("ruler, COALESCE(TRIM(country), '') AS country, count(*) AS count").
		Where("user_id = ? AND is_wishlist = ? AND ruler != ''", userID, false).
		Group("ruler, COALESCE(TRIM(country), '')").Order("count DESC, ruler, country").
		Scan(&stats.Rulers)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select(`CASE
			WHEN purchase_price < 50 THEN 'Under $50'
			WHEN purchase_price >= 50 AND purchase_price < 200 THEN '$50 - $200'
			WHEN purchase_price >= 200 AND purchase_price < 500 THEN '$200 - $500'
			WHEN purchase_price >= 500 AND purchase_price < 1000 THEN '$500 - $1K'
			ELSE '$1K+'
		END as `+"`range`"+`, count(*) as count`).
		Where("user_id = ? AND is_wishlist = ? AND purchase_price IS NOT NULL", userID, false).
		Group("`range`").
		Scan(&stats.ByPriceRange)

	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("COALESCE(SUM(purchase_price), 0) as total_purchase_price, COALESCE(SUM(current_value), 0) as total_current_value, COALESCE(AVG(purchase_price), 0) as avg_purchase_price, COALESCE(AVG(current_value), 0) as avg_current_value").
		Scopes(active).
		Scan(&stats.Values)

	// Integer division rounds toward zero: 1995 → 1990, -45 → -40.
	r.db.Model(&models.Coin{}).Scopes(ofKind).
		Select("(year / 10) * 10 AS decade, count(*) AS count").
		Scopes(active).Where("year IS NOT NULL").
		Group("decade").Order("decade").
		Scan(&stats.ByDecade)

	return stats, nil
}

// CoinMetalRow is a collection coin that may be of a precious metal: its
// material, weight and quantity, and its Numista type, whose composition
// may say how fine the metal is.
type CoinMetalRow struct {
	CoinID        uint
	Material      string
	WeightGrams   float64
	Quantity      int64
	NumistaTypeID string
}

// CollectionMetalRows lists the user's collection coins (not the
// wishlist's) of gold, silver or billon whose weight is known.
func (r *CoinRepository) CollectionMetalRows(userID uint) ([]CoinMetalRow, error) {
	var rows []CoinMetalRow
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID)).
		Select(`coins.id AS coin_id, material, weight_grams, `+coinQuantitySQL+` AS quantity,
			COALESCE((SELECT TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1), '') AS numista_type_id`).
		Where("material IN ? AND weight_grams > 0", []string{string(models.MaterialGold), string(models.MaterialSilver), string(models.MaterialBillon)}).
		Order("coins.id").Scan(&rows).Error
	return rows, err
}

// GetPeriodDistribution returns period × theme counts for the heat map:
// each period of each country with the themes of its coins (of every item,
// or only of one kind).
func (r *CoinRepository) GetPeriodDistribution(userID uint, kind string) ([]DistributionCell, error) {
	var cells []DistributionCell
	err := r.db.Model(&models.Coin{}).Scopes(OfKind(kind)).
		Select("country, period, theme, COUNT(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND period != '' AND theme != ''", userID, false).
		Group("country, period, theme").
		Order("country, period, theme").
		Scan(&cells).Error
	return cells, err
}

// bulkColumns are the columns BulkSetColumn may set.
var bulkColumns = map[string]bool{"grade": true, "theme": true, "rarity": true, "presentation": true, "monetary_system": true, "mint": true, "denomination": true, "country": true, "material": true}

// BulkSetColumn sets one column (the grade, theme, rarity, presentation,
// monetary system, mint, face value, country or material) of the user's coins among coinIDs to value, and
// returns how many changed: a coin that has it already, or is another
// user's, is left alone. A mint links each coin to the mint location it
// names, as a coin saved with it is.
func (r *CoinRepository) BulkSetColumn(coinIDs []uint, userID uint, column, value string) (int64, error) {
	if !bulkColumns[column] {
		return 0, fmt.Errorf("column %q cannot be set in bulk", column)
	}
	if column == "mint" {
		return r.bulkSetMint(coinIDs, userID, value)
	}
	result := r.db.Model(&models.Coin{}).
		Where("id IN ? AND user_id = ? AND COALESCE("+column+", '') <> ?", coinIDs, userID, value).
		Update(column, value)
	return result.RowsAffected, result.Error
}

// BulkColumnValues reads one column bulk actions set (see bulkColumns, or
// "for_trade", as "true" or "false") of the user's coins among coinIDs, by
// coin id; another user's coins are left out.
func (r *CoinRepository) BulkColumnValues(coinIDs []uint, userID uint, column string) (map[uint]string, error) {
	values := make(map[uint]string, len(coinIDs))
	if len(coinIDs) == 0 {
		return values, nil
	}
	query := r.db.Model(&models.Coin{}).Where("id IN ? AND user_id = ?", coinIDs, userID)
	if column == "for_trade" {
		var rows []struct {
			ID       uint
			ForTrade bool
		}
		err := query.Select("id, for_trade").Scan(&rows).Error
		for _, row := range rows {
			values[row.ID] = fmt.Sprint(row.ForTrade)
		}
		return values, err
	}
	if !bulkColumns[column] {
		return nil, fmt.Errorf("column %q cannot be set in bulk", column)
	}
	var rows []struct {
		ID    uint
		Value string
	}
	err := query.Select("id, COALESCE(" + column + ", '') AS value").Scan(&rows).Error
	for _, row := range rows {
		values[row.ID] = row.Value
	}
	return values, err
}

// BulkSetForTrade offers the user's collection coins among coinIDs to trade
// (or stops offering them), and returns how many changed: a coin already so,
// another user's, or on the wishlist is left alone.
func (r *CoinRepository) BulkSetForTrade(coinIDs []uint, userID uint, forTrade bool) (int64, error) {
	result := r.db.Model(&models.Coin{}).
		Where("id IN ? AND user_id = ? AND is_wishlist = ? AND for_trade <> ?", coinIDs, userID, false, forTrade).
		Update("for_trade", forTrade)
	return result.RowsAffected, result.Error
}

// GetDistribution returns era × theme cross-tabulation counts for the heat map.
func (r *CoinRepository) GetDistribution(userID uint, kind string) ([]DistributionCell, error) {
	var cells []DistributionCell
	err := r.db.Model(&models.Coin{}).Scopes(OfKind(kind)).
		Select("era, theme, COUNT(*) as count").
		Where("user_id = ? AND is_wishlist = ? AND era != '' AND theme != ''", userID, false).
		Group("era, theme").
		Order("era, theme").
		Scan(&cells).Error
	return cells, err
}

// validSuggestionColumns is the allowlist of columns permitted in Suggestions queries.
var validSuggestionColumns = map[string]bool{
	"name":              true,
	"denomination":      true,
	"ruler":             true,
	"era":               true,
	"purchase_location": true,
}

// Suggestions returns distinct values for an autocomplete field.
func (r *CoinRepository) Suggestions(userID uint, column string, q string) ([]string, error) {
	if !validSuggestionColumns[column] {
		return nil, fmt.Errorf("invalid suggestion column: %s", column)
	}

	var values []string
	query := r.db.Model(&models.Coin{}).
		Where("user_id = ? AND "+column+" != ''", userID).
		Distinct(column).
		Order(column)

	if q != "" {
		query = query.Where(column+" LIKE ?", "%"+q+"%")
	}

	err := query.Limit(20).Pluck(column, &values).Error
	return values, err
}

// GetWishlistWithURLs returns wishlist coins with a non-empty ReferenceURL for a user.
func (r *CoinRepository) GetWishlistWithURLs(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Scopes(OwnedBy(userID)).
		Where("is_wishlist = ? AND reference_url != ''", true).
		Preload("Images").
		Find(&coins).Error
	return coins, err
}

// GetAllWishlistWithURLs returns all users' wishlist coins with a non-empty ReferenceURL.
func (r *CoinRepository) GetAllWishlistWithURLs() ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Where("is_wishlist = ? AND reference_url != ''", true).
		Preload("Images").
		Find(&coins).Error
	return coins, err
}

// GetAllWishlistUserIDs returns the distinct user IDs of every owner with at least one
// wishlist coin, including owners whose wishlist coins have no reference URL (zero URLs).
// Used to fan out one child AvailabilityRun per owner for an admin/scheduled cycle, so an
// owner with zero checkable URLs still gets a terminal (zero-coin) run (FR-006).
func (r *CoinRepository) GetAllWishlistUserIDs() ([]uint, error) {
	var userIDs []uint
	err := r.db.Model(&models.Coin{}).
		Where("is_wishlist = ?", true).
		Distinct("user_id").
		Pluck("user_id", &userIDs).Error
	return userIDs, err
}

// UpdateListingStatus updates only the listing-check fields on a coin.
func (r *CoinRepository) UpdateListingStatus(coinID uint, status, reason string, checkedAt time.Time) error {
	return r.db.Model(&models.Coin{}).Where("id = ?", coinID).
		Updates(map[string]interface{}{
			"listing_status":       status,
			"listing_checked_at":   checkedAt,
			"listing_check_reason": reason,
		}).Error
}

// CoinExists checks if a coin exists for the given user.
func (r *CoinRepository) CoinExists(coinID uint, userID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Coin{}).Scopes(OwnedByID(coinID, userID)).Count(&count).Error
	return count > 0, err
}

// FindWishlistByReferenceURL returns an owned wishlist coin matching the exact source URL.
func (r *CoinRepository) FindWishlistByReferenceURL(userID uint, referenceURL string) (*models.Coin, error) {
	var coin models.Coin
	err := r.db.Scopes(OwnedBy(userID)).
		Where("is_wishlist = ? AND reference_url = ?", true, referenceURL).
		First(&coin).Error
	if err != nil {
		return nil, err
	}
	return &coin, nil
}

// RecordValueHistory creates a coin value history entry.
func (r *CoinRepository) RecordValueHistory(entry *models.CoinValueHistory) error {
	return r.db.Create(entry).Error
}

// CreateJournalEntry creates a journal entry for a coin.
func (r *CoinRepository) CreateJournalEntry(entry *models.CoinJournal) error {
	return r.db.Create(entry).Error
}

// FindMissingCountryWithNumista returns up to limit of the user's coins (or
// just coinID when non-zero) that have no country but are linked to a Numista
// type, plus how many such coins there are in total.
func (r *CoinRepository) FindMissingCountryWithNumista(userID, coinID uint, limit int) ([]models.Coin, int64, error) {
	query := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID)).
		Where("(country IS NULL OR country = '')").
		Where("id IN (SELECT coin_id FROM coin_references WHERE LOWER(catalog) = 'numista')")
	if coinID != 0 {
		query = query.Where("id = ?", coinID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var coins []models.Coin
	err := query.Preload("References").Order("id").Limit(limit).Find(&coins).Error
	return coins, total, err
}

// tradeListSQL keeps the coins on the trade list: held more than once, or
// offered to trade.
const tradeListSQL = "(quantity > 1 OR for_trade = 1)"

// ShareListCoins lists, with their photos and references, a user's coins
// and banknotes on the trade list (held more than once, or offered to
// trade), or those on the wishlist.
func (r *CoinRepository) ShareListCoins(userID uint, wishlist bool) ([]models.Coin, error) {
	coins := []models.Coin{}
	query := r.db.Scopes(OwnedBy(userID)).Where("is_wishlist = ?", wishlist)
	if !wishlist {
		query = query.Where(tradeListSQL)
	}
	err := query.Preload("Images").Preload("References").Order("id").Find(&coins).Error
	return coins, err
}

// UpdateCountry sets one coin's country.
func (r *CoinRepository) UpdateCountry(coinID uint, country string) error {
	return r.db.Model(&models.Coin{}).Where("id = ?", coinID).Update("country", country).Error
}

// FindNumistaLinkedCoins lists the user's coins and banknotes, collection
// and wishlist, that have a Numista catalogue reference, with their
// references, in id order.
func (r *CoinRepository) FindNumistaLinkedCoins(userID uint) ([]models.Coin, error) {
	var coins []models.Coin
	err := r.db.Scopes(OwnedBy(userID)).
		Where("id IN (SELECT coin_id FROM coin_references WHERE LOWER(TRIM(catalog)) = 'numista')").
		Preload("References").Order("id").Find(&coins).Error
	return coins, err
}

// UpdateCoinFields sets some fields of the user's coins, each coin's own
// columns, all or none. Coins the user does not own are left alone.
func (r *CoinRepository) UpdateCoinFields(userID uint, fields map[uint]map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		for coinID, columns := range fields {
			if len(columns) == 0 {
				continue
			}
			_, denomination := columns["denomination"]
			_, mint := columns["mint"]
			if denomination || mint {
				coin := models.Coin{}
				err := tx.Select("id", "user_id").Scopes(OwnedByID(coinID, userID)).First(&coin).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				if err := writeColumnsSpellings(tx, &coin, columns); err != nil {
					return err
				}
			}
			if err := tx.Model(&models.Coin{}).Scopes(OwnedByID(coinID, userID)).Updates(columns).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// CountryCount is how many coins the user has from one country.
type CountryCount struct {
	Country string `json:"country"`
	Count   int64  `json:"count"`
}

// CountryCounts lists the countries of the user's collection coins (not
// the wishlist's) of a kind ("" for all) with how many each has,
// alphabetically.
func (r *CoinRepository) CountryCounts(userID uint, kind string) ([]CountryCount, error) {
	var counts []CountryCount
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("country, COUNT(*) AS count").
		Where("country IS NOT NULL AND country <> '' AND is_wishlist = ?", false).
		Group("country").Order("country").Scan(&counts).Error
	return counts, err
}

// YearCount is a year and how many items are of it.
type YearCount struct {
	Year  int   `json:"year" example:"2024"`
	Count int64 `json:"count" example:"3"`
}

// WishlistFilters are what the wishlist can be filtered by: the countries
// of its items (alphabetically) and their years (the most recent first),
// each with how many items it has; and how many items it has in all.
type WishlistFilters struct {
	Total     int64          `json:"total" example:"12"`
	Countries []CountryCount `json:"countries"`
	Years     []YearCount    `json:"years"`
	// Coins and Banknotes are how many of each the whole wishlist has,
	// whichever kind the rest is of.
	Coins     int64 `json:"coins" example:"9"`
	Banknotes int64 `json:"banknotes" example:"3"`
}

// WishlistFilters lists the countries and years of the user's wishlist items
// of a kind (every item when kind is ""), and how many coins and banknotes it has.
func (r *CoinRepository) WishlistFilters(userID uint, kind string) (WishlistFilters, error) {
	filters := WishlistFilters{Countries: []CountryCount{}, Years: []YearCount{}}
	everything := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID)).Where("is_wishlist = ?", true)
	if err := everything.Session(&gorm.Session{}).Scopes(OfKind(models.CoinKindCoin)).Count(&filters.Coins).Error; err != nil {
		return filters, err
	}
	if err := everything.Session(&gorm.Session{}).Scopes(OfKind(models.CoinKindBanknote)).Count(&filters.Banknotes).Error; err != nil {
		return filters, err
	}
	wishlist := everything.Session(&gorm.Session{}).Scopes(OfKind(kind))
	if err := wishlist.Session(&gorm.Session{}).Count(&filters.Total).Error; err != nil {
		return filters, err
	}
	if err := wishlist.Session(&gorm.Session{}).Select("country, COUNT(*) AS count").
		Where("country IS NOT NULL AND country <> ''").Group("country").Order("country").
		Scan(&filters.Countries).Error; err != nil {
		return filters, err
	}
	err := wishlist.Session(&gorm.Session{}).Select("year, COUNT(*) AS count").
		Where("year IS NOT NULL").Group("year").Order("year DESC").
		Scan(&filters.Years).Error
	return filters, err
}

// PeriodCount is a period of a country's coins, how many coins it has and
// the years they span.
type PeriodCount struct {
	Period   string `json:"period" example:"República Portuguesa 1986–2001"`
	Count    int64  `json:"count"`
	FromYear *int   `json:"fromYear,omitempty"`
	ToYear   *int   `json:"toYear,omitempty"`
}

// PeriodCounts lists the periods of a country's collection coins (not the
// wishlist), with how many coins each has and the years they span.
func (r *CoinRepository) PeriodCounts(userID uint, kind, country string) ([]PeriodCount, error) {
	var counts []PeriodCount
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("period, COUNT(*) AS count, MIN(year) AS from_year, MAX(year) AS to_year").
		Where("country = ? AND period <> '' AND is_wishlist = ?", country, false).
		Group("period").Scan(&counts).Error
	return counts, err
}

// DenominationCount is a face value of the collection and how many coins have it.
type DenominationCount struct {
	Denomination string `json:"denomination"`
	Count        int64  `json:"count"`
}

// DenominationCounts lists the face values of the user's collection coins
// (not the wishlist's) of a kind ("" for every item), by unit and amount
// (1, 2, 2½, 5, 10 Euro together; see denominationOrder).
// A face value written in more than one way ("2 euro", "2 Euros") is listed
// once, as most of its coins write it.
func (r *CoinRepository) DenominationCounts(userID uint, kind string) ([]DenominationCount, error) {
	var counts []DenominationCount
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("TRIM(denomination) AS denomination, COUNT(*) AS count").
		Where("TRIM(COALESCE(denomination, '')) <> '' AND is_wishlist = ?", false).
		Group("TRIM(denomination)").Order("count DESC, denomination").Scan(&counts).Error
	if err != nil {
		return nil, err
	}
	return mergeDenominations(counts), nil
}

// EraCounts lists the eras of the user's collection coins (not the
// wishlist's) of one kind (every item when kind is ""), with how many each
// has, the most first.
func (r *CoinRepository) EraCounts(userID uint, kind string) ([]EraCount, error) {
	var counts []EraCount
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("era, COUNT(*) AS count").
		Where("COALESCE(era, '') <> '' AND is_wishlist = ?", false).
		Group("era").Order("count DESC, era").Scan(&counts).Error
	return counts, err
}

// ThemeCounts lists the themes of the user's collection coins (not the
// wishlist's) of one kind ("" for every item), the most common first.
func (r *CoinRepository) ThemeCounts(userID uint, kind string) ([]ThemeCount, error) {
	var counts []ThemeCount
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("theme, COUNT(*) AS count").
		Where("COALESCE(theme, '') <> '' AND is_wishlist = ?", false).
		Group("theme").Order("count DESC, theme").Scan(&counts).Error
	return counts, err
}

// CoinNumistaType is a collection coin with its country and the Numista type
// it is linked to ("" when none).
type CoinNumistaType struct {
	CoinID        uint
	Country       string
	Year          *int
	NumistaTypeID string
	// Circulation is the coin's circulation set by hand, if any.
	Circulation string
	// NoteVariant is a banknote's variant (a souvenir note, …), if any.
	NoteVariant string
}

// CollectionNumistaTypes lists the user's collection coins (not the
// wishlist's) with their Numista type.
func (r *CoinRepository) CollectionNumistaTypes(userID uint) ([]CoinNumistaType, error) {
	var refs []CoinNumistaType
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID)).
		Select(`coins.id AS coin_id, COALESCE(coins.country, '') AS country, coins.year AS year, COALESCE(coins.circulation, '') AS circulation,
			COALESCE(coins.note_variant, '') AS note_variant,
			COALESCE((SELECT TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1), '') AS numista_type_id`).
		Order("coins.id").Scan(&refs).Error
	return refs, err
}

// CoinFaceValueRow is what a collection coin's face value is worked out
// from: its denomination and monetary system, or its Numista type's.
type CoinFaceValueRow struct {
	CoinID uint
	// Quantity is how many are held (see coinQuantitySQL).
	Quantity       int64
	CurrentValue   *float64
	Denomination   string
	MonetarySystem string
	NumistaTypeID  string
	// NoteVariant is a banknote's variant: a souvenir note's face value is nil.
	NoteVariant string
}

// CollectionFaceValueRows lists the user's collection coins (not the
// wishlist's) of a kind ("" for all), for their face values.
func (r *CoinRepository) CollectionFaceValueRows(userID uint, kind string) ([]CoinFaceValueRow, error) {
	var rows []CoinFaceValueRow
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID), OfKind(kind)).
		Select(`coins.id AS coin_id, ` + coinQuantitySQL + ` AS quantity, current_value,
			COALESCE(denomination, '') AS denomination, COALESCE(monetary_system, '') AS monetary_system,
			COALESCE(note_variant, '') AS note_variant,
			COALESCE((SELECT TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1), '') AS numista_type_id`).
		Order("coins.id").Scan(&rows).Error
	return rows, err
}

// CoinCountryYear is a coin's country and year.
type CoinCountryYear struct {
	CoinID  uint
	Country string
	Year    *int
}

// CoinCountryYears lists the country and year of each of the user's items
// with a country (the wishlist's too), of a kind ("" for any).
func (r *CoinRepository) CoinCountryYears(userID uint, kind string, wishlist *bool) ([]CoinCountryYear, error) {
	var rows []CoinCountryYear
	query := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select("coins.id AS coin_id, TRIM(coins.country) AS country, coins.year AS year").
		Where("TRIM(COALESCE(coins.country, '')) <> ''")
	if wishlist != nil {
		query = query.Where("coins.is_wishlist = ?", *wishlist)
	}
	err := query.Order("coins.id").Scan(&rows).Error
	return rows, err
}

// CollectionSummary holds the headline numbers of the user's collection
// (coins not on the wishlist).
// The counts and the value count every coin held: a coin with a quantity of
// three counts three, and its value three times. UniqueCoins counts each
// different coin once.
type CollectionSummary struct {
	Coins int64 `json:"coins"`
	// UniqueCoins counts each coin once, whatever its quantity.
	UniqueCoins int64 `json:"uniqueCoins"`
	// Types counts distinct coin types: coins linked to the same Numista type
	// count once; other coins count once per distinct name.
	Types          int64 `json:"types"`
	Countries      int64 `json:"countries"`
	WithoutCountry int64 `json:"withoutCountry"`
	// Coincards counts coins whose presentation is "coincard".
	Coincards int64 `json:"coincards"`
	// TotalValue sums the coins' current values times their quantities, in
	// the collection currency.
	TotalValue float64 `json:"totalValue"`
	// UnvaluedCoins have no current value and are left out of TotalValue.
	UnvaluedCoins int64 `json:"unvaluedCoins"`
	// Invested sums the purchase prices times their quantities, in the
	// collection currency; InvestedPieces counts the pieces held that have a
	// purchase price (the others are left out).
	Invested       float64 `json:"invested"`
	InvestedPieces int64   `json:"investedPieces"`
	// RepeatedCoins are the different coins held more than once; SpareCoins
	// the copies beyond the first, there to trade.
	RepeatedCoins int64 `json:"repeatedCoins"`
	SpareCoins    int64 `json:"spareCoins"`
}

// coinQuantitySQL is how many of a coin are held; rows saved before
// quantities existed count as one.
const coinQuantitySQL = "(CASE WHEN quantity > 0 THEN quantity ELSE 1 END)"

// CollectionQuantities maps the user's collection coins (not the
// wishlist's) of a kind ("" for all) to how many of each are held.
func (r *CoinRepository) CollectionQuantities(userID uint, kind string) (map[uint]int64, error) {
	var rows []struct {
		ID       uint
		Quantity int64
	}
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID), OfKind(kind)).
		Select("id, " + coinQuantitySQL + " AS quantity").Scan(&rows).Error
	quantities := make(map[uint]int64, len(rows))
	for _, row := range rows {
		quantities[row.ID] = row.Quantity
	}
	return quantities, err
}

// CollectionCoinsOfYears lists the user's collection coins (not the
// wishlist's) of a kind and of these years, with their catalogue references.
func (r *CoinRepository) CollectionCoinsOfYears(userID uint, kind string, years []int) ([]models.Coin, error) {
	coins := []models.Coin{}
	if len(years) == 0 {
		return coins, nil
	}
	err := r.db.Scopes(ActiveCollection(userID), OfKind(kind)).Preload("References").Where("year IN ?", years).Order("id").Find(&coins).Error
	return coins, err
}

// WishlistCoinsWithReferences lists the user's wishlist coins of
// a kind, with their catalogue references.
func (r *CoinRepository) WishlistCoinsWithReferences(userID uint, kind string) ([]models.Coin, error) {
	coins := []models.Coin{}
	err := r.db.Scopes(OwnedBy(userID), OfKind(kind)).Where("is_wishlist = ?", true).
		Preload("References").Order("id").Find(&coins).Error
	return coins, err
}

// CollectionCoinsWithReferences lists the user's collection coins (not
// the wishlist's) of a kind, with their catalogue references and photos.
func (r *CoinRepository) CollectionCoinsWithReferences(userID uint, kind string) ([]models.Coin, error) {
	coins := []models.Coin{}
	err := r.db.Scopes(ActiveCollection(userID), OfKind(kind)).Preload("References").Preload("Images").Order("id").Find(&coins).Error
	return coins, err
}

// CollectionSummary returns the collection's coin, type, country and coincard
// counts and its value, for the items of a kind ("" for all).
func (r *CoinRepository) CollectionSummary(userID uint, kind string) (CollectionSummary, error) {
	var summary CollectionSummary
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID), OfKind(kind)).Select(strings.ReplaceAll(`
		COALESCE(SUM({q}), 0) AS coins,
		COUNT(*) AS unique_coins,
		COUNT(DISTINCT COALESCE(
			(SELECT 'numista:' || TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1),
			'name:' || LOWER(TRIM(coins.name))
		)) AS types,
		COUNT(DISTINCT CASE WHEN TRIM(COALESCE(country, '')) <> '' THEN TRIM(country) END) AS countries,
		COALESCE(SUM(CASE WHEN TRIM(COALESCE(country, '')) = '' THEN {q} ELSE 0 END), 0) AS without_country,
		COALESCE(SUM(CASE WHEN presentation = 'coincard' THEN {q} ELSE 0 END), 0) AS coincards,
		COALESCE(SUM(current_value * {q}), 0) AS total_value,
		COALESCE(SUM(CASE WHEN current_value IS NULL THEN {q} ELSE 0 END), 0) AS unvalued_coins,
		COALESCE(SUM(purchase_price * {q}), 0) AS invested,
		COALESCE(SUM(CASE WHEN purchase_price IS NOT NULL THEN {q} ELSE 0 END), 0) AS invested_pieces,
		COALESCE(SUM(CASE WHEN {q} > 1 THEN 1 ELSE 0 END), 0) AS repeated_coins,
		COALESCE(SUM({q} - 1), 0) AS spare_coins`, "{q}", coinQuantitySQL)).
		Scan(&summary).Error
	return summary, err
}

// GradeCounts counts the pieces held of each grade, each with its quantity,
// of the collection's items (not the wishlist's) of a kind ("" for all); the
// items without a grade are left out.
func (r *CoinRepository) GradeCounts(userID uint, kind string) ([]GradeCount, error) {
	counts := []GradeCount{}
	err := r.db.Model(&models.Coin{}).Scopes(ActiveCollection(userID), OfKind(kind)).
		Select("TRIM(grade) AS grade, SUM(" + coinQuantitySQL + ") AS count").
		Where("TRIM(COALESCE(grade, '')) <> ''").
		Group("TRIM(grade)").Order("count DESC, grade").
		Scan(&counts).Error
	return counts, err
}

// CoinHighlight is a short description of a notable coin of the collection.
type CoinHighlight struct {
	ID           uint     `json:"id"`
	Name         string   `json:"name"`
	Country      string   `json:"country"`
	Year         *int     `json:"year"`
	DateRange    string   `json:"dateRange"`
	Rarity       string   `json:"rarity"`
	Grade        string   `json:"grade"`
	CurrentValue *float64 `json:"currentValue"`
	// ImagePath is the primary (or obverse, or first) image, if any.
	ImagePath string `json:"imagePath,omitempty"`
}

// CollectionHighlights names the rarest, oldest and most valuable coins of the
// collection (not the wishlist); each is nil when no coin qualifies.
type CollectionHighlights struct {
	Rarest       *CoinHighlight `json:"rarest"`
	Oldest       *CoinHighlight `json:"oldest"`
	MostValuable *CoinHighlight `json:"mostValuable"`
}

// rarityRankSQL orders the fixed rarity scale, highest = rarest.
const rarityRankSQL = `CASE rarity
	WHEN 'extremely_rare' THEN 6 WHEN 'very_rare' THEN 5 WHEN 'rare' THEN 4
	WHEN 'scarce' THEN 3 WHEN 'uncommon' THEN 2 WHEN 'common' THEN 1 ELSE 0 END`

// Ties go to the more valuable coin (coins without a value last), then the older one.
const highlightTieBreakSQL = "current_value IS NULL, current_value DESC, year IS NULL, year ASC, id ASC"

// CollectionHighlights finds the rarest, oldest and most valuable coins of a
// kind ("" for all).
func (r *CoinRepository) CollectionHighlights(userID uint, kind string) (CollectionHighlights, error) {
	pick := func(where, order string) (*CoinHighlight, error) {
		var coins []models.Coin
		err := r.db.Scopes(ActiveCollection(userID), OfKind(kind)).Where(where).Order(order).Limit(1).
			Preload("Images").Find(&coins).Error
		if err != nil || len(coins) == 0 {
			return nil, err
		}
		return newCoinHighlight(&coins[0]), nil
	}
	var highlights CollectionHighlights
	var err error
	if highlights.Rarest, err = pick(rarityRankSQL+" > 0", rarityRankSQL+" DESC, "+highlightTieBreakSQL); err != nil {
		return highlights, err
	}
	if highlights.Oldest, err = pick("year IS NOT NULL", "year ASC, current_value IS NULL, current_value DESC, id ASC"); err != nil {
		return highlights, err
	}
	if highlights.MostValuable, err = pick("current_value IS NOT NULL AND current_value > 0", "current_value DESC, id ASC"); err != nil {
		return highlights, err
	}
	return highlights, nil
}

func newCoinHighlight(coin *models.Coin) *CoinHighlight {
	highlight := &CoinHighlight{
		ID: coin.ID, Name: coin.Name, Country: coin.Country, Year: coin.Year, DateRange: coin.DateRange,
		Rarity: coin.Rarity, Grade: coin.Grade, CurrentValue: coin.CurrentValue,
	}
	var obverse, first string
	for _, image := range coin.Images {
		if image.IsPrimary {
			highlight.ImagePath = image.FilePath
			return highlight
		}
		if obverse == "" && image.ImageType == models.ImageTypeObverse {
			obverse = image.FilePath
		}
		if first == "" {
			first = image.FilePath
		}
	}
	if obverse != "" {
		highlight.ImagePath = obverse
	} else {
		highlight.ImagePath = first
	}
	return highlight
}

// CoinSimilarRow is what tells one of the user's items from another being added.
type CoinSimilarRow struct {
	CoinID         uint
	Name           string
	Kind           string
	Year           *int
	Country        string
	Denomination   string
	Quantity       int64
	IsWishlist     bool
	SerialNumber   string
	NumistaIssueID int
	NumistaTypeID  string
	// ImagePath is the item's main photo, or its first.
	ImagePath string
}

// SimilarCandidates lists the user's items of a kind, in the collection and
// on the wishlist, with what tells them apart.
func (r *CoinRepository) SimilarCandidates(userID uint, kind string) ([]CoinSimilarRow, error) {
	var rows []CoinSimilarRow
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select(`coins.id AS coin_id, coins.name AS name, COALESCE(coins.kind, 'coin') AS kind, coins.year AS year,
			COALESCE(coins.country, '') AS country, COALESCE(coins.denomination, '') AS denomination,
			` + coinQuantitySQL + ` AS quantity, coins.is_wishlist AS is_wishlist,
			COALESCE(coins.serial_number, '') AS serial_number, COALESCE(coins.numista_issue_id, 0) AS numista_issue_id,
			COALESCE((SELECT TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1), '') AS numista_type_id,
			COALESCE((SELECT i.file_path FROM coin_images i
				WHERE i.coin_id = coins.id ORDER BY i.is_primary DESC, i.id LIMIT 1), '') AS image_path`).
		Order("coins.id").Scan(&rows).Error
	return rows, err
}

// NumistaTypeCount is how many of a Numista type the user holds and wishes for.
type NumistaTypeCount struct {
	NumistaTypeID string
	IsWishlist    bool
	Quantity      int64
	// Items is how many records there are; CoinID the first of them.
	Items  int64
	CoinID uint
}

// NumistaTypeCounts counts the user's items of a kind by their Numista type
// (the first Numista reference of each), apart in the collection and on the wishlist.
func (r *CoinRepository) NumistaTypeCounts(userID uint, kind string) ([]NumistaTypeCount, error) {
	var rows []NumistaTypeCount
	err := r.db.Table("(?) AS typed", r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Select(`coins.id AS id, coins.is_wishlist AS is_wishlist, `+coinQuantitySQL+` AS quantity,
			(SELECT TRIM(r.number) FROM coin_references r
				WHERE r.coin_id = coins.id AND LOWER(r.catalog) = 'numista' ORDER BY r.id LIMIT 1) AS numista_type_id`)).
		Select("numista_type_id, is_wishlist, SUM(quantity) AS quantity, COUNT(*) AS items, MIN(id) AS coin_id").
		Where("numista_type_id IS NOT NULL AND numista_type_id <> ''").
		Group("numista_type_id, is_wishlist").Scan(&rows).Error
	return rows, err
}

// PropertyCount is how many coins hold one value of a property.
type PropertyCount struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// coinPropertyColumns are the properties whose options are set in Admin ›
// Propriedades.
var coinPropertyColumns = map[string]bool{"category": true, "theme": true, "era": true}

// PropertyCounts counts the coins of every user, the wishlist's too, by
// their category or era, the most used first.
func (r *CoinRepository) PropertyCounts(column string) ([]PropertyCount, error) {
	if !coinPropertyColumns[column] {
		return nil, fmt.Errorf("unknown coin property %q", column)
	}
	var counts []PropertyCount
	err := r.db.Model(&models.Coin{}).
		Select(column + " AS value, COUNT(*) AS count").
		Group(column).
		Order("count DESC, value").
		Scan(&counts).Error
	return counts, err
}

// MoveProperty gives every coin of every user that has from as its category
// or era the value to, and returns how many it changed. The coins' own
// update time is left alone: the option was renamed, not the coin edited.
func (r *CoinRepository) MoveProperty(column, from, to string) (int64, error) {
	if !coinPropertyColumns[column] {
		return 0, fmt.Errorf("unknown coin property %q", column)
	}
	result := r.db.Model(&models.Coin{}).Where(column+" = ?", from).UpdateColumn(column, to)
	return result.RowsAffected, result.Error
}
