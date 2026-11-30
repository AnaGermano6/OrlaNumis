package services

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// SimilarCoinQuery is an item about to be added, as far as it is known.
type SimilarCoinQuery struct {
	Kind         string
	Name         string
	Country      string
	Denomination string
	SerialNumber string
	Year         *int
	// NumistaTypeID and NumistaIssueID are its Numista type and issue, 0 when unknown.
	NumistaTypeID  int
	NumistaIssueID int
}

// Why one of the user's items is like the one being added.
const (
	// SimilarSerial is the very banknote: its serial number.
	SimilarSerial = "serial"
	// SimilarNumista is the same Numista type, of the same year or issue.
	SimilarNumista = "numista"
	// SimilarDetails is the same country, face value, year and subject.
	SimilarDetails = "details"
	// SimilarOtherYear is the same Numista type, of another year or issue:
	// not the same coin, but worth knowing.
	SimilarOtherYear = "other_year"
)

// SimilarCoin is one of the user's items like the one being added, and why.
type SimilarCoin struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Year         *int   `json:"year,omitempty"`
	Country      string `json:"country,omitempty"`
	Denomination string `json:"denomination,omitempty"`
	Quantity     int64  `json:"quantity"`
	IsWishlist   bool   `json:"isWishlist"`
	ImagePath    string `json:"imagePath,omitempty"`
	Reason       string `json:"reason" enums:"serial,numista,details,other_year"`
}

// similarCoinLimit is how many like items are told about.
const similarCoinLimit = 6

// FindSimilarCoins returns the user's items like the one being added, the
// likest first: the very note (its serial number), the same Numista type of
// the same year or issue, the same country, face value, year and subject; and
// then the same Numista type of other years, which are other coins.
func FindSimilarCoins(rows []repository.CoinSimilarRow, query SimilarCoinQuery) []SimilarCoin {
	strength := map[string]int{SimilarSerial: 0, SimilarNumista: 1, SimilarDetails: 2, SimilarOtherYear: 3}
	found := []SimilarCoin{}
	for _, row := range rows {
		reason := similarReason(row, query)
		if reason == "" {
			continue
		}
		found = append(found, SimilarCoin{
			ID: row.CoinID, Name: row.Name, Kind: row.Kind, Year: row.Year, Country: row.Country, Denomination: row.Denomination,
			Quantity: row.Quantity, IsWishlist: row.IsWishlist, ImagePath: row.ImagePath, Reason: reason,
		})
	}
	sort.SliceStable(found, func(i, j int) bool {
		if strength[found[i].Reason] != strength[found[j].Reason] {
			return strength[found[i].Reason] < strength[found[j].Reason]
		}
		// The collection's before the wishlist's.
		return !found[i].IsWishlist && found[j].IsWishlist
	})
	if len(found) > similarCoinLimit {
		found = found[:similarCoinLimit]
	}
	return found
}

func similarReason(row repository.CoinSimilarRow, query SimilarCoinQuery) string {
	if query.Kind == models.CoinKindBanknote {
		if serial := normalizedSerial(query.SerialNumber); serial != "" && serial == normalizedSerial(row.SerialNumber) {
			return SimilarSerial
		}
	}
	typeID, _ := strconv.Atoi(strings.TrimSpace(row.NumistaTypeID))
	if query.NumistaTypeID > 0 && typeID == query.NumistaTypeID {
		switch {
		case query.NumistaIssueID > 0 && row.NumistaIssueID > 0:
			if query.NumistaIssueID == row.NumistaIssueID {
				return SimilarNumista
			}
			return SimilarOtherYear
		case query.Year != nil && row.Year != nil:
			if *query.Year == *row.Year {
				return SimilarNumista
			}
			return SimilarOtherYear
		default:
			// A type of one year, or a year not known.
			return SimilarNumista
		}
	}
	// Linked to two Numista types: two coins.
	if query.NumistaTypeID > 0 && typeID > 0 {
		return ""
	}
	if query.Year == nil || row.Year == nil || *query.Year != *row.Year ||
		!sameCountry(query.Country, row.Country) || !sameDenomination(query.Denomination, row.Denomination) {
		return ""
	}
	if sameSubject(similarSubjectWords(query.Name, query.Country, query.Denomination), similarSubjectWords(row.Name, row.Country, row.Denomination)) {
		return SimilarDetails
	}
	return ""
}

