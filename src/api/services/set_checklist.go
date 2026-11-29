package services

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// A checklist set lists the coins to collect: a country's coins in the
// catalogue (all of them, or of one face value), or a challenge. The
// collection's coins fill its slots by themselves.
const (
	ChecklistSourceCatalogue = "catalogue"
	ChecklistSourceChallenge = "challenge"

	// One coin of each euro country, whatever it is.
	ChallengeEuroCountries = "euro-countries"
	// A joint issue of the euro area (the Treaty of Rome in 2007): each
	// country's version of the same €2 coin.
	ChallengeJointIssue = "joint-issue"
	// A country's eight coins of a year, from 1 cent to 2 euros.
	ChallengeAnnualSeries = "annual-series"
)

// ChecklistDefinition says what a checklist set lists.
type ChecklistDefinition struct {
	Source string `json:"source" enums:"catalogue,challenge"`
	// Country is an ISO code: the catalogue's country, or the annual series'.
	Country string `json:"country,omitempty"`
	// Currency is the coins' currency when not the euro: "PTE" for
	// Portugal's escudos, or another of the catalogue's (see CatalogueCurrency).
	Currency string `json:"currency,omitempty"`
	// FaceValue keeps the catalogue's coins of that face value; all when 0.
	FaceValue float64 `json:"faceValue,omitempty"`
	Challenge string  `json:"challenge,omitempty" enums:"euro-countries,joint-issue,annual-series,escudo-types,reis-types,extinct-countries"`
	// Year is the annual series' or the joint issue's.
	Year int `json:"year,omitempty"`
	// MintMarks lists Germany's €2 coins once for each of its five mints
	// (A, D, F, G, J), each filled by a coin of that mint mark: they are
	// struck in all five. Only for Germany's catalogue, in euros.
	MintMarks bool `json:"mintMarks,omitempty"`
}

// ParseChecklistDefinition reads and checks a checklist set's definition.
func ParseChecklistDefinition(raw map[string]interface{}) (ChecklistDefinition, error) {
	var definition ChecklistDefinition
	body, err := json.Marshal(raw)
	if err == nil {
		err = json.Unmarshal(body, &definition)
	}
	if err != nil {
		return ChecklistDefinition{}, fmt.Errorf("checklist must describe a catalogue or a challenge")
	}
	definition.Country = strings.ToUpper(strings.TrimSpace(definition.Country))
	definition.Currency = strings.ToUpper(strings.TrimSpace(definition.Currency))
	switch definition.Source {
	case ChecklistSourceCatalogue:
		if definition.Currency == "" && CatalogueCountryName(definition.Country) == "" {
			return ChecklistDefinition{}, fmt.Errorf("checklist country must be a country of the catalogue")
		}
		if definition.Currency != "" && !CatalogueCurrency(definition.Country, definition.Currency) {
			return ChecklistDefinition{}, fmt.Errorf("checklist currency must be one the catalogue has the country's coins in, or the euro")
		}
		if definition.FaceValue < 0 {
			return ChecklistDefinition{}, fmt.Errorf("checklist face value must not be negative")
		}
		if definition.MintMarks && (definition.Country != "DE" || definition.Currency != "") {
			return ChecklistDefinition{}, fmt.Errorf("mint marks are only for Germany's euro coins")
		}
		definition.Challenge, definition.Year = "", 0
	case ChecklistSourceChallenge:
		switch definition.Challenge {
		case ChallengeEuroCountries, ChallengeEscudoTypes, ChallengeReisTypes, ChallengeExtinctCountries:
			definition.Country, definition.Year = "", 0
		case ChallengeJointIssue:
			if definition.Year < ecbFirstCommemorativeYear || definition.Year > time.Now().Year() {
				return ChecklistDefinition{}, fmt.Errorf("the joint issue needs its year")
			}
			definition.Country = ""
		case ChallengeAnnualSeries:
			if CatalogueCountryName(definition.Country) == "" {
				return ChecklistDefinition{}, fmt.Errorf("the annual series needs a euro country")
			}
			if definition.Year < 1999 || definition.Year > time.Now().Year()+1 {
				return ChecklistDefinition{}, fmt.Errorf("the annual series needs a year of the euro")
			}
		default:
			return ChecklistDefinition{}, fmt.Errorf("checklist challenge is not known")
		}
		definition.Currency, definition.FaceValue, definition.MintMarks = "", 0, false
	default:
		return ChecklistDefinition{}, fmt.Errorf("checklist source must be catalogue or challenge")
	}
	return definition, nil
}

