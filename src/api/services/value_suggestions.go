package services

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// The values Saúde › Completar dados proposes: of the items with none, or
// with one too old to trust (see ValuationStale).
const (
	ValueKindMissing = "missing"
	ValueKindStale   = "stale"
)

// What Numista says of an item's value, as far as the app knows.
const (
	// ValueStatusPrice: Numista's price for the item's grade, kept by the app.
	ValueStatusPrice = "price"
	// ValueStatusNoPrice: Numista has no price for the item's grade.
	ValueStatusNoPrice = "noPrice"
	// ValueStatusUnknown: the app keeps no recent prices of the item's issue:
	// Numista must be asked.
	ValueStatusUnknown = "unknown"
)

// valueFetchLimit is the most items one request asks Numista the prices of
// (up to two Numista requests each: the type's issues and the issue's prices).
const valueFetchLimit = 10

// ErrUnknownValueKind is returned for a kind of value that is not proposed.
var ErrUnknownValueKind = errors.New("kind must be missing or stale")

// ValueSuggestion is Numista's price proposed as an item's current value.
type ValueSuggestion struct {
	CoinID       uint   `json:"coinId" example:"1715"`
	Kind         string `json:"kind" enums:"coin,banknote" example:"coin"`
	Name         string `json:"name" example:"2 euro 2021 – Presidência Portuguesa do Conselho da União Europeia"`
	Country      string `json:"country,omitempty" example:"Portugal"`
	Year         *int   `json:"year,omitempty" example:"2021"`
	Denomination string `json:"denomination,omitempty" example:"2 Euro"`
	ImagePath    string `json:"imagePath,omitempty" example:"uploads/coins/1715/obverse.jpg"`
	Grade        string `json:"grade" example:"UNC"`
	// CurrentValue is the item's value, if any, and ValueDate when it was
	// last set (or the item bought, for a value set before that was kept).
	CurrentValue *float64   `json:"currentValue,omitempty" example:"2.5"`
	ValueDate    *time.Time `json:"valueDate,omitempty"`
	// Price is Numista's price for the item's grade (status price), fetched
	// at PriceDate.
	Price     *float64   `json:"price,omitempty" example:"3.2"`
	PriceDate *time.Time `json:"priceDate,omitempty"`
	Status    string     `json:"status" enums:"price,noPrice,unknown" example:"price"`
}

// ValueSuggestions lists the values proposed, in the collection's currency.
// WithoutGrade items are left out because Numista prices by grade and they
// have none it knows; Unlinked ones have no Numista type.
type ValueSuggestions struct {
	Suggestions  []ValueSuggestion `json:"suggestions"`
	Currency     string            `json:"currency" example:"EUR"`
	WithoutGrade int               `json:"withoutGrade" example:"12"`
	Unlinked     int               `json:"unlinked" example:"2"`
	// QuotaPaused tells that this month's Numista requests are nearly spent:
	// no price is asked for until next month.
	QuotaPaused bool `json:"quotaPaused"`
	// RequestsLeft is how many more requests this app may make to Numista
	// this month before it stops asking (a price takes one or two); absent
	// when no Numista key is set. Only this app's own requests are counted.
	RequestsLeft *int `json:"requestsLeft,omitempty" example:"540"`
	// DailyUpdates tells whether the daily update of values from Numista
	// (Admin › Schedules) is on: off, old values are only renewed by hand.
	DailyUpdates bool `json:"dailyUpdates"`
}

// ValueFetchResult tells how asking Numista went: how many items it was asked
// about, and status ok, or why it stopped (quota_limited, unconfigured,
// unauthorized, unavailable).
type ValueFetchResult struct {
	Fetched int    `json:"fetched" example:"10"`
	Status  string `json:"status" example:"ok"`
}

// ValueApplyResult tells how many values were set, how many Numista
// confirmed (the price is the value the item has: now known to be recent),
// and how many items had no price to give; undoable, whether the change of
// its undo key can be undone.
type ValueApplyResult struct {
	Updated   int  `json:"updated" example:"8"`
	Confirmed int  `json:"confirmed" example:"1"`
	Skipped   int  `json:"skipped" example:"1"`
	Undoable  bool `json:"undoable"`
}

// valueChange is what the last application of prices of a user replaced,
// kept for BulkUndoTTL so it can be undone.
type valueChange struct {
	key       string
	snapshots []repository.ValueSnapshot
	at        time.Time
}

// ValueSuggestionService proposes the collection's values from Numista's
// prices: those the app keeps, and those it asks for at the user's request,
// within the month's quota.
type ValueSuggestionService struct {
	coins    *repository.CoinRepository
	values   *repository.NumistaValueRepository
	market   *NumistaMarketValueService
	usage    numistaUsageReader
	settings *SettingsService
	now      func() time.Time

	mu   sync.Mutex
	last map[uint]*valueChange
}

