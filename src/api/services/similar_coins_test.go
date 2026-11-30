package services

import (
	"strconv"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/repository"
)

func TestFindSimilarCoins(t *testing.T) {
	year := func(y int) *int { return &y }
	rows := []repository.CoinSimilarRow{
		{CoinID: 1, Name: "2 euro 2026 – Rotary", Kind: "coin", Year: year(2026), Country: "Portugal", Denomination: "2 euro", Quantity: 1},
		{CoinID: 2, Name: "2 Euro 2002 – Portugal", Kind: "coin", Year: year(2002), Country: "Portugal", Denomination: "2 Euros", Quantity: 3},
		{CoinID: 3, Name: "2 Euro 2004 – Portugal", Kind: "coin", Year: year(2004), Country: "Portugal", Denomination: "2 euro", NumistaTypeID: "65", Quantity: 1},
		{CoinID: 4, Name: "10 Euros (DC Comics, Superman logo) 2025 – França", Kind: "coin", Year: year(2025), Country: "França", Denomination: "10 euro", NumistaTypeID: "490174", Quantity: 1, IsWishlist: true},
		{CoinID: 5, Name: "1000 escudos 1996", Kind: "banknote", Year: year(1996), Country: "Portugal", Denomination: "1000$00", SerialNumber: "CH 1234567", NumistaTypeID: "1234", NumistaIssueID: 77, Quantity: 1},
	}
	reasons := func(query SimilarCoinQuery) string {
		var got []string
		for _, coin := range FindSimilarCoins(rows, query) {
			got = append(got, strconv.Itoa(int(coin.ID))+":"+coin.Reason)
		}
		return strings.Join(got, " ")
	}
	for name, c := range map[string]struct {
		query SimilarCoinQuery
		want  string
	}{
		// The same Numista type of the same year; of another year, other coins worth knowing.
		"same type and year":    {SimilarCoinQuery{Kind: "coin", NumistaTypeID: 65, Year: year(2004)}, "3:numista"},
		"same type, other year": {SimilarCoinQuery{Kind: "coin", NumistaTypeID: 65, Year: year(2006)}, "3:other_year"},
		// Without Numista: the same country (in either language), face value, year and subject.
		"the same commemorative": {SimilarCoinQuery{Kind: "coin", Name: "2 Euros 2026 – Rotary International", Country: "Portugal", Denomination: "2 Euros", Year: year(2026)}, "1:details"},
		"a usual coin":           {SimilarCoinQuery{Kind: "coin", Name: "2 euro 2002", Country: "Portugal", Denomination: "2 euro", Year: year(2002)}, "2:details"},
		// A commemorative is not the year's usual coin, nor another year's.
		"another subject": {SimilarCoinQuery{Kind: "coin", Name: "2 euro 2026 – Gulbenkian", Country: "Portugal", Denomination: "2 euro", Year: year(2026)}, ""},
		"another year":    {SimilarCoinQuery{Kind: "coin", Name: "2 euro 2025 – Rotary", Country: "Portugal", Denomination: "2 euro", Year: year(2025)}, ""},
		// A coin on the wishlist is told about too.
		"on the wishlist": {SimilarCoinQuery{Kind: "coin", Name: "10 Euros (DC Comics, Superman logo) 2025 – France", Country: "France", Denomination: "10 Euros", Year: year(2025)}, "4:details"},
		// Linked to another Numista type: another coin, whatever its details.
		"another type": {SimilarCoinQuery{Kind: "coin", NumistaTypeID: 66, Name: "2 Euro 2004 – Portugal", Country: "Portugal", Denomination: "2 euro", Year: year(2004)}, ""},
		// The very banknote by its serial number, however it is written; its issue otherwise.
		"the same note":        {SimilarCoinQuery{Kind: "banknote", SerialNumber: "ch1234567"}, "5:serial"},
		"the same issue":       {SimilarCoinQuery{Kind: "banknote", NumistaTypeID: 1234, NumistaIssueID: 77, SerialNumber: "CH 7654321"}, "5:numista"},
		"another issue":        {SimilarCoinQuery{Kind: "banknote", NumistaTypeID: 1234, NumistaIssueID: 78}, "5:other_year"},
		"a note's face value":  {SimilarCoinQuery{Kind: "banknote", Name: "1000 escudos 1996", Country: "Portugal", Denomination: "1000 escudos", Year: year(1996)}, "5:details"},
		"nothing known enough": {SimilarCoinQuery{Kind: "coin", Country: "Portugal"}, ""},
	} {
		if got := reasons(c.query); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