// normalizedSerial is a serial number without its spaces and dashes, in capitals.
func normalizedSerial(serial string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, serial)
}

// sameCountry tells "França" from "France" as one country.
func sameCountry(a, b string) bool {
	fa, fb := strings.ToLower(strings.TrimSpace(foldASCII(a))), strings.ToLower(strings.TrimSpace(foldASCII(b)))
	if fa == "" || fb == "" {
		return false
	}
	if fa == fb {
		return true
	}
	ea := EcbCountryName(a)
	return ea != "" && ea == EcbCountryName(b)
}

// sameDenomination tells "2 Euro" and "2 euros", or "1000$00" and "1000 escudos", as one face value.
func sameDenomination(a, b string) bool {
	na, nb := denominationWords(a), denominationWords(b)
	if na == "" || nb == "" {
		return false
	}
	if na == nb {
		return true
	}
	va, vb := ParseFaceValue(a), ParseFaceValue(b)
	return va > 0 && math.Abs(va-vb) < 1e-9 && denominationUnit(a) == denominationUnit(b)
}

// denominationWords is a face value's words, folded, each without a plural "s".
func denominationWords(denomination string) string {
	var words []string
	for _, word := range strings.Fields(strings.ToLower(foldASCII(denomination))) {
		words = append(words, strings.TrimSuffix(word, "s"))
	}
	return strings.Join(words, " ")
}

// denominationUnit is a face value's unit: "euro" in "2 Euros", "escudo" in
// "1000$00" (the escudo's sign between its escudos and its centavos), "" when
// it says none.
func denominationUnit(denomination string) string {
	for _, word := range strings.FieldsFunc(strings.ToLower(foldASCII(denomination)), func(r rune) bool { return !unicode.IsLetter(r) }) {
		return strings.TrimSuffix(word, "s")
	}
	if strings.Contains(denomination, "$") {
		return "escudo"
	}
	return ""
}

// similarUnitWords are units of face values, which a coin's name says besides its subject.
var similarUnitWords = map[string]bool{
	"euro": true, "euros": true, "cent": true, "cents": true, "centimo": true, "centimos": true, "escudo": true, "escudos": true,
	"centavo": true, "centavos": true, "reis": true, "real": true, "dollar": true, "dollars": true, "pound": true, "pounds": true,
}

// similarSubjectWords are the words of what a coin's name says it shows:
// "rotary" in "2 euro 2026 – Rotary", none in "2 Euro 2002 – Portugal" or
// "50 Escudos 1968".
func similarSubjectWords(name, country, denomination string) []string {
	text := name
	if before, after, found := strings.Cut(name, " – "); found {
		if sameCountry(after, country) {
			text = before
		} else {
			text = after
		}
	}
	other := map[string]bool{}
	for _, word := range mintWords(country + " " + denomination) {
		other[word] = true
	}
	var words []string
	for _, word := range mintWords(text) {
		if other[word] || similarUnitWords[word] || unicode.IsDigit(rune(word[0])) {
			continue
		}
		words = append(words, word)
	}
	return uniqueStrings(words)
}

// sameSubject: two names that say no subject, or share at least half the
// words of the shorter one's.
func sameSubject(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	shared := 0
	for _, word := range a {
		for _, other := range b {
			if word == other {
				shared++
				break
			}
		}
	}
	return shared >= 1 && 2*shared >= min(len(a), len(b))
}