// NewValueSuggestionService creates the service.
func NewValueSuggestionService(coins *repository.CoinRepository, values *repository.NumistaValueRepository, market *NumistaMarketValueService, usage numistaUsageReader, settings *SettingsService) *ValueSuggestionService {
	return &ValueSuggestionService{coins: coins, values: values, market: market, usage: usage, settings: settings, now: time.Now, last: map[uint]*valueChange{}}
}

// numistaKeySet tells whether a Numista key is set, to ask prices with.
func (s *ValueSuggestionService) numistaKeySet() bool {
	if s.settings == nil {
		return false
	}
	for _, key := range s.settings.NumistaAPIKeys() {
		if key != "" {
			return true
		}
	}
	return false
}

func (s *ValueSuggestionService) currency() string {
	if s.settings == nil {
		return "EUR"
	}
	return s.settings.CollectionCurrency()
}

// valueItem is an item whose value Numista can give: it has a Numista type
// and a grade Numista prices.
type valueItem struct {
	coin   *models.Coin
	typeID int
	grade  string
}

func valueItemOf(coin *models.Coin) (valueItem, bool, bool) {
	typeID := NumistaTypeIDForCoin(coin)
	if typeID == 0 {
		return valueItem{}, false, false
	}
	grade, ok := NumistaGradeForCoinGrade(coin.Grade)
	return valueItem{coin: coin, typeID: typeID, grade: grade}, true, ok
}

// lacking lists the items of userID's collection with no value (kind
// missing) or one too old to trust (stale).
func (s *ValueSuggestionService) lacking(userID uint, kind string) ([]models.Coin, error) {
	switch kind {
	case ValueKindMissing:
		return s.coins.ListLacking(userID, repository.LackingValue)
	case ValueKindStale:
		coins, err := s.coins.ListLacking(userID, repository.LackingValueAge)
		if err != nil {
			return nil, err
		}
		now := s.now()
		stale := coins[:0]
		for _, coin := range coins {
			if ValuationStale(coin.CurrentValueUpdatedAt, coin.PurchaseDate, now) {
				stale = append(stale, coin)
			}
		}
		return stale, nil
	}
	return nil, ErrUnknownValueKind
}

// Suggestions lists the items of userID's collection with no value (kind
// missing) or an old one (stale), each with Numista's price for its grade
// when the app keeps it.
func (s *ValueSuggestionService) Suggestions(userID uint, kind string) (ValueSuggestions, error) {
	result := ValueSuggestions{Suggestions: []ValueSuggestion{}, Currency: s.currency(), DailyUpdates: true}
	if s.settings != nil {
		result.DailyUpdates = s.settings.GetSetting(SettingNumistaValuesEnabled) == "true"
	}
	if s.usage != nil {
		usage := s.usage.Usage()
		result.QuotaPaused = usage.BackgroundPaused
		if s.numistaKeySet() {
			left := max(0, usage.PauseAt-usage.Requests)
			if usage.BackgroundPaused {
				left = 0
			}
			result.RequestsLeft = &left
		}
	}
	coins, err := s.lacking(userID, kind)
	if err != nil {
		return result, err
	}
	for i := range coins {
		item, linked, graded := valueItemOf(&coins[i])
		switch {
		case !linked:
			result.Unlinked++
		case !graded:
			result.WithoutGrade++
		default:
			result.Suggestions = append(result.Suggestions, s.suggestion(item, result.Currency))
		}
	}
	return result, nil
}

func (s *ValueSuggestionService) suggestion(item valueItem, currency string) ValueSuggestion {
	coin := item.coin
	suggestion := ValueSuggestion{
		CoinID: coin.ID, Kind: coin.Kind, Name: coin.Name, Country: coin.Country, Year: coin.Year,
		Denomination: coin.Denomination, ImagePath: coinImagePath(coin.Images), Grade: coin.Grade,
		CurrentValue: coin.CurrentValue, ValueDate: coin.CurrentValueUpdatedAt, Status: ValueStatusUnknown,
	}
	if suggestion.ValueDate == nil {
		suggestion.ValueDate = coin.PurchaseDate
	}
	price, fetchedAt, status := s.cachedPrice(item, currency)
	suggestion.Status = status
	if status == ValueStatusPrice {
		suggestion.Price, suggestion.PriceDate = &price, &fetchedAt
	}
	return suggestion
}

// cachedPrice is Numista's price for the item's grade, as the app keeps it.
func (s *ValueSuggestionService) cachedPrice(item valueItem, currency string) (float64, time.Time, string) {
	prices, fetchedAt, ok := s.market.CachedPrices(item.typeID, item.coin.NumistaIssueID, item.coin.DateRange, currency, s.now())
	if !ok {
		return 0, time.Time{}, ValueStatusUnknown
	}
	price, found := numistaPriceForGrade(prices, item.grade)
	if !found {
		return 0, fetchedAt, ValueStatusNoPrice
	}
	return math.Round(price*100) / 100, fetchedAt, ValueStatusPrice
}

