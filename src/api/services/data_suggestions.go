package services

import (
	"errors"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// What Saúde › Completar dados proposes from what the app keeps of the
// items' Numista types, with no request to Numista, or lists to fill at once.
const (
	DataFieldDenomination = "denomination"
	DataFieldCountry      = "country"
	DataFieldMaterial     = "material"
	DataFieldMintLocation = "mintLocation"
	DataFieldGrade        = "grade"
)

// ErrUnknownDataField is returned for a field Completar dados does not fill.
var ErrUnknownDataField = errors.New("field must be denomination, country, material, mintLocation or grade")

// DataSuggestion is a value proposed for what an item of the collection
// lacks, or, for the grade, an item to give one to.
type DataSuggestion struct {
	CoinID       uint   `json:"coinId" example:"1715"`
	Kind         string `json:"kind" enums:"coin,banknote" example:"coin"`
	Name         string `json:"name" example:"2 euro 2021 – Presidência Portuguesa do Conselho da União Europeia"`
	Country      string `json:"country,omitempty" example:"Portugal"`
	Year         *int   `json:"year,omitempty" example:"2021"`
	Denomination string `json:"denomination,omitempty" example:"2 Euro"`
	// ImagePath is the item's primary (or obverse, or first) image, if any.
	ImagePath string `json:"imagePath,omitempty" example:"uploads/coins/1715/obverse.jpg"`
	// Value is what the item will store: its face value, country, material
	// ("Copper-nickel") or mint (as the collection writes it, linked to its
	// place on the map); none for the grade, which the user picks.
	Value string `json:"value,omitempty" example:"Imprensa Nacional - Casa da Moeda"`
	// Written is the mint the item has, which names no place on the map
	// (mintLocation only).
	Written string `json:"written,omitempty" example:"Lisboa"`
	// NeedsValue tells, for the grade, that the item is linked to Numista
	// and has no value (missing) or an old one (stale): once graded, Numista
	// can price it.
	NeedsValue string `json:"needsValue,omitempty" enums:"missing,stale" example:"missing"`
}

// DataSuggestions is what Completar dados proposes for one field, and how
// many items lacking it get no proposal (their Numista type is not kept, or
// says nothing for sure): UnresolvedItems lists them, to fix by hand.
type DataSuggestions struct {
	Suggestions     []DataSuggestion `json:"suggestions"`
	Unresolved      int              `json:"unresolved" example:"3"`
	UnresolvedItems []DataSuggestion `json:"unresolvedItems"`
}

// DataSuggestionService proposes what the collection's items lack.
type DataSuggestionService struct {
	coins   *repository.CoinRepository
	catalog *NumistaCatalogService
}

// NewDataSuggestionService creates the service; catalog may be nil (then
// only the grade's list is given).
func NewDataSuggestionService(coins *repository.CoinRepository, catalog *NumistaCatalogService) *DataSuggestionService {
	return &DataSuggestionService{coins: coins, catalog: catalog}
}

var dataFieldItems = map[string]string{
	DataFieldDenomination: repository.LackingDenomination,
	DataFieldCountry:      repository.LackingCountry,
	DataFieldMaterial:     repository.LackingMaterial,
	DataFieldMintLocation: repository.LackingMintLocation,
	DataFieldGrade:        repository.LackingGrade,
}

// Suggestions proposes field for the items of userID's collection that lack
// it: the face value, country or material (a coin's, from its composition)
// of their Numista type, the place on the map of mints their Numista type
// tells for sure (as SuggestMints does) when their mint names none, or, for
// the grade, every item without one.
func (s *DataSuggestionService) Suggestions(userID uint, field string) (DataSuggestions, error) {
	result := DataSuggestions{Suggestions: []DataSuggestion{}, UnresolvedItems: []DataSuggestion{}}
	item, ok := dataFieldItems[field]
	if !ok {
		return result, ErrUnknownDataField
	}
	coins, err := s.coins.ListLacking(userID, item)
	if err != nil {
		return result, err
	}
	switch field {
	case DataFieldGrade:
		now := time.Now()
		for i := range coins {
			suggestion := dataSuggestion(&coins[i], "")
			suggestion.NeedsValue = needsValue(&coins[i], now)
			result.Suggestions = append(result.Suggestions, suggestion)
		}
		return result, nil
	case DataFieldMintLocation:
		if s.catalog != nil {
			names, err := s.coins.MintNames(userID)
			if err != nil {
				return result, err
			}
			result.Suggestions = SuggestMintLocations(coins, func(coin *models.Coin) (MintClues, bool) { return cachedMintClues(s.catalog, coin) }, names)
		}
		proposed := map[uint]bool{}
		for _, suggestion := range result.Suggestions {
			proposed[suggestion.CoinID] = true
		}
		for i := range coins {
			if !proposed[coins[i].ID] {
				unresolved := dataSuggestion(&coins[i], "")
				unresolved.Written = coins[i].Mint
				result.UnresolvedItems = append(result.UnresolvedItems, unresolved)
			}
		}
		result.Unresolved = len(result.UnresolvedItems)
		return result, nil
	}
	for i := range coins {
		value := ""
		if s.catalog != nil {
			value = s.fromType(&coins[i], field)
		}
		if value == "" {
			result.UnresolvedItems = append(result.UnresolvedItems, dataSuggestion(&coins[i], ""))
			continue
		}
		result.Suggestions = append(result.Suggestions, dataSuggestion(&coins[i], value))
	}
	result.Unresolved = len(result.UnresolvedItems)
	return result, nil
}

// needsValue is, for an item linked to Numista, ValueKindMissing when it has
// no value and ValueKindStale when its value is too old to trust; else "".
func needsValue(coin *models.Coin, now time.Time) string {
	if NumistaTypeIDForCoin(coin) == 0 {
		return ""
	}
	if coin.CurrentValue == nil {
		return ValueKindMissing
	}
	if ValuationStale(coin.CurrentValueUpdatedAt, coin.PurchaseDate, now) {
		return ValueKindStale
	}
	return ""
}

// fromType is what the coin's cached Numista type says of field, or "".
func (s *DataSuggestionService) fromType(coin *models.Coin, field string) string {
	typeID := NumistaTypeIDForCoin(coin)
	if typeID == 0 {
		return ""
	}
	detail := s.catalog.cachedTypeDetail(typeID)
	if detail == nil {
		return ""
	}
	switch field {
	case DataFieldDenomination:
		return clipRunes(strings.Join(strings.Fields(detail.Denomination), " "), 200)
	case DataFieldCountry:
		country := models.NormalizeCoinCountry(detail.Issuer.Name)
		if len([]rune(country)) > 120 {
			return ""
		}
		return country
	case DataFieldMaterial:
		// A banknote's paper or polymer is not one of a coin's materials.
		if coin.Kind == models.CoinKindBanknote {
			return ""
		}
		if material := MaterialFromComposition(detail.Composition); material != models.MaterialOther {
			return string(material)
		}
	}
	return ""
}

// SuggestMintLocations proposes, for each coin whose mint names no place on
// the map of mints, the place its Numista type tells for sure (clues gives
// what the app keeps of it): the mint of the issues of the coin's year whose
// mark is what the coin's mint says ("A", "(D)"), else the mint every issue
// of its year names, else the type's only mint (see SuggestMints), when the
// map has it.
func SuggestMintLocations(coins []models.Coin, clues func(*models.Coin) (MintClues, bool), names MintNaming) []DataSuggestion {
	suggestions := []DataSuggestion{}
	for i := range coins {
		coin := &coins[i]
		if strings.TrimSpace(coin.Mint) == "" || coin.MintLocationID != nil {
			continue
		}
		known, ok := clues(coin)
		if !ok {
			continue
		}
		resolver := mintResolver{names: names, country: coin.Country}
		mints := resolver.distinct(known.Mints)
		mint, ok := resolver.ofWrittenMark(coin.Mint, coin.Year, known.Issues, mints)
		if !ok {
			mint, _, ok = resolver.ofYear(coin.Year, known.Issues, mints)
		}
		if !ok && len(mints) == 1 {
			mint, ok = mints[0], true
		}
		if !ok || !mint.onMap {
			continue
		}
		suggestion := dataSuggestion(coin, mint.name)
		suggestion.Written = coin.Mint
		suggestions = append(suggestions, suggestion)
	}
	return suggestions
}

func dataSuggestion(coin *models.Coin, value string) DataSuggestion {
	return DataSuggestion{
		CoinID:       coin.ID,
		Kind:         coin.Kind,
		Name:         coin.Name,
		Country:      coin.Country,
		Year:         coin.Year,
		Denomination: coin.Denomination,
		ImagePath:    coinImagePath(coin.Images),
		Value:        value,
	}
}

// coinImagePath is the image a coin is shown by: its primary one, else its
// obverse, else its first; "" when it has none.
func coinImagePath(images []models.CoinImage) string {
	best := -1
	rank := func(image models.CoinImage) int {
		switch {
		case image.IsPrimary:
			return 0
		case image.ImageType == models.ImageTypeObverse:
			return 1
		}
		return 2
	}
	for i := range images {
		if best < 0 || rank(images[i]) < rank(images[best]) || (rank(images[i]) == rank(images[best]) && images[i].ID < images[best].ID) {
			best = i
		}
	}
	if best < 0 {
		return ""
	}
	return images[best].FilePath
}

func clipRunes(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return strings.TrimSpace(string(runes[:limit]))
	}
	return text
}

