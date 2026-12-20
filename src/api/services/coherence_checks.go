package services

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// What does not agree in a collection item, as Saúde › Completar dados ›
// Coerência names it.
const (
	// The year is after next year.
	CoherenceFutureYear = "futureYear"
	// A euro coin or banknote dated before 1999, when the euro began.
	CoherenceEuroBefore1999 = "euroBefore1999"
	// Bought more than a year before its year (a pre-order is a year at most).
	CoherenceBoughtBeforeMade = "boughtBeforeMade"
	// Bought on a day still to come.
	CoherenceBoughtInFuture = "boughtInFuture"
	// The year in its name is not its year.
	CoherenceNameYear = "nameYear"
	// The face value in its name is not its face value.
	CoherenceNameValue = "nameValue"
	// Its year is not among its Numista type's, as the app keeps them.
	CoherenceTypeYears = "typeYears"
	// Another item of its Numista type has another face value.
	CoherenceSameTypeValue = "sameTypeValue"
	// Another item of its Numista type has another country.
	CoherenceSameTypeCountry = "sameTypeCountry"
)

// CoherenceIssue is one thing that does not agree in an item: Found is what
// the item says, Expected what the other side says (the name, its Numista
// type, another item of its type).
type CoherenceIssue struct {
	Code     string `json:"code" enums:"futureYear,euroBefore1999,boughtBeforeMade,boughtInFuture,nameYear,nameValue,typeYears,sameTypeValue,sameTypeCountry" example:"typeYears"`
	Found    string `json:"found" example:"1946"`
	Expected string `json:"expected,omitempty" example:"1941"`
	// The Numista type (typeYears) and its title.
	NumistaTypeID int    `json:"numistaTypeId,omitempty" example:"18129"`
	TypeTitle     string `json:"typeTitle,omitempty" example:"1 Franc (aluminium, heavy type)"`
	// The other item of the same type (sameTypeValue, sameTypeCountry).
	OtherCoinID uint   `json:"otherCoinId,omitempty" example:"1488"`
	OtherName   string `json:"otherName,omitempty" example:"1 franco 1941 – França"`
}

// CoherenceItem is an item of the collection with what does not agree in it.
type CoherenceItem struct {
	CoinID       uint             `json:"coinId" example:"1487"`
	Kind         string           `json:"kind" enums:"coin,banknote" example:"coin"`
	Name         string           `json:"name" example:"1 franco 1946 – França"`
	Country      string           `json:"country,omitempty" example:"França"`
	Year         *int             `json:"year,omitempty" example:"1946"`
	Denomination string           `json:"denomination,omitempty" example:"1 Franco"`
	ImagePath    string           `json:"imagePath,omitempty" example:"uploads/coins/1487/obverse.jpg"`
	Issues       []CoherenceIssue `json:"issues"`
}

// CoherenceChecks are the collection's items in which something does not
// agree, and how many items were checked.
type CoherenceChecks struct {
	Items   []CoherenceItem `json:"items"`
	Checked int             `json:"checked" example:"472"`
}

// Coherence finds what does not agree in the items of userID's collection,
// by country and name: their year, purchase date, name and face value
// against each other, against their Numista type's years (as the app keeps
// them: no Numista request is made) and against the other items of their
// type. Only what is surely wrong: a year an undated or other-calendar type
// is given by convention is not checked, nor one after the years the app
// keeps of the type when Numista may not list it yet.
func (s *DataSuggestionService) Coherence(userID uint, now time.Time) (CoherenceChecks, error) {
	result := CoherenceChecks{Items: []CoherenceItem{}}
	coins, err := s.coins.ListCollectionItems(userID)
	if err != nil {
		return result, err
	}
	result.Checked = len(coins)
	issues := make([][]CoherenceIssue, len(coins))
	byType := map[int][]int{}
	for i := range coins {
		coin := &coins[i]
		issues[i] = coinCoherence(coin, now)
		if typeID := NumistaTypeIDForCoin(coin); typeID > 0 {
			byType[typeID] = append(byType[typeID], i)
			if issue, ok := s.typeYears(coin, typeID); ok {
				issues[i] = append(issues[i], issue)
			}
		}
	}
	for _, indexes := range byType {
		for _, i := range indexes {
			issues[i] = append(issues[i], sameTypeCoherence(coins, i, indexes)...)
		}
	}
	for i := range coins {
		if len(issues[i]) == 0 {
			continue
		}
		coin := &coins[i]
		result.Items = append(result.Items, CoherenceItem{
			CoinID: coin.ID, Kind: coin.Kind, Name: coin.Name, Country: coin.Country, Year: coin.Year,
			Denomination: coin.Denomination, ImagePath: coinImagePath(coin.Images), Issues: issues[i],
		})
	}
	return result, nil
}

