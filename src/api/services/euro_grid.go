package services

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/briandenicola/ancient-coins-api/models"
)

// EuroGridValues are the eight euro face values of the grid, from the
// highest, as euroCoin names them.
var EuroGridValues = []string{"2euro", "1euro", "50cent", "20cent", "10cent", "5cent", "2cent", "1cent"}

// EuroGridCoin is a euro circulation coin of a series in the grid: its face
// value, the ECB's image of its side, and the years of the series the
// collection has it of.
type EuroGridCoin struct {
	Value string `json:"value" example:"2euro" enums:"2euro,1euro,50cent,20cent,10cent,5cent,2cent,1cent"`
	// ImageURL is the ECB's image; absent when the ECB shows none for the
	// country or the series.
	ImageURL   string `json:"imageUrl,omitempty"`
	OwnedYears []int  `json:"ownedYears"`
}

// EuroGridSeries is a series of a country's circulation coins (a new
// monarch, pope or design) or of the common side: its years and its eight
// coins.
type EuroGridSeries struct {
	From int `json:"from" example:"2014"`
	// To is its last year; absent while it is still struck.
	To    int            `json:"to,omitempty" example:"2023"`
	Coins []EuroGridCoin `json:"coins"`
}

// EuroGridCountry is a euro country's circulation coins, series by series,
// oldest first.
type EuroGridCountry struct {
	Country string           `json:"country" example:"BE"`
	Series  []EuroGridSeries `json:"series"`
}

// EuroCommonSides is the common side of the euro coins: the first map of
// Europe, and the new one from 2007 (€2 to 10 cent; 1 to 5 cent stay).
func EuroCommonSides() []EuroGridSeries {
	series := []EuroGridSeries{{From: 1999, To: 2006}, {From: 2007}}
	for i := range series {
		for _, value := range EuroGridValues {
			images := ecbCommonSideImages[value]
			series[i].Coins = append(series[i].Coins, EuroGridCoin{
				Value:      value,
				ImageURL:   ecbBaseURL + "/euro/coins/common/shared/img/" + images[i],
				OwnedYears: []int{},
			})
		}
	}
	return series
}

// EuroCirculationGrid lists each euro country's circulation coins (by its
// ISO code, alphabetically), series by series from its first euro coins to
// thisYear: the ECB's image of each coin's national side, and the years of
// the series the collection has a coin of that value of (not a
// commemorative, not wanted). A series starts where the ECB shows a new
// design of any of the eight coins, and where the ECB's designs end (a
// new monarch it does not show yet); Estonia, Slovenia and Monaco, whose
// ECB pages are unavailable, have one series without images.
func EuroCirculationGrid(coins []models.Coin, thisYear int) []EuroGridCountry {
	owned := map[string]map[string]map[int]bool{}
	for i := range coins {
		coin := &coins[i]
		if coin.IsWishlist || coin.Year == nil || CoinPhotoQueryFor(coin).Subject != "" {
			continue
		}
		ecbCountry, key, ok := euroCoin(coin.Denomination, *coin.Year, coin.Country)
		if !ok || *coin.Year > thisYear {
			continue
		}
		if owned[ecbCountry] == nil {
			owned[ecbCountry] = map[string]map[int]bool{}
		}
		if owned[ecbCountry][key] == nil {
			owned[ecbCountry][key] = map[int]bool{}
		}
		owned[ecbCountry][key][*coin.Year] = true
	}
	countries := []EuroGridCountry{}
	for ecbCountry, first := range euroCoinFirstYear {
		code := ecbCountryCodes[ecbCountry]
		if code == "" || first > thisYear {
			continue
		}
		page := ecbNationalSides[ecbCountry]
		starts := euroSeriesStarts(page, first, thisYear)
		country := EuroGridCountry{Country: code}
		for i, from := range starts {
			series := EuroGridSeries{From: from}
			if i+1 < len(starts) {
				series.To = starts[i+1] - 1
			}
			last := thisYear
			if series.To > 0 {
				last = series.To
			}
			for _, value := range EuroGridValues {
				coin := EuroGridCoin{Value: value, OwnedYears: []int{}}
				if page.until == 0 || from <= page.until {
					coin.ImageURL = ecbSeriesImage(page.sides[value], from)
				}
				for year := range owned[ecbCountry][value] {
					if year >= from && year <= last {
						coin.OwnedYears = append(coin.OwnedYears, year)
					}
				}
				sort.Ints(coin.OwnedYears)
				series.Coins = append(series.Coins, coin)
			}
			country.Series = append(country.Series, series)
		}
		countries = append(countries, country)
	}
	sort.Slice(countries, func(i, j int) bool { return countries[i].Country < countries[j].Country })
	return countries
}

