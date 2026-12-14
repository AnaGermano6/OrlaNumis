package services

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// MonetarySystemSuggestion is a monetary system proposed for an item of the
// collection that has none.
type MonetarySystemSuggestion struct {
	CoinID       uint   `json:"coinId" example:"1488"`
	Kind         string `json:"kind" enums:"coin,banknote" example:"coin"`
	Name         string `json:"name" example:"50 Escudos 1968"`
	Country      string `json:"country,omitempty" example:"Portugal"`
	Year         *int   `json:"year,omitempty" example:"1968"`
	Denomination string `json:"denomination,omitempty" example:"50 Escudos"`
	// MonetarySystem is as a coin stores it ("Euro", "Escudo (1911-2001)").
	MonetarySystem string `json:"monetarySystem" example:"Escudo (1911-2001)"`
	// Source is where it was found: the item's Numista type, as the app keeps
	// it (sure), or its country and year (from the collection's other items,
	// the euro or the escudo), a guess to check.
	Source string `json:"source" enums:"numista,country" example:"numista"`
}

const (
	monetarySourceNumista = "numista"
	monetarySourceCountry = "country"
	portugueseEscudo      = "Escudo (1911-2001)"
	euroSystem            = "Euro"
)

// euroFromYear is, for each member of the euro area (as the app writes the
// countries), the first year all its new coins are in euros: 2002 for
// those whose 1999–2001 coins can still be the old currency's. The small
// states that strike coins of their own currency too (San Marino's scudi,
// Andorra's diners) are left out.
var euroFromYear = map[string]int{
	"alemanha": 2002, "austria": 2002, "belgica": 2002, "espanha": 2002, "finlandia": 2002,
	"franca": 2002, "grecia": 2002, "irlanda": 2002, "italia": 2002, "luxemburgo": 2002,
	"paises baixos": 2002, "portugal": 2002, "eslovenia": 2007, "chipre": 2008, "malta": 2008,
	"eslovaquia": 2009, "estonia": 2011, "letonia": 2014, "lituania": 2015, "croacia": 2023,
}

// monetarySystemYears reads the years of a system from its name, as Numista
// writes them ("Escudo (1911-2001)", "Euro (2002-hoje)"); ok is false when it
// names none. A system still in use runs to the far future.
var monetarySystemYears = regexp.MustCompile(`\((\d{3,4})\s*[-–]\s*(\d{3,4})?[^)]*\)\s*$`)

func yearsOfMonetarySystem(system string) (from, to int, ok bool) {
	match := monetarySystemYears.FindStringSubmatch(system)
	if match == nil {
		return 0, 0, false
	}
	from, _ = strconv.Atoi(match[1])
	to = 9999
	if match[2] != "" {
		to, _ = strconv.Atoi(match[2])
	}
	return from, to, from <= to
}

// monetarySpan is the years a system was used in a country, as the
// collection shows it.
type monetarySpan struct {
	system   string
	from, to int
}

// SuggestMonetarySystems proposes, for each item with no monetary system,
// the one of its Numista type (numista gives it, "" when the type is not
// kept), or failing that the only one its country used in its year: among
// the collection's other items (those numista gives included), then the
// euro (a face value in euros, or a member of the euro area since it joined)
// and Portugal's escudo (1911–2001). Items with no clue are left out.
func SuggestMonetarySystems(coins []models.Coin, numista func(*models.Coin) string) []MonetarySystemSuggestion {
	suggestions := []MonetarySystemSuggestion{}
	// What the collection says: each country's systems with their years.
	years := map[string]map[string][2]int{}
	note := func(country, system string, year *int) {
		country, system = foldCountry(country), strings.TrimSpace(system)
		if country == "" || system == "" {
			return
		}
		if years[country] == nil {
			years[country] = map[string][2]int{}
		}
		span, seen := years[country][system]
		if year != nil {
			if !seen || *year < span[0] {
				span[0] = *year
			}
			if !seen || *year > span[1] {
				span[1] = *year
			}
		} else if !seen {
			span = [2]int{0, -1}
		}
		years[country][system] = span
	}
	pending := []*models.Coin{}
	for i := range coins {
		coin := &coins[i]
		if strings.TrimSpace(coin.MonetarySystem) != "" {
			note(coin.Country, coin.MonetarySystem, coin.Year)
			continue
		}
		if system := strings.TrimSpace(numista(coin)); system != "" {
			note(coin.Country, system, coin.Year)
			suggestions = append(suggestions, monetarySuggestion(coin, system, monetarySourceNumista))
			continue
		}
		pending = append(pending, coin)
	}
	spans := map[string][]monetarySpan{}
	for country, systems := range years {
		for system, span := range systems {
			from, to, named := yearsOfMonetarySystem(system)
			if !named {
				from, to = span[0], span[1]
			}
			if from <= to {
				spans[country] = append(spans[country], monetarySpan{system: system, from: from, to: to})
			}
		}
	}
	for _, coin := range pending {
		if system := monetarySystemByCountry(coin, spans[foldCountry(coin.Country)]); system != "" {
			suggestions = append(suggestions, monetarySuggestion(coin, system, monetarySourceCountry))
		}
	}
	sort.SliceStable(suggestions, func(a, b int) bool { return suggestions[a].CoinID < suggestions[b].CoinID })
	return suggestions
}