// The photos Saúde › Completar dados adds: to the items with none, or with
// one only.
const (
	PhotoKindNone    = "none"
	PhotoKindOneSide = "oneSide"
)

// ErrUnknownPhotoKind is returned for a kind of photo gap that is not listed.
var ErrUnknownPhotoKind = errors.New("kind must be none or oneSide")

// PhotoSuggestion is an item of the collection to add photos to.
type PhotoSuggestion struct {
	CoinID       uint   `json:"coinId" example:"1715"`
	Kind         string `json:"kind" enums:"coin,banknote" example:"coin"`
	Name         string `json:"name" example:"2 euro 2021 – Presidência Portuguesa do Conselho da União Europeia"`
	Country      string `json:"country,omitempty" example:"Portugal"`
	Year         *int   `json:"year,omitempty" example:"2021"`
	Denomination string `json:"denomination,omitempty" example:"2 Euro"`
	ImagePath    string `json:"imagePath,omitempty" example:"uploads/coins/1715/obverse.jpg"`
	// Sides are the sides (obverse, reverse) the item has a photo of.
	Sides []string `json:"sides"`
	// Numista tells whether the item has a Numista type, whose catalogue
	// photos may be added; NumistaTypeID is that type.
	Numista       bool `json:"numista"`
	NumistaTypeID int  `json:"numistaTypeId,omitempty" example:"6684"`
}