// JSON is the definition as stored with the set.
func (d ChecklistDefinition) JSON() models.JSONObject {
	body, _ := json.Marshal(d)
	object := models.JSONObject{}
	_ = json.Unmarshal(body, &object)
	return object
}

// ChecklistSlot is one coin to collect, filled or not.
type ChecklistSlot struct {
	Key string `json:"key"`
	// Title names the coin; a challenge's country slots leave it empty (the
	// country says it).
	Title   string `json:"title,omitempty"`
	Country string `json:"country,omitempty"`
	Year    int    `json:"year,omitempty"`
	// ToYear is a type's last year, when it was struck over several.
	ToYear     int       `json:"toYear,omitempty"`
	FaceValue  float64   `json:"faceValue,omitempty"`
	FaceValues []float64 `json:"faceValues,omitempty"`
	Currency   string    `json:"currency,omitempty"`
	// ImageURL and PageURL show the coin as its source does.
	ImageURL string `json:"imageUrl,omitempty"`
	PageURL  string `json:"pageUrl,omitempty"`
	Owned    bool   `json:"owned"`
	// The collection's coin filling the slot.
	CoinID    uint   `json:"coinId,omitempty"`
	CoinName  string `json:"coinName,omitempty"`
	CoinImage string `json:"coinImage,omitempty"`
	// CoinValue is the current value of the coin filling the slot.
	CoinValue *float64 `json:"coinValue,omitempty"`
	// MintMark is the mint of a slot of Germany's coins listed once for
	// each of its mints (A, D, F, G, J); empty otherwise.
	MintMark string `json:"mintMark,omitempty"`
	// Release is the catalogue's coin a slot not filled is (a catalogue's
	// or a joint issue's), to save it to the wishlist as the catalogue does.
	Release *CoinRelease `json:"release,omitempty"`
	// Wishlist is true when a coin of the wishlist is the coin of a slot
	// not filled; WishlistCoinID is that coin, to take it off the wishlist.
	Wishlist       bool `json:"wishlist,omitempty"`
	WishlistCoinID uint `json:"wishlistCoinId,omitempty"`
	// Extinct is the country that no longer exists of a slot of the extinct
	// countries' challenge (ExtinctCountry's key), Group its group, Today
	// the ISO codes of the countries it is part of today and Flag the name
	// its flag is drawn by; Year and ToYear are the years it existed.
	Extinct string `json:"extinct,omitempty" example:"ussr"`
	// CountryName is how a coin of it is written (ExtinctCountry's Name).
	CountryName string   `json:"countryName,omitempty" example:"União Soviética"`
	Group       string   `json:"group,omitempty" enums:"twentieth,empires,colonies"`
	Today       []string `json:"today,omitempty"`
	Flag        string   `json:"flag,omitempty"`
}

// ChecklistSummary counts a checklist's slots.
type ChecklistSummary struct {
	Total int `json:"total"`
	Owned int `json:"owned"`
	// TotalValue sums the current values of the collection's coins filling slots.
	TotalValue float64 `json:"totalValue"`
}

// Completion is the share of slots filled, in percent.
func (s ChecklistSummary) Completion() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Owned) / float64(s.Total) * 100
}

// SetChecklistService works out a checklist set's slots.
type SetChecklistService struct {
	releases  *CoinReleasesService
	coins     *repository.CoinRepository
	photos    *CoinPhotoSearchService
	overrides *repository.CatalogueOverrideRepository
	numista   *NumistaCatalogService
	now       func() time.Time
}

