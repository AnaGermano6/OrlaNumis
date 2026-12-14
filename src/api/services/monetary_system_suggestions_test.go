package services

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

func TestSuggestMonetarySystems(t *testing.T) {
	year := func(value int) *int { return &value }
	coins := []models.Coin{
		// Has one: left alone, and teaches Spain's peseta.
		{ID: 1, Name: "100 pesetas 1982", Country: "Espanha", Year: year(1982), MonetarySystem: "Peseta (1868-2001)"},
		// Its Numista type says it.
		{ID: 2, Name: "1 escudo 1986", Country: "Portugal", Year: year(1986)},
		// Spain's peseta, from the collection.
		{ID: 3, Name: "25 pesetas 1957", Country: "Espanha", Year: year(1957)},
		// Spain after the peseta: the euro area.
		{ID: 4, Name: "2 euro 2005", Country: "Espanha", Year: year(2005)},
		// Croatia joined in 2023: its kuna coins of 2020 are not euros.
		{ID: 5, Name: "1 kuna 2020", Country: "Croácia", Year: year(2020)},
		{ID: 6, Name: "1 euro 2023", Country: "Croácia", Year: year(2023)},
		// A face value in euros, whatever the country.
		{ID: 7, Name: "Moeda sem país", Denomination: "2 Euro"},
		// Portugal's escudo; the Numista one (coin 2) says the same.
		{ID: 8, Name: "50 centavos 1968", Country: "Portugal", Year: year(1968)},
		// Cabo Verde's escudo is not Portugal's: no clue.
		{ID: 9, Name: "1 escudo 1980", Country: "Cabo Verde", Year: year(1980)},
		// Two systems of its country cover its year: no guess.
		{ID: 10, Name: "Moeda de França", Country: "França", Year: year(1960)},
		{ID: 11, Name: "1 franco 1960", Country: "França", Year: year(1960), MonetarySystem: "Franc (1795-1960)"},
		{ID: 12, Name: "1 novo franco 1960", Country: "France", Year: year(1960)},
		{ID: 13, Name: "1 novo franco", Country: "França", Year: year(1961), MonetarySystem: "New franc (1960-2001)"},
		// A banknote too.
		{ID: 14, Name: "1000 escudos 1996", Kind: models.CoinKindBanknote, Country: "Portugal", Year: year(1996)},
	}
	numista := func(coin *models.Coin) string {
		if coin.ID == 2 {
			return "Escudo (1911-2001)"
		}
		return ""
	}
	got := map[uint]MonetarySystemSuggestion{}
	for _, suggestion := range SuggestMonetarySystems(coins, numista) {
		got[suggestion.CoinID] = suggestion
	}
	want := map[uint][2]string{
		2:  {"Escudo (1911-2001)", "numista"},
		3:  {"Peseta (1868-2001)", "country"},
		4:  {"Euro", "country"},
		6:  {"Euro", "country"},
		7:  {"Euro", "country"},
		8:  {"Escudo (1911-2001)", "country"},
		14: {"Escudo (1911-2001)", "country"},
	}
	for id, expected := range want {
		if got[id].MonetarySystem != expected[0] || got[id].Source != expected[1] {
			t.Errorf("coin %d = %+v, want %v", id, got[id], expected)
		}
	}
	for _, id := range []uint{1, 5, 9, 10, 11, 12, 13} {
		if suggestion, ok := got[id]; ok {
			t.Errorf("coin %d should have no suggestion: %+v", id, suggestion)
		}
	}
	if got[14].Kind != models.CoinKindBanknote || got[3].Kind != models.CoinKindCoin {
		t.Errorf("kinds = %q, %q", got[14].Kind, got[3].Kind)
	}
}

func TestYearsOfMonetarySystem(t *testing.T) {
	cases := map[string][3]int{
		"Escudo (1911-2001)": {1911, 2001, 1},
		"Euro (2002-hoje)":   {2002, 9999, 1},
		"Real (1500–1911)":   {1500, 1911, 1},
		"Euro":               {0, 0, 0},
	}
	for name, want := range cases {
		from, to, ok := yearsOfMonetarySystem(name)
		if from != want[0] || to != want[1] || ok != (want[2] == 1) {
			t.Errorf("%s = %d %d %v", name, from, to, ok)
		}
	}
}