// Photos lists the items of userID's collection with no photo (kind none)
// or one only (oneSide).
func (s *DataSuggestionService) Photos(userID uint, kind string) ([]PhotoSuggestion, error) {
	item := repository.LackingImages
	switch kind {
	case PhotoKindNone:
	case PhotoKindOneSide:
		item = repository.LackingImageCoverage
	default:
		return nil, ErrUnknownPhotoKind
	}
	coins, err := s.coins.ListLacking(userID, item)
	if err != nil {
		return nil, err
	}
	photos := make([]PhotoSuggestion, 0, len(coins))
	for i := range coins {
		coin := &coins[i]
		sides := []string{}
		for _, image := range coin.Images {
			if image.ImageType == models.ImageTypeObverse || image.ImageType == models.ImageTypeReverse {
				sides = append(sides, string(image.ImageType))
			}
		}
		photos = append(photos, PhotoSuggestion{
			CoinID: coin.ID, Kind: coin.Kind, Name: coin.Name, Country: coin.Country, Year: coin.Year,
			Denomination: coin.Denomination, ImagePath: coinImagePath(coin.Images), Sides: sides,
			Numista: NumistaTypeIDForCoin(coin) > 0, NumistaTypeID: NumistaTypeIDForCoin(coin),
		})
	}
	return photos, nil
}
