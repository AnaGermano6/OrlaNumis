package services

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// Only what surely does not agree is told, with what each side says.
func TestDataSuggestionService_Coherence(t *testing.T) {
	db := setupTestDB(t)
	catalog, _, _, store := newCatalogFixture()
	fetched := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	cached := func(key, payload string) {
		store.entries[key] = models.NumistaCacheEntry{Key: key, Payload: payload, FetchedAt: fetched}
	}
	cached("type:18129:pt", `{"id": 18129, "title": "1 Franc (aluminium, heavy type)", "issuer": {"code": "france", "name": "França"}}`)
	cached("issues:18129", `[{"id": 1, "is_dated": true, "year": 1941, "gregorian_year": 1941}]`)
	// "1975 (76)": the date on the coin is 1975.
	cached("issues:787", `[{"id": 2, "is_dated": true, "year": 1975, "gregorian_year": 1976}, {"id": 3, "is_dated": true, "year": 1980, "gregorian_year": 1980}]`)
	// Undated: its year is a convention.
	cached("issues:10128", `[{"id": 4, "is_dated": false, "min_year": 1986, "max_year": 1986}]`)
	// Dated in another calendar (AH 1327).
	cached("issues:11088", `[{"id": 5, "is_dated": true, "year": 1327, "gregorian_year": 1911}]`)
	// A type still minted: a year after the last the app keeps may be missing from it.
	cached("issues:100", `[{"id": 6, "is_dated": true, "year": 2002, "gregorian_year": 2002}, {"id": 7, "is_dated": true, "year": 2020, "gregorian_year": 2020}]`)

	year := func(y int) *int { return &y }
	day := func(text string) *time.Time {
		date, err := time.Parse(time.DateOnly, text)
		if err != nil {
			t.Fatal(err)
		}
		return &date
	}
	coins := []struct {
		coin   models.Coin
		typeID string
	}{
		{models.Coin{Name: "1 franco 1946 – França", Denomination: "1 Franco", Country: "França", Year: year(1946)}, "18129"},
		{models.Coin{Name: "1 peseta 1975 76 – Espanha", Denomination: "1 Peseta", Country: "Espanha", Year: year(1975)}, "787"},
		{models.Coin{Name: "100 escudos 1985 – Fernando Pessoa", Denomination: "100 Escudos", Country: "Portugal", Year: year(1985)}, "10128"},
		{models.Coin{Name: "40 para 1909 – Império Otomano", Denomination: "40 Para", Country: "Império Otomano", Year: year(1909)}, "11088"},
		{models.Coin{Name: "1 euro 2025 – Portugal", Denomination: "1 Euro", Country: "Portugal", Year: year(2025)}, "100"},
		{models.Coin{Name: "1 euro 2019 – Portugal", Denomination: "1 Euro", Country: "Portugal", Year: year(2019)}, "100"},
		{models.Coin{Name: "1 euro 2001 – Portugal", Denomination: "1 euro", Country: "portugal", Year: year(2001)}, "100"},
		{models.Coin{Name: "2 euro 2030 – Portugal", Denomination: "2 Euro", Country: "Portugal", Year: year(2030)}, ""},
		{models.Coin{Name: "2 euro 1997 – Europa", Denomination: "2 Euro", Country: "Portugal", Year: year(1997)}, ""},
		{models.Coin{Name: "5 francos 1993 – Bélgica", Denomination: "50 Francos", Country: "Bélgica", Year: year(1992), PurchaseDate: day("1990-05-01")}, ""},
		{models.Coin{Name: "Moeda de 500 réis 1890", Denomination: "500 Réis", Country: "Portugal", Year: year(1891), PurchaseDate: day("2027-01-03")}, ""},
		{models.Coin{Name: "2 euro 2027 – Portugal", Denomination: "2 Euro", Country: "Portugal", Year: year(2027), PurchaseDate: day("2026-11-20")}, ""},
		{models.Coin{Name: "Tetradracma 300 a.C.", Denomination: "Tetradracma", Year: year(-300)}, ""},
		{models.Coin{Name: "½ penny 1967 – Irlanda", Denomination: "1/2 Penny", Country: "Irlanda", Year: year(1967)}, ""},
		{models.Coin{Name: "2,5 escudos 1969 – Angola", Denomination: "2.5 Escudos", Country: "Angola", Year: year(1969)}, ""},
		{models.Coin{Name: "1 Dollar (Federal Reserve Note) 1988 – Estados Unidos", Denomination: "1 Dólar", Country: "Estados Unidos", Year: year(1988)}, ""},
		{models.Coin{Name: "10 dinara 1987 – Jugoslávia", Denomination: "10 Dinara", Country: "Jugoslávia", Year: year(1987)}, "200"},
		{models.Coin{Name: "100 dinara 1987 – Sérvia", Denomination: "100 Dinara", Country: "Sérvia", Year: year(1987)}, "200"},
		{models.Coin{Name: "Wanted 1 franco 1946", Denomination: "1 Franco", Year: year(1946), IsWishlist: true}, "18129"},
		{models.Coin{Name: "2 euro 1990", Denomination: "2 Euro", Year: year(1990), UserID: 2}, ""},
	}
	for i := range coins {
		coin := &coins[i].coin
		if coin.UserID == 0 {
			coin.UserID = 1
		}
		if err := db.Create(coin).Error; err != nil {
			t.Fatalf("create %s: %v", coin.Name, err)
		}
		if coins[i].typeID != "" {
			if err := db.Create(&models.CoinReference{CoinID: coin.ID, Catalog: "Numista", Number: coins[i].typeID}).Error; err != nil {
				t.Fatal(err)
			}
		}
	}

	svc := NewDataSuggestionService(repository.NewCoinRepository(db), catalog)
	result, err := svc.Coherence(1, time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if result.Checked != 18 {
		t.Fatalf("checked %d", result.Checked)
	}
	got := map[string]string{}
	for _, item := range result.Items {
		body, _ := json.Marshal(item.Issues)
		got[item.Name] = string(body)
	}
	idOf := func(name string) string {
		for i := range coins {
			if coins[i].coin.Name == name {
				return itoa(coins[i].coin.ID)
			}
		}
		return ""
	}
	want := map[string]string{
		"1 franco 1946 – França": `[{"code":"typeYears","found":"1946","expected":"1941","numistaTypeId":18129,"typeTitle":"1 Franc (aluminium, heavy type)"}]`,
		// Before the first issue the app keeps; 2025, after the last, may be missing from it.
		"1 euro 2001 – Portugal": `[{"code":"typeYears","found":"2001","expected":"2002–2020","numistaTypeId":100}]`,
		"2 euro 2030 – Portugal": `[{"code":"futureYear","found":"2030"}]`,
		"2 euro 1997 – Europa":   `[{"code":"euroBefore1999","found":"1997"}]`,
		"5 francos 1993 – Bélgica": `[{"code":"boughtBeforeMade","found":"1990-05-01","expected":"1992"},{"code":"nameYear","found":"1992","expected":"1993"},` +
			`{"code":"nameValue","found":"50 Francos","expected":"5 francos"}]`,
		"Moeda de 500 réis 1890": `[{"code":"boughtInFuture","found":"2027-01-03"}]`,
		"10 dinara 1987 – Jugoslávia": `[{"code":"sameTypeValue","found":"10 Dinara","expected":"100 Dinara","otherCoinId":` + idOf("100 dinara 1987 – Sérvia") + `,"otherName":"100 dinara 1987 – Sérvia"},` +
			`{"code":"sameTypeCountry","found":"Jugoslávia","expected":"Sérvia","otherCoinId":` + idOf("100 dinara 1987 – Sérvia") + `,"otherName":"100 dinara 1987 – Sérvia"}]`,
		"100 dinara 1987 – Sérvia": `[{"code":"sameTypeValue","found":"100 Dinara","expected":"10 Dinara","otherCoinId":` + idOf("10 dinara 1987 – Jugoslávia") + `,"otherName":"10 dinara 1987 – Jugoslávia"},` +
			`{"code":"sameTypeCountry","found":"Sérvia","expected":"Jugoslávia","otherCoinId":` + idOf("10 dinara 1987 – Jugoslávia") + `,"otherName":"10 dinara 1987 – Jugoslávia"}]`,
	}
	for name, issues := range want {
		if got[name] != issues {
			t.Errorf("%s:\n got  %s\n want %s", name, got[name], issues)
		}
	}
	for name, issues := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s should agree: %s", name, issues)
		}
	}
	// By country and name, as the app's lists go.
	if first := result.Items[0]; first.Country != "Bélgica" {
		t.Errorf("first = %s", first.Name)
	}
}

func TestFaceNumber(t *testing.T) {
	for text, want := range map[string]float64{"2,5 escudos": 2.5, "½ penny": 0.5, "1/2 Penny": 0.5, "10.000 reis": 10000, "7½ euro": 7.5, "5": 5} {
		if got, ok := faceNumber(text); !ok || got != want {
			t.Errorf("faceNumber(%q) = %v %v, want %v", text, got, ok, want)
		}
	}
	for _, text := range []string{"Tetradracma", "", "Moeda de 5", "a/b c"} {
		if got, ok := faceNumber(text); ok {
			t.Errorf("faceNumber(%q) = %v, want none", text, got)
		}
	}
}

func itoa(id uint) string {
	body, _ := json.Marshal(id)
	return string(body)
}
