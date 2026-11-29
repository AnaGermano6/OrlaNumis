package services

import (
	"context"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

func TestEuroCirculationGrid(t *testing.T) {
	year := func(v int) *int { return &v }
	coins := []models.Coin{
		{Name: "1 euro", Denomination: "1 euro", Country: "Bélgica", Year: year(2015)},
		{Name: "1 euro", Denomination: "1 euro", Country: "Belgium", Year: year(2016)},
		{Name: "1 euro", Denomination: "1 euro", Country: "Bélgica", Year: year(2002)},
		// A commemorative is not a circulation coin; a wanted one is not had.
		{Name: "2 euro 2005 – Luxemburgo", Denomination: "2 euro", Country: "Bélgica", Year: year(2005)},
		{Name: "50 cent", Denomination: "50 cent", Country: "Bélgica", Year: year(2020), IsWishlist: true},
		{Name: "10 cent", Denomination: "10 cêntimos", Country: "Portugal", Year: year(2009)},
	}
	grid := EuroCirculationGrid(coins, 2025)
	byCode := map[string]EuroGridCountry{}
	for _, country := range grid {
		byCode[country.Country] = country
	}
	// Every euro country of 2025, by code: Bulgaria joins in 2026.
	if len(grid) != 24 || grid[0].Country != "AD" || byCode["BG"].Country != "" {
		t.Fatalf("countries = %d, first %q, Bulgaria %+v", len(grid), grid[0].Country, byCode["BG"])
	}

	// Belgium: Albert II, his new portrait from 2008, Philippe from 2014.
	belgium := byCode["BE"].Series
	if len(belgium) != 3 || belgium[0].From != 1999 || belgium[0].To != 2007 || belgium[1].From != 2008 || belgium[1].To != 2013 || belgium[2].From != 2014 || belgium[2].To != 0 {
		t.Fatalf("Belgium's series = %+v", belgium)
	}
	if len(belgium[2].Coins) != 8 || belgium[2].Coins[0].Value != "2euro" || belgium[2].Coins[7].Value != "1cent" {
		t.Fatalf("Philippe's coins = %+v", belgium[2].Coins)
	}
	philippe := belgium[2].Coins[1]
	if philippe.Value != "1euro" || !strings.HasSuffix(philippe.ImageURL, "be/Belgium_1euro_2014.jpg") || len(philippe.OwnedYears) != 2 || philippe.OwnedYears[0] != 2015 || philippe.OwnedYears[1] != 2016 {
		t.Fatalf("Philippe's 1 euro = %+v", philippe)
	}
	if albert := belgium[0].Coins[1]; len(albert.OwnedYears) != 1 || albert.OwnedYears[0] != 2002 {
		t.Fatalf("Albert II's 1 euro = %+v", albert)
	}
	if two := belgium[0].Coins[0]; len(two.OwnedYears) != 0 {
		t.Fatalf("a commemorative counted as a circulation coin: %+v", two)
	}
	if fifty := belgium[2].Coins[2]; len(fifty.OwnedYears) != 0 {
		t.Fatalf("a wanted coin counted as had: %+v", fifty)
	}

	// One series from its first coins; the 10 cent of 2009 had.
	portugal := byCode["PT"].Series
	if len(portugal) != 1 || portugal[0].From != 2002 || portugal[0].To != 0 || portugal[0].Coins[4].Value != "10cent" || len(portugal[0].Coins[4].OwnedYears) != 1 {
		t.Fatalf("Portugal = %+v", portugal)
	}
	// The ECB shows Luxembourg's coins until 2025: none after, in a series of their own.
	if luxembourg := EuroCirculationGrid(nil, 2026); len(luxembourg) == 0 {
		t.Fatal("no countries in 2026")
	}
	for _, country := range EuroCirculationGrid(nil, 2026) {
		if country.Country != "LU" {
			continue
		}
		last := country.Series[len(country.Series)-1]
		if last.From != 2026 || last.Coins[0].ImageURL != "" || country.Series[len(country.Series)-2].To != 2025 {
			t.Fatalf("Luxembourg = %+v", country.Series)
		}
	}
	// San Marino's ECB designs start in 2008: its first years have no image.
	if sanMarino := byCode["SM"].Series; sanMarino[0].From != 2002 || sanMarino[0].To != 2007 || sanMarino[0].Coins[0].ImageURL != "" || sanMarino[1].Coins[0].ImageURL == "" {
		t.Fatalf("San Marino = %+v", sanMarino)
	}
	// No ECB page: one series, no images.
	if estonia := byCode["EE"].Series; len(estonia) != 1 || estonia[0].From != 2011 || estonia[0].Coins[0].ImageURL != "" {
		t.Fatalf("Estonia = %+v", estonia)
	}
}

func TestEuroCommonSides(t *testing.T) {
	sides := EuroCommonSides()
	if len(sides) != 2 || sides[0].To != 2006 || sides[1].From != 2007 || len(sides[1].Coins) != 8 {
		t.Fatalf("common sides = %+v", sides)
	}
	if !strings.HasSuffix(sides[0].Coins[0].ImageURL, "/common_2euro_800.jpg") || !strings.HasSuffix(sides[1].Coins[0].ImageURL, "/newcommon_2euro_800.jpg") {
		t.Fatalf("2 euro sides = %+v / %+v", sides[0].Coins[0], sides[1].Coins[0])
	}
}

// Shaped like Numista's search of an issuer and "1 euro": the 1 euro coins
// and the 1 cent coins, of each series.
const testEuroGridSearch = `{"count": 4, "types": [
	{"id": 11, "title": "1 Euro (Albert II, 1st map)", "issuer": {"code": "belgique", "name": "Belgium"}, "min_year": 1999, "max_year": 2007},
	{"id": 12, "title": "1 Euro (Albert II, 2nd type)", "issuer": {"code": "belgique", "name": "Belgium"}, "min_year": 2008, "max_year": 2013},
	{"id": 13, "title": "1 Euro (Philippe)", "issuer": {"code": "belgique", "name": "Belgium"}, "min_year": 2014, "max_year": 2025},
	{"id": 14, "title": "1 Euro Cent (Philippe)", "issuer": {"code": "belgique", "name": "Belgium"}, "min_year": 2014, "max_year": 2025}
]}`

const testEuroGridIssues = `[
	{"id": 1, "is_dated": true, "year": 2013, "mintage": 5000},
	{"id": 2, "is_dated": true, "year": 2014, "mintage": 9000000, "comment": "Circulation"},
	{"id": 3, "is_dated": true, "year": 2015, "mintage": 20000}
]`

func TestEuroCirculationMintages(t *testing.T) {
	catalog, _, client, _ := newCatalogFixture()
	client.searchBody = testEuroGridSearch
	client.issues = testEuroGridIssues

	mintages := catalog.EuroCirculationMintages(context.Background(), "be", "1euro", 2014, 0, 2025)
	if mintages.Status != models.NumistaDataStatusOK || len(mintages.Types) != 1 {
		t.Fatalf("mintages = %+v", mintages)
	}
	philippe := mintages.Types[0]
	// Philippe's 1 euro only, and its issues of the series' years.
	if philippe.TypeID != 13 || philippe.Title != "1 Euro (Philippe)" || len(philippe.Issues) != 2 || *philippe.Issues[0].Year != 2014 || *philippe.Issues[0].Mintage != 9000000 || philippe.Issues[0].Comment != "Circulation" {
		t.Fatalf("Philippe's 1 euro = %+v", philippe)
	}
	if client.lastSearch.Issuer != "belgique" || client.lastSearch.Query != "1 euro" {
		t.Fatalf("search = %+v", client.lastSearch)
	}

	// Kept: asked again, Numista is not.
	searches, issues := client.searchCalls, client.issueCalls
	catalog.EuroCirculationMintages(context.Background(), "BE", "1euro", 2014, 0, 2025)
	if client.searchCalls != searches || client.issueCalls != issues {
		t.Fatalf("asked Numista again: %d searches, %d issues", client.searchCalls-searches, client.issueCalls-issues)
	}

	// Albert II's two series between 2008 and 2013: the second only.
	if second := catalog.EuroCirculationMintages(context.Background(), "BE", "1euro", 2008, 2013, 2025); len(second.Types) != 1 || second.Types[0].TypeID != 12 || len(second.Types[0].Issues) != 1 {
		t.Fatalf("2008–2013 = %+v", second)
	}
	// Not a country or a value of the grid: nothing asked.
	if none := catalog.EuroCirculationMintages(context.Background(), "US", "1euro", 2014, 0, 2025); none.Status != models.NumistaDataStatusNoIssues {
		t.Fatalf("another country = %+v", none)
	}
	if none := catalog.EuroCirculationMintages(context.Background(), "BE", "3euro", 2014, 0, 2025); none.Status != models.NumistaDataStatusNoIssues {
		t.Fatalf("another value = %+v", none)
	}
}

func TestEuroCirculationMintages_NumistaUnavailable(t *testing.T) {
	catalog, _, client, _ := newCatalogFixture()
	client.searchErr = &NumistaError{Kind: NumistaErrorQuotaLimited}
	if mintages := catalog.EuroCirculationMintages(context.Background(), "BE", "1euro", 2014, 0, 2025); mintages.Status != models.NumistaDataStatusQuotaLimited || len(mintages.Types) != 0 {
		t.Fatalf("mintages = %+v", mintages)
	}
}

func TestEuroGridCirculationType(t *testing.T) {
	year := func(v int) *int { return &v }
	for _, test := range []struct {
		title    string
		min, max int
		want     bool
	}{
		{"10 Euro Cents (2nd map)", 2007, 2026, true},
		{"10 Euro Cents - Albert II (2nd map, 1st type, 1st portrait)", 2007, 2007, true},
		// A trial strike.
		{"10 Euro Cents (1st map - Pattern)", 2002, 2002, false},
		{"2 Euros (2nd map)", 2007, 2026, true},
		// A regular €2 coin of one year says its map, type or portrait.
		{"2 Euros - Albert II (2nd map, 2nd type, 2nd portrait)", 2008, 2008, true},
		{"2 Euros - Albert II (2nd type, 1st map)", 2006, 2006, true},
		// A commemorative says its theme.
		{"2 Euros - Henri I (Grand Ducal Palace)", 2004, 2004, false},
		{"2 Euros (Thuringia)", 2022, 2022, false},
	} {
		item := models.NumistaCatalogSearchItem{Title: test.title, MinYear: year(test.min), MaxYear: year(test.max)}
		if got := euroGridCirculationType(item); got != test.want {
			t.Errorf("%q = %v, want %v", test.title, got, test.want)
		}
	}
}