// Fetch asks Numista the prices of up to valueFetchLimit of userID's items
// among coinIDs whose recent prices the app does not keep; it stops when the
// month's requests are nearly spent, as the daily update does.
func (s *ValueSuggestionService) Fetch(ctx context.Context, userID uint, coinIDs []uint) (ValueFetchResult, error) {
	result := ValueFetchResult{Status: models.NumistaDataStatusOK}
	coins, err := s.coins.GetByIDs(coinIDs, userID)
	if err != nil {
		return result, err
	}
	currency := s.currency()
	for i := range coins {
		if result.Fetched >= valueFetchLimit {
			break
		}
		item, linked, graded := valueItemOf(&coins[i])
		if !linked || !graded || coins[i].IsWishlist {
			continue
		}
		if _, _, status := s.cachedPrice(item, currency); status != ValueStatusUnknown {
			continue
		}
		if s.usage != nil && s.usage.Usage().BackgroundPaused {
			result.Status = models.NumistaDataStatusQuotaLimited
			return result, nil
		}
		value := s.market.ForType(ctx, item.typeID, item.coin.NumistaIssueID, item.coin.DateRange, currency, "")
		switch value.Status {
		case models.NumistaDataStatusOK, models.NumistaDataStatusNoIssues, models.NumistaDataStatusNoPrices:
			result.Fetched++
		case models.NumistaDataStatusQuotaLimited, models.NumistaDataStatusUnconfigured, models.NumistaDataStatusUnauthorized:
			result.Status = value.Status
			return result, nil
		default:
			result.Status = models.NumistaDataStatusUnavailable
			return result, nil
		}
	}
	return result, nil
}

// Apply makes Numista's price for their grade, as the app keeps it, the
// current value of userID's items among coinIDs: a new value goes to the
// value history; the same value is marked recent. Applied items are also
// not checked again by the daily update for a while. With undoKey (the same
// for every request of one change), what it replaced is kept for
// BulkUndoTTL, for UndoApply.
func (s *ValueSuggestionService) Apply(userID uint, coinIDs []uint, undoKey string) (result ValueApplyResult, err error) {
	coins, err := s.coins.GetByIDs(coinIDs, userID)
	if err != nil {
		return result, err
	}
	currency := s.currency()
	now := s.now()
	// What it replaced, kept even when it stops half way.
	var snapshots []repository.ValueSnapshot
	defer func() { result.Undoable = s.keep(userID, undoKey, snapshots, now) }()
	for i := range coins {
		item, linked, graded := valueItemOf(&coins[i])
		if !linked || !graded || coins[i].IsWishlist {
			result.Skipped++
			continue
		}
		price, _, status := s.cachedPrice(item, currency)
		if status != ValueStatusPrice {
			result.Skipped++
			continue
		}
		snapshot, err := s.values.Snapshot(&coins[i])
		if err != nil {
			return result, err
		}
		check := models.NumistaValueCheckUpdated
		if current := coins[i].CurrentValue; current != nil && math.Abs(*current-price) < 0.005 {
			if err := s.values.ConfirmValue(coins[i].ID, now); err != nil {
				return result, err
			}
			check = models.NumistaValueCheckUnchanged
			result.Confirmed++
		} else {
			if err := s.values.SetValue(&coins[i], price, now); err != nil {
				return result, err
			}
			result.Updated++
		}
		snapshots = append(snapshots, snapshot)
		// The daily update need not ask again soon; a failed record only
		// means it may.
		_ = s.values.SaveCheck(models.NumistaValueCheck{CoinID: coins[i].ID, CheckedAt: now, Status: check})
	}
	return result, nil
}

// keep records what an application of prices of key replaced, joining an
// earlier request of the same change; it tells whether that change can be
// undone.
func (s *ValueSuggestionService) keep(userID uint, key string, snapshots []repository.ValueSnapshot, now time.Time) bool {
	if key == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	last := s.last[userID]
	if last != nil && last.key == key && now.Sub(last.at) <= BulkUndoTTL {
		last.snapshots = append(last.snapshots, snapshots...)
		last.at = now
		return len(last.snapshots) > 0
	}
	if len(snapshots) == 0 {
		return false
	}
	s.last[userID] = &valueChange{key: key, snapshots: snapshots, at: now}
	return true
}

// UndoApply puts back the values the user's last application of prices, the
// one of key, replaced (with their value history and the daily update's
// checks), and returns how many items changed back. It can be undone once,
// within BulkUndoTTL.
func (s *ValueSuggestionService) UndoApply(userID uint, key string) (int, error) {
	s.mu.Lock()
	last := s.last[userID]
	if last == nil || key == "" || last.key != key || s.now().Sub(last.at) > BulkUndoTTL {
		s.mu.Unlock()
		return 0, ErrNothingToUndo
	}
	delete(s.last, userID)
	s.mu.Unlock()
	restored := 0
	// Last first: an item applied twice gets back what it had first.
	for i := len(last.snapshots) - 1; i >= 0; i-- {
		if err := s.values.Restore(last.snapshots[i]); err != nil {
			return restored, err
		}
		restored++
	}
	return restored, nil
}