var euroWord = regexp.MustCompile(`\beuros?\b`)

// coinCoherence is what does not agree within an item.
func coinCoherence(coin *models.Coin, now time.Time) []CoherenceIssue {
	var issues []CoherenceIssue
	if coin.Year != nil {
		year := *coin.Year
		if year > now.Year()+1 {
			issues = append(issues, CoherenceIssue{Code: CoherenceFutureYear, Found: strconv.Itoa(year)})
		}
		euro := euroWord.MatchString(foldASCII(coin.Denomination)) || foldASCII(coin.MonetarySystem) == "euro"
		if euro && year > 0 && year < 1999 {
			issues = append(issues, CoherenceIssue{Code: CoherenceEuroBefore1999, Found: strconv.Itoa(year)})
		}
		if coin.PurchaseDate != nil && coin.PurchaseDate.Year() < year-1 {
			issues = append(issues, CoherenceIssue{Code: CoherenceBoughtBeforeMade, Found: coin.PurchaseDate.Format(time.DateOnly), Expected: strconv.Itoa(year)})
		}
		if named, ok := nameYear(coin); ok && named != year {
			issues = append(issues, CoherenceIssue{Code: CoherenceNameYear, Found: strconv.Itoa(year), Expected: strconv.Itoa(named)})
		}
	}
	if coin.PurchaseDate != nil && coin.PurchaseDate.Format(time.DateOnly) > now.Format(time.DateOnly) {
		issues = append(issues, CoherenceIssue{Code: CoherenceBoughtInFuture, Found: coin.PurchaseDate.Format(time.DateOnly)})
	}
	if named, value, ok := nameValue(coin); ok {
		if own, ok := faceNumber(coin.Denomination); ok && own != value {
			issues = append(issues, CoherenceIssue{Code: CoherenceNameValue, Found: coin.Denomination, Expected: named})
		}
	}
	return issues
}

// nameYear is the year an item's name gives right after the face value it
// starts with ("50 pfennig 1950 J – Alemanha": 1950; "10 cêntimos de euro
// 2002" for 10 Cêntimos de euro: 2002); none when the name does not start
// with a face value, or the year is before Christ.
func nameYear(coin *models.Coin) (int, bool) {
	head, _, _ := strings.Cut(coin.Name, " – ")
	words := strings.Fields(head)
	count := len(strings.Fields(coin.Denomination))
	if count == 0 || len(words) <= count || foldASCII(strings.Join(words[:count], " ")) != foldASCII(strings.Join(strings.Fields(coin.Denomination), " ")) {
		// Another face value than the item's ("5 francos 1993" for 50 Francos).
		if _, _, ok := nameValue(coin); !ok {
			return 0, false
		}
		count = 2
	}
	if len(words) <= count {
		return 0, false
	}
	word := words[count]
	if len(word) < 3 || len(word) > 4 || strings.Trim(word, "0123456789") != "" {
		return 0, false
	}
	if len(words) > count+1 && regexp.MustCompile(`(?i)^(a\.?\s?c\.?|bc|bce)$`).MatchString(words[count+1]) {
		return 0, false
	}
	year, err := strconv.Atoi(word)
	return year, err == nil
}

// nameValue is the face value an item's name starts with ("5 francos 1993"
// gives "5 francos", 5); none when it starts with no number.
func nameValue(coin *models.Coin) (string, float64, bool) {
	head, _, _ := strings.Cut(coin.Name, " – ")
	words := strings.Fields(head)
	if len(words) < 2 {
		return "", 0, false
	}
	named := words[0] + " " + words[1]
	value, ok := faceNumber(named)
	return named, value, ok
}