// NewSetChecklistService creates the service; photos finds which catalogue
// coins the collection's are, and may be nil.
func NewSetChecklistService(releases *CoinReleasesService, coins *repository.CoinRepository, photos *CoinPhotoSearchService) *SetChecklistService {
	return &SetChecklistService{releases: releases, coins: coins, photos: photos, now: time.Now}
}

// WithOverrides makes a catalogue checklist leave out the coins its user hid
// in the catalogue, and list once those the user joined.
func (s *SetChecklistService) WithOverrides(overrides *repository.CatalogueOverrideRepository) *SetChecklistService {
	s.overrides = overrides
	return s
}

// WithNumista lets the ready-made type sets list Portugal's types from
// Numista's catalogue, year by year.
func (s *SetChecklistService) WithNumista(numista *NumistaCatalogService) *SetChecklistService {
	s.numista = numista
	return s
}

// Complete tells whether the catalogue behind the slots lists everything.
func (s *SetChecklistService) Complete() bool {
	return s.releases.CatalogueComplete()
}

// Summarize counts slots.
func Summarize(slots []ChecklistSlot) ChecklistSummary {
	summary := ChecklistSummary{Total: len(slots)}
	counted := map[uint]bool{}
	for _, slot := range slots {
		if !slot.Owned {
			continue
		}
		summary.Owned++
		if slot.CoinValue != nil && !counted[slot.CoinID] {
			counted[slot.CoinID] = true
			summary.TotalValue += *slot.CoinValue
		}
	}
	return summary
}

// ChecklistCountry counts a checklist's slots of one country.
type ChecklistCountry struct {
	// Country is an ISO code.
	Country string `json:"country" example:"PT"`
	Owned   int    `json:"owned"`
	Total   int    `json:"total"`
}

// SummarizeByCountry counts the slots of each country, in the order the
// countries first come; slots without a country are left out.
func SummarizeByCountry(slots []ChecklistSlot) []ChecklistCountry {
	countries := []ChecklistCountry{}
	index := map[string]int{}
	for _, slot := range slots {
		if slot.Country == "" {
			continue
		}
		i, ok := index[slot.Country]
		if !ok {
			i = len(countries)
			index[slot.Country] = i
			countries = append(countries, ChecklistCountry{Country: slot.Country})
		}
		countries[i].Total++
		if slot.Owned {
			countries[i].Owned++
		}
	}
	return countries
}

// CatalogueSlots lists a catalogue checklist's coins, newest first, without
// looking at the collection.
func (s *SetChecklistService) CatalogueSlots(ctx context.Context, definition ChecklistDefinition) []ChecklistSlot {
	if definition.Source != ChecklistSourceCatalogue {
		return []ChecklistSlot{}
	}
	return catalogueSlots(s.checklistCatalogue(ctx, definition), definition)
}

// checklistCatalogue is the catalogue's coins of a checklist's country and currency.
func (s *SetChecklistService) checklistCatalogue(ctx context.Context, definition ChecklistDefinition) []CoinRelease {
	coins := []CoinRelease{}
	for _, coin := range s.releases.Catalogue(ctx) {
		if coin.Country == definition.Country && coin.Currency == definition.Currency {
			coins = append(coins, coin)
		}
	}
	return coins
}

func catalogueSlots(coins []CoinRelease, definition ChecklistDefinition) []ChecklistSlot {
	slots := []ChecklistSlot{}
	for _, coin := range coins {
		if definition.FaceValue != 0 && !releaseHasFaceValue(coin, definition.FaceValue) {
			continue
		}
		slot := catalogueSlot(coin)
		// A €2 coin, struck in each of Germany's mints: a slot for each.
		if definition.MintMarks && releaseHasFaceValue(coin, 2) {
			for _, mark := range germanMintMarks {
				marked := slot
				marked.Key, marked.MintMark = slot.Key+"#"+mark, mark
				slots = append(slots, marked)
			}
			continue
		}
		slots = append(slots, slot)
	}
	return slots
}