// euroSeriesStarts are the first years of a country's series: its first
// euro coins, each new design the ECB shows of any coin, and the year after
// the ECB's designs end.
func euroSeriesStarts(page ecbNationalPage, first, thisYear int) []int {
	seen := map[int]bool{first: true}
	for _, series := range page.sides {
		for _, side := range series {
			if side.from > first && side.from <= thisYear {
				seen[side.from] = true
			}
		}
	}
	if page.until > 0 && page.until < thisYear {
		seen[page.until+1] = true
	}
	starts := make([]int, 0, len(seen))
	for year := range seen {
		starts = append(starts, year)
	}
	sort.Ints(starts)
	return starts
}

// ecbSeriesImage is the ECB's image of a coin struck from a year: its
// latest design by then.
func ecbSeriesImage(series []ecbSeries, year int) string {
	image := ""
	for _, side := range series {
		if side.from <= year {
			image = side.path
		}
	}
	if image == "" {
		return ""
	}
	return ecbBaseURL + "/euro/coins/common/shared/img/" + image
}

// EuroGridValue tells whether value is one of the eight face values of the grid.
func EuroGridValue(value string) bool {
	for _, known := range EuroGridValues {
		if value == known {
			return true
		}
	}
	return false
}

// EuroGridMintages are how many of a euro circulation coin were struck,
// year by year, as Numista lists them: each of its Numista types of the
// series' years, with their issues of those years.
type EuroGridMintages struct {
	Status string                `json:"status" enums:"ok,no_issues,unconfigured,unauthorized,quota_limited,unavailable"`
	Types  []EuroGridMintageType `json:"types"`
}

// EuroGridMintageType is a Numista type of the coin, with its issues.
type EuroGridMintageType struct {
	TypeID int                          `json:"typeId" example:"64"`
	Title  string                       `json:"title" example:"1 Euro (Philippe)"`
	Issues []models.NumistaIssueSummary `json:"issues"`
}

// A pattern (a trial strike) is no circulation coin; a regular €2 coin of
// one year says its map, type or portrait ("2 Euros - Albert II (2nd map,
// 2nd type, 2nd portrait)", Belgium 2008), a commemorative its theme.
var (
	euroGridPattern    = regexp.MustCompile(`(?i)\b(pattern|essai|probe|prova)\b`)
	euroGridDesignNote = regexp.MustCompile(`(?i)\b(map|type|portrait)\b`)
)

// euroGridCirculationType tells a Numista type of a circulation coin from a
// pattern and, among the €2 coins, from a commemorative (one design of one
// year).
func euroGridCirculationType(item models.NumistaCatalogSearchItem) bool {
	if euroGridPattern.MatchString(item.Title) {
		return false
	}
	key, _ := euroValueKey(item.Title)
	return key != "2euro" || RegularEuroType(item.Title, item.MinYear, item.MaxYear) || euroGridDesignNote.MatchString(item.Title)
}

// EuroCirculationMintages finds a country's coin of a face value ("1euro")
// struck from one year to another (to 0: still struck, until thisYear)
// among Numista's types of that issuer and value, and lists their issues of
// those years: the year, the mint mark, how many were struck. Numista's
// search of an issuer and value is kept three months, a type's issues as
// long as the shared cache keeps them.
func (s *NumistaCatalogService) EuroCirculationMintages(ctx context.Context, country, value string, from, to, thisYear int) EuroGridMintages {
	result := EuroGridMintages{Status: models.NumistaDataStatusOK, Types: []EuroGridMintageType{}}
	issuer := numistaEuroIssuers[strings.ToUpper(country)]
	amount, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSuffix(value, "euro"), "cent"))
	if issuer == "" || err != nil || !EuroGridValue(value) {
		result.Status = models.NumistaDataStatusNoIssues
		return result
	}
	last := thisYear
	if to > 0 {
		last = to
	}
	types, err := s.IssuerEuroTypes(ctx, issuer, amount, "en")
	if err != nil {
		result.Status = numistaStatusForError(err)
		return result
	}
	matches := []models.NumistaCatalogSearchItem{}
	for _, item := range types {
		key, ok := euroValueKey(item.Title)
		if !ok || key != value || item.MinYear == nil || !euroGridCirculationType(item) {
			continue
		}
		end := last
		if item.MaxYear != nil {
			end = *item.MaxYear
		}
		if *item.MinYear <= last && end >= from {
			matches = append(matches, item)
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return *matches[i].MinYear < *matches[j].MinYear })
	for _, item := range matches {
		issues, _, err := cachedNumistaIssues(ctx, s.cache, s.client.Issues, item.ID)
		if err != nil {
			if len(result.Types) == 0 {
				result.Status = numistaStatusForError(err)
				return result
			}
			continue
		}
		kept := []models.NumistaIssueSummary{}
		for _, issue := range issues {
			if issue.Year != nil && *issue.Year >= from && *issue.Year <= last {
				kept = append(kept, issue)
			}
		}
		if len(kept) > 0 {
			result.Types = append(result.Types, EuroGridMintageType{TypeID: item.ID, Title: item.Title, Issues: kept})
		}
	}
	if len(result.Types) == 0 {
		result.Status = models.NumistaDataStatusNoIssues
	}
	return result
}