// faceNumber is the number a face value starts with: "2,5 escudos" 2.5,
// "½ penny" and "1/2 penny" 0.5, "10.000 reis" 10000; none without one.
func faceNumber(denomination string) (float64, bool) {
	number, _, _ := strings.Cut(strings.TrimSpace(denomination), " ")
	if top, bottom, isFraction := strings.Cut(number, "/"); isFraction {
		a, errA := strconv.ParseFloat(top, 64)
		b, errB := strconv.ParseFloat(bottom, 64)
		if errA != nil || errB != nil || b == 0 {
			return 0, false
		}
		return a / b, true
	}
	if !denominationNumber.MatchString(number + " x") {
		return 0, false
	}
	value, err := strconv.ParseFloat(plainNumber(number), 64)
	return value, err == nil
}

// numistaIssueDates are a type's issues as Numista gives them: the date on
// the coin (year) and its Gregorian year, or, undated, the years it was made.
type numistaIssueDates struct {
	IsDated       bool `json:"is_dated"`
	Year          *int `json:"year"`
	GregorianYear *int `json:"gregorian_year"`
}

// typeYears tells an item whose year is not among the years of its Numista
// type's issues the app keeps: before the first, or after the last when
// Numista would have listed it (two years before the issues were fetched).
// A type with an undated issue (its year is a convention) or dated in
// another calendar (the year on the coin far from the Gregorian one) is
// not checked.
func (s *DataSuggestionService) typeYears(coin *models.Coin, typeID int) (CoherenceIssue, bool) {
	if coin.Year == nil || s.catalog == nil {
		return CoherenceIssue{}, false
	}
	entry := s.catalog.cache.find(fmt.Sprintf("issues:%d", typeID))
	if entry == nil {
		return CoherenceIssue{}, false
	}
	var issues []numistaIssueDates
	if err := json.Unmarshal([]byte(entry.Payload), &issues); err != nil || len(issues) == 0 {
		return CoherenceIssue{}, false
	}
	first, last := 0, 0
	for i, issue := range issues {
		if !issue.IsDated || issue.Year == nil {
			return CoherenceIssue{}, false
		}
		low, high := *issue.Year, *issue.Year
		if issue.GregorianYear != nil {
			gregorian := *issue.GregorianYear
			if gregorian-*issue.Year > 1 || *issue.Year-gregorian > 1 {
				return CoherenceIssue{}, false
			}
			low, high = min(low, gregorian), max(high, gregorian)
		}
		if i == 0 || low < first {
			first = low
		}
		if i == 0 || high > last {
			last = high
		}
	}
	year := *coin.Year
	if year >= first && (year <= last || year > entry.FetchedAt.Year()-2) {
		return CoherenceIssue{}, false
	}
	expected := strconv.Itoa(first)
	if last != first {
		expected += "–" + strconv.Itoa(last)
	}
	issue := CoherenceIssue{Code: CoherenceTypeYears, Found: strconv.Itoa(year), Expected: expected, NumistaTypeID: typeID}
	if detail := s.catalog.cachedTypeDetail(typeID); detail != nil {
		issue.TypeTitle = detail.Title
	}
	return issue, true
}

// sameTypeCoherence is what does not agree between coins[i] and the other
// items of its Numista type (indexes): the first with another face value,
// the first with another country.
func sameTypeCoherence(coins []models.Coin, i int, indexes []int) []CoherenceIssue {
	coin := &coins[i]
	var issues []CoherenceIssue
	own, hasValue := faceNumber(coin.Denomination)
	value, country := false, false
	for _, j := range indexes {
		if j == i {
			continue
		}
		other := &coins[j]
		if !value && hasValue {
			if theirs, ok := faceNumber(other.Denomination); ok && theirs != own {
				value = true
				issues = append(issues, CoherenceIssue{Code: CoherenceSameTypeValue, Found: coin.Denomination, Expected: other.Denomination, OtherCoinID: other.ID, OtherName: other.Name})
			}
		}
		if !country && coin.Country != "" && other.Country != "" && foldASCII(coin.Country) != foldASCII(other.Country) {
			country = true
			issues = append(issues, CoherenceIssue{Code: CoherenceSameTypeCountry, Found: coin.Country, Expected: other.Country, OtherCoinID: other.ID, OtherName: other.Name})
		}
	}
	return issues
}