func catalogueSlot(coin CoinRelease) ChecklistSlot {
	slot := ChecklistSlot{
		Key: coin.Keys[0], Title: coin.Title, Country: coin.Country, FaceValue: coin.FaceValue, FaceValues: coin.FaceValues,
		Currency: coin.Currency, ImageURL: coin.ImageURL, PageURL: coin.PageURL, Release: &coin,
	}
	fmt.Sscanf(coin.From, "%d", &slot.Year)
	return slot
}

// Slots lists a checklist's slots, each filled by a coin of the collection
// when it has one.
func (s *SetChecklistService) Slots(ctx context.Context, userID uint, definition ChecklistDefinition) ([]ChecklistSlot, error) {
	slots, _, err := s.SlotsAndCompleteness(ctx, userID, definition)
	return slots, err
}

// SlotsAndCompleteness lists a checklist's slots, and tells whether the list
// behind them is complete (the catalogue, or a type set's years).
func (s *SetChecklistService) SlotsAndCompleteness(ctx context.Context, userID uint, definition ChecklistDefinition) ([]ChecklistSlot, bool, error) {
	coins, err := s.coins.CollectionCoinsWithReferences(userID, models.CoinKindCoin)
	if err != nil {
		return nil, false, err
	}
	if definition.Challenge == ChallengeEscudoTypes || definition.Challenge == ChallengeReisTypes {
		slots, complete := s.typeSeriesSlots(ctx, definition.Challenge, coins)
		return slots, complete, nil
	}
	if definition.Challenge == ChallengeExtinctCountries {
		return extinctCountrySlots(coins), true, nil
	}
	slots, err := s.slots(ctx, userID, definition, coins)
	return slots, s.Complete(), err
}

func (s *SetChecklistService) slots(ctx context.Context, userID uint, definition ChecklistDefinition, coins []models.Coin) ([]ChecklistSlot, error) {
	byID := make(map[uint]*models.Coin, len(coins))
	for i := range coins {
		byID[coins[i].ID] = &coins[i]
	}
	switch {
	case definition.Source == ChecklistSourceCatalogue:
		return s.catalogueChecklist(ctx, userID, definition, coins, byID)
	case definition.Challenge == ChallengeEuroCountries:
		return s.euroCountries(coins), nil
	case definition.Challenge == ChallengeJointIssue:
		return s.jointIssue(ctx, definition.Year, coins, byID), nil
	case definition.Challenge == ChallengeAnnualSeries:
		return annualSeries(definition, coins), nil
	}
	return []ChecklistSlot{}, nil
}

// ownedCatalogueKeys finds the catalogue coins the collection's coins (those
// of a country, or all when "") are.
func (s *SetChecklistService) ownedCatalogueKeys(ctx context.Context, coins []models.Coin, country string) map[string]uint {
	queries := []CoinPhotoQuery{}
	for i := range coins {
		code := CatalogueCountryCode(coins[i].Country)
		if code == "" || country != "" && code != country {
			continue
		}
		query := CoinPhotoQueryFor(&coins[i])
		query.CachedTypesOnly = true
		queries = append(queries, query)
	}
	return s.releases.OwnedKeys(ctx, queries, s.photos)
}

func (s *SetChecklistService) catalogueChecklist(ctx context.Context, userID uint, definition ChecklistDefinition, coins []models.Coin, byID map[uint]*models.Coin) ([]ChecklistSlot, error) {
	catalogue := s.checklistCatalogue(ctx, definition)
	if s.overrides != nil {
		overrides, err := s.overrides.List(userID)
		if err != nil {
			return nil, err
		}
		catalogue, _ = ApplyCatalogueOverrides(catalogue, overrides)
	}
	slots := catalogueSlots(catalogue, definition)
	if len(slots) == 0 {
		return slots, nil
	}
	// The coins of each mint mark fill that mint's slots; the others, any coin's.
	owned := map[string]map[string]uint{"": s.ownedCatalogueKeys(ctx, coins, definition.Country)}
	if definition.MintMarks {
		for mark, ofMark := range byMintMark(coins) {
			owned[mark] = s.ownedCatalogueKeys(ctx, ofMark, definition.Country)
		}
	}
	for i := range slots {
		if coinID, ok := identifiedBy(*slots[i].Release, owned[slots[i].MintMark]); ok {
			fill(&slots[i], byID[coinID])
		}
	}
	return slots, nil
}