// monetarySystemByCountry is the only system of spans (the collection's for
// the coin's country) that covers its year, or else the euro or the escudo;
// "" when none, or more than one, does.
func monetarySystemByCountry(coin *models.Coin, spans []monetarySpan) string {
	if coin.Year != nil {
		found := ""
		for _, span := range spans {
			if *coin.Year < span.from || *coin.Year > span.to || span.system == found {
				continue
			}
			if found != "" {
				return ""
			}
			found = span.system
		}
		if found != "" {
			return found
		}
	}
	if faceValueInEuros.MatchString(strings.ToLower(coin.Denomination)) {
		return euroSystem
	}
	if coin.Year == nil {
		return ""
	}
	country := foldCountry(coin.Country)
	if from, ok := euroFromYear[country]; ok && *coin.Year >= from && *coin.Year <= time.Now().Year()+1 {
		return euroSystem
	}
	if country == "portugal" && *coin.Year >= 1911 && *coin.Year <= 2001 {
		return portugueseEscudo
	}
	return ""
}

func monetarySuggestion(coin *models.Coin, system, source string) MonetarySystemSuggestion {
	kind := coin.Kind
	if kind == "" {
		kind = models.CoinKindCoin
	}
	return MonetarySystemSuggestion{
		CoinID: coin.ID, Kind: kind, Name: coin.Name, Country: coin.Country, Year: coin.Year,
		Denomination: coin.Denomination, MonetarySystem: system, Source: source,
	}
}

// MonetarySystemSuggestionService proposes a monetary system for the items
// of a collection that have none, from the Numista types the app keeps (it
// never asks Numista) and from their countries and years.
type MonetarySystemSuggestionService struct {
	coins   *repository.CoinRepository
	catalog *NumistaCatalogService
}

// NewMonetarySystemSuggestionService creates the service; catalog may be nil
// (then only the countries and years are read).
func NewMonetarySystemSuggestionService(coins *repository.CoinRepository, catalog *NumistaCatalogService) *MonetarySystemSuggestionService {
	return &MonetarySystemSuggestionService{coins: coins, catalog: catalog}
}

// Suggestions proposes a monetary system for each item of userID's
// collection (not the wishlist) that has none (see SuggestMonetarySystems).
func (s *MonetarySystemSuggestionService) Suggestions(userID uint) ([]MonetarySystemSuggestion, error) {
	coins, err := s.coins.ListForMonetarySystems(userID)
	if err != nil {
		return nil, err
	}
	return SuggestMonetarySystems(coins, s.numistaSystem), nil
}

// numistaSystem is the monetary system of the coin's Numista type, when the
// app keeps the type; "" otherwise.
func (s *MonetarySystemSuggestionService) numistaSystem(coin *models.Coin) string {
	if s.catalog == nil {
		return ""
	}
	typeID := NumistaTypeIDForCoin(coin)
	if typeID == 0 {
		return ""
	}
	if detail := s.catalog.cachedTypeDetail(typeID); detail != nil {
		return detail.MonetarySystem
	}
	return ""
}