// germanMintMarks are the letters of Germany's mints: Berlin, Munich,
// Stuttgart, Karlsruhe and Hamburg.
var germanMintMarks = []string{"A", "D", "F", "G", "J"}

// germanMintCities are the mints' names in the languages a coin may give them.
var germanMintCities = map[string]string{
	"berlin": "A", "berlim": "A", "münchen": "D", "munchen": "D", "muenchen": "D", "munich": "D", "munique": "D",
	"stuttgart": "F", "estugarda": "F", "karlsruhe": "G", "hamburg": "J", "hamburgo": "J",
}

var (
	mintMarkInBrackets = regexp.MustCompile(`\(([ADFGJ])\)`)
	mintMarkAlone      = regexp.MustCompile(`(?:^|[\s,;/-])([ADFGJ])(?:$|[\s,;/-])`)
)

// GermanMintMark reads a German coin's mint mark from its mint: "D",
// "Munique (D)", "Hamburgo"; "" when it says none, or names several mints
// (Numista's list of the mints a type was struck in).
func GermanMintMark(mint string) string {
	mint = strings.TrimSpace(mint)
	if len(mint) == 1 && strings.Contains("ADFGJ", strings.ToUpper(mint)) {
		return strings.ToUpper(mint)
	}
	if match := mintMarkInBrackets.FindStringSubmatch(mint); match != nil {
		return match[1]
	}
	lower := strings.ToLower(mint)
	named := map[string]bool{}
	for city, letter := range germanMintCities {
		if strings.Contains(lower, city) {
			named[letter] = true
		}
	}
	if len(named) == 1 {
		for letter := range named {
			return letter
		}
	}
	if len(named) == 0 {
		if match := mintMarkAlone.FindStringSubmatch(mint); match != nil {
			return match[1]
		}
	}
	return ""
}

// byMintMark groups coins by the German mint mark they bear; those without one are left out.
func byMintMark(coins []models.Coin) map[string][]models.Coin {
	groups := map[string][]models.Coin{}
	for _, coin := range coins {
		if mark := GermanMintMark(coin.Mint); mark != "" {
			groups[mark] = append(groups[mark], coin)
		}
	}
	return groups
}

// MarkWishlist tells the slots not filled which coin of the wishlist is
// theirs: a catalogue's or a joint issue's when the wishlist coin is that
// coin of the catalogue (as the catalogue finds it), a type set's when it is
// of that Numista type, an extinct country's when it is of that country. The filled slots are left without their catalogue
// coin, which is only there to save one to the wishlist.
func (s *SetChecklistService) MarkWishlist(ctx context.Context, userID uint, slots []ChecklistSlot) error {
	countries := map[string]bool{}
	types, extinct := false, false
	for i := range slots {
		switch {
		case slots[i].Owned:
			slots[i].Release = nil
		case slots[i].Release != nil:
			countries[slots[i].Release.Country] = true
		case typeSlotID(slots[i].Key) != 0:
			types = true
		case slots[i].Extinct != "":
			extinct = true
		}
	}
	if len(countries) == 0 && !types && !extinct {
		return nil
	}
	wishlist, err := s.coins.WishlistCoinsWithReferences(userID, models.CoinKindCoin)
	if err != nil || len(wishlist) == 0 {
		return err
	}
	byType := map[int]uint{}
	// Only a coin of one of the slots' countries can be one of theirs; a
	// slot of a mint, only a coin of its mint mark.
	queries := map[string][]CoinPhotoQuery{}
	for i := range wishlist {
		if id := NumistaTypeIDForCoin(&wishlist[i]); id != 0 && byType[id] == 0 {
			byType[id] = wishlist[i].ID
		}
		if countries[CatalogueCountryCode(wishlist[i].Country)] {
			query := CoinPhotoQueryFor(&wishlist[i])
			query.CachedTypesOnly = true
			queries[""] = append(queries[""], query)
			if mark := GermanMintMark(wishlist[i].Mint); mark != "" {
				queries[mark] = append(queries[mark], query)
			}
		}
	}
	byExtinct := map[string]uint{}
	if extinct {
		byExtinct = extinctWishlist(wishlist)
	}
	keys := map[string]map[string]uint{}
	for mark, ofMark := range queries {
		keys[mark] = s.releases.OwnedKeys(ctx, ofMark, s.photos)
	}
	for i := range slots {
		slot := &slots[i]
		if slot.Owned {
			continue
		}
		var coinID uint
		if slot.Release != nil {
			coinID, _ = identifiedBy(*slot.Release, keys[slot.MintMark])
		} else if id := typeSlotID(slot.Key); id != 0 {
			coinID = byType[id]
		} else if slot.Extinct != "" {
			coinID = byExtinct[slot.Extinct]
		}
		if coinID != 0 {
			slot.Wishlist, slot.WishlistCoinID = true, coinID
		}
	}
	return nil
}

// typeSlotID is the Numista type of a type set's slot ("type:1234"); 0 for another slot.
func typeSlotID(key string) int {
	var id int
	if _, err := fmt.Sscanf(key, "type:%d", &id); err != nil {
		return 0
	}
	return id
}

// fill puts a collection coin in a slot (or marks it filled when the coin
// is not known).
func fill(slot *ChecklistSlot, coin *models.Coin) {
	slot.Owned = true
	if coin == nil {
		return
	}
	slot.CoinID, slot.CoinName, slot.CoinImage, slot.CoinValue = coin.ID, coin.Name, coinPhoto(coin), coin.CurrentValue
}

// coinPhoto is the photo a coin is known by: its obverse, else its first.
func coinPhoto(coin *models.Coin) string {
	for _, image := range coin.Images {
		if image.ImageType == models.ImageTypeObverse {
			return image.FilePath
		}
	}
	for _, image := range coin.Images {
		if image.IsPrimary {
			return image.FilePath
		}
	}
	if len(coin.Images) > 0 {
		return coin.Images[0].FilePath
	}
	return ""
}

// euroCountryCodes are the catalogue's countries, in ISO code order.
func euroCountryCodes() []string {
	codes := make([]string, 0, len(ecbCountryCodes))
	for _, code := range ecbCountryCodes {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

// isEuroCoin tells a coin in euros (a cent to a collector coin) from one of
// the currencies before.
func isEuroCoin(coin *models.Coin) bool {
	if coin.Year == nil {
		return false
	}
	if _, _, ok := euroCoin(coin.Denomination, *coin.Year, coin.Country); ok {
		return true
	}
	return *coin.Year >= 1999 && strings.Contains(foldASCII(coin.Denomination), "euro")
}

// euroCountries: a slot for each euro country, filled by a coin in euros of
// it (one with a photo first).
func (s *SetChecklistService) euroCountries(coins []models.Coin) []ChecklistSlot {
	best := map[string]*models.Coin{}
	for i := range coins {
		coin := &coins[i]
		code := CatalogueCountryCode(coin.Country)
		if code == "" || !isEuroCoin(coin) {
			continue
		}
		if current := best[code]; current == nil || coinPhoto(current) == "" && coinPhoto(coin) != "" {
			best[code] = coin
		}
	}
	year := s.now().Year()
	slots := []ChecklistSlot{}
	for _, code := range euroCountryCodes() {
		slot := ChecklistSlot{Key: "country:" + code, Country: code}
		// The country's €1, as the ECB shows it.
		for _, y := range []int{year, year - 1} {
			if image, page := EcbNationalSideImage("1 euro", y, CatalogueCountryName(code)); image != "" {
				slot.ImageURL, slot.PageURL = image, page
				break
			}
		}
		if coin := best[code]; coin != nil {
			fill(&slot, coin)
			slot.Year = *coin.Year
		}
		slots = append(slots, slot)
	}
	return slots
}

// JointIssue is the euro area's joint issue of a year; nil when it had none.
func (s *SetChecklistService) JointIssue(ctx context.Context, year int) *JointIssue {
	return s.releases.JointIssue(ctx, year)
}

// jointIssue: a slot for each country's version of a joint issue, filled by
// the collection's coin of it.
func (s *SetChecklistService) jointIssue(ctx context.Context, year int, coins []models.Coin, byID map[uint]*models.Coin) []ChecklistSlot {
	issue := s.releases.JointIssue(ctx, year)
	if issue == nil {
		return []ChecklistSlot{}
	}
	// Only the collection's coins of that year can be one of its versions.
	ofYear := []models.Coin{}
	for _, coin := range coins {
		if coin.Year != nil && *coin.Year == year {
			ofYear = append(ofYear, coin)
		}
	}
	owned := s.ownedCatalogueKeys(ctx, ofYear, "")
	slots := make([]ChecklistSlot, 0, len(issue.Coins))
	for _, coin := range issue.Coins {
		slot := ChecklistSlot{
			Key: "joint:" + coin.Country, Title: issue.Title, Country: coin.Country, Year: issue.Year, FaceValue: 2,
			ImageURL: coin.ImageURL, PageURL: issue.PageURL,
			Release: &CoinRelease{
				Source: "ecb", Kind: "commemorative", Country: coin.Country, Title: issue.Title, FaceValue: 2,
				ImageURL: coin.ImageURL, PageURL: issue.PageURL, From: fmt.Sprintf("%d-01", issue.Year), To: fmt.Sprintf("%d-12", issue.Year),
				Keys: []string{coin.ImageURL},
			},
		}
		if coinID, ok := owned[coin.ImageURL]; ok {
			fill(&slot, byID[coinID])
		}
		slots = append(slots, slot)
	}
	return slots
}

// annualSeriesCoins are the eight euro coins of a year, as euroCoin names them.
var annualSeriesCoins = []struct {
	key   string
	label string
	value float64
}{
	{"1cent", "1 cent", 0.01}, {"2cent", "2 cent", 0.02}, {"5cent", "5 cent", 0.05}, {"10cent", "10 cent", 0.1},
	{"20cent", "20 cent", 0.2}, {"50cent", "50 cent", 0.5}, {"1euro", "1 euro", 1}, {"2euro", "2 euro", 2},
}

// annualSeries: a country's eight regular coins of a year, each filled by
// a coin of the collection of that value, country and year (not a
// commemorative).
func annualSeries(definition ChecklistDefinition, coins []models.Coin) []ChecklistSlot {
	country := CatalogueCountryName(definition.Country)
	filled := map[string]*models.Coin{}
	for i := range coins {
		coin := &coins[i]
		if coin.Year == nil || *coin.Year != definition.Year || CatalogueCountryCode(coin.Country) != definition.Country {
			continue
		}
		if CoinPhotoQueryFor(coin).Subject != "" {
			continue
		}
		if _, key, ok := euroCoin(coin.Denomination, *coin.Year, coin.Country); ok {
			if current := filled[key]; current == nil || coinPhoto(current) == "" && coinPhoto(coin) != "" {
				filled[key] = coin
			}
		}
	}
	slots := make([]ChecklistSlot, 0, len(annualSeriesCoins))
	for _, value := range annualSeriesCoins {
		slot := ChecklistSlot{Key: "annual:" + value.key, Country: definition.Country, Year: definition.Year, FaceValue: value.value}
		slot.ImageURL, slot.PageURL = EcbNationalSideImage(value.label, definition.Year, country)
		if coin := filled[value.key]; coin != nil {
			fill(&slot, coin)
		}
		slots = append(slots, slot)
	}
	return slots
}
