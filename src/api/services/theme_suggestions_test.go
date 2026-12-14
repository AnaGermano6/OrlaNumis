package services

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

var defaultThemes = SplitSettingList(DefaultCoinThemes)

func suggestFor(t *testing.T, coin models.Coin) (string, string, string) {
	t.Helper()
	got := SuggestThemes([]models.Coin{coin}, defaultThemes, nil)
	if len(got) == 0 {
		return "", "", ""
	}
	return got[0].Theme, got[0].Source, got[0].Match
}

// The theme is the one whose words weigh most in what the name celebrates:
// a phrase more than a word, a word more than a weak one; the face value is
// left out, so a euro coin is not about Europe for its "euro".
func TestSuggestThemesFromTheName(t *testing.T) {
	for _, c := range []struct{ name, denomination, theme, match string }{
		{"200 escudos 1996 – XXVI Jogos Olímpicos de Verão - Atlanta 1996", "200 Escudos", "Sport", "Jogos Olímpicos"},
		{"2 euro 2016 – Campeonato Europeu de Futebol, França 2016", "2 Euro", "Sport", "Campeonato"},
		{"2 euro 2025 – Circuito de Spa-Francorchamps", "2 Euro", "Sport", "Circuito"},
		{"2 euro 2020 A – Palácio Sanssouci em Postdam, Brandeburgo", "2 Euro", "Architecture", "Palácio"},
		{"2 euro 2017 D – Porta Nigra, Renânia-Palatinado", "2 Euro", "Architecture", "Porta Nigra"},
		{"2 euro 2010 – Património Mundial da UNESCO – Centro Histórico de Córdoba", "2 Euro", "Architecture", "Património Mundial"},
		{"100 escudos 1976 – Revolução dos Cravos - 25 de Abril de 1974", "100 Escudos", "History", "25 de Abril"},
		{"2 euro 2019 A – 30° aniversário - Queda do Muro de Berlim", "2 Euro", "History", "Queda do Muro"},
		{"2 euro 2010 – Centenário da República Portuguesa", "2 Euro", "History", "Centenário da República"},
		{"2 euro 2007 – 50º Aniversário da Assinatura do Tratado de Roma", "2 Euro", "Europe", "Tratado de Roma"},
		{"2 euro 2012 – 10 Anos de Circulação do Euro", "2 Euro", "Europe", "Euro"},
		{"2 euro 2022 – 35º Aniversário - Programa Erasmus", "2 Euro", "Europe", "Erasmus"},
		{"100 escudos 1989 – II Série Descobrimentos - À Conquista do Atlântico - Canárias", "100 Escudos", "Navigation", "Descobrimentos"},
		{"2 euro 2011 – 500º Aniversário do Nascimento de Fernão Mendes Pinto", "2 Euro", "People", "Nascimento"},
		{"100 escudos 1991 – 100° aniversário - Morte de Antero de Quental", "100 Escudos", "People", "Morte"},
		{"10 euro 2025 – Clássicos da Animação Disney - 85.º aniversário de Pinóquio", "10 Euro", "Art", "Animação"},
		{"10 Euros (DC Comics, Superman logo) 2025 – França", "10 Euro", "Art", "Comics"},
		{"2 euro 2022 – 100º aniversário - Primeira travessia do Atlântico Sul de avião", "2 Euro", "Transport", "avião"},
		{"2 euro 2025 – 1100º aniversário - Reino da Croácia e coroação do Rei Tomislav", "2 Euro", "History", "coroação"},
		{"5 euro 2025 – Bi-centenário - Camilo Castelo Branco", "5 Euro", "", ""},
		{"5 euro 2024 – UEFA EURO 2024, Alemanha", "5 Euro", "Sport", "UEFA"},
		{"500 escudos 1998 – Abertura da Ponte Vasco da Gama", "500 Escudos", "Architecture", "Ponte Vasco da Gama"},
		{"2 euro 2016 – 50º Aniversário da Ponte 25 de Abril", "2 Euro", "Architecture", "Ponte 25 de Abril"},
		{"2 euro 2026 – 70 Anos da Fundação Calouste Gulbenkian", "2 Euro", "People", "Calouste Gulbenkian"},
	} {
		theme, source, match := suggestFor(t, models.Coin{Name: c.name, Denomination: c.denomination})
		if c.theme == "" && theme == "" {
			continue
		}
		if theme != c.theme || source != "name" || match != c.match {
			t.Errorf("%q: %s (%s, %q), want %s (name, %q)", c.name, theme, source, match, c.theme, c.match)
		}
	}
}

// A coin whose name tells nothing has none, unless its sides' descriptions
// do; one with a theme is left alone; a word is a whole word ("ave" is not
// "avenida").
func TestSuggestThemesOtherwise(t *testing.T) {
	for _, coin := range []models.Coin{
		{Name: "1 escudo 1965 – Portugal", Denomination: "1 Escudo"},
		{Name: "2 euro 2014 – Ano Internacional da Agricultura Familiar", Denomination: "2 Euro"},
		{Name: "2 euro 2014 – Ano Internacional da Agricultura Familiar"},
		{Name: "5 euro 2025 – Avenida da Liberdade", Denomination: "5 Euro"},
		{Name: "20 pence 2016 – Reino Unido", Denomination: "20 Pence", Country: "Reino Unido"},
		{Name: "1 libra 1983 – Reino Unido", Denomination: "1 Libra"},
		{Name: "5 euro 2025 – Série Signos do Zodíaco - Leão", Denomination: "5 Euro"},
		{Name: "7½ euro 2025 – 900 Anos do Foral de Ponte de Lima", Denomination: "7½ Euro"},
		{Kind: models.CoinKindBanknote, Name: "100 Kwanzas (Without date of Independence) 1976 – Angola", Denomination: "100 Kwanzas", Country: "Angola"},
	} {
		if theme, _, _ := suggestFor(t, coin); theme != "" {
			t.Errorf("%q: %s, want none", coin.Name, theme)
		}
	}
	theme, source, match := suggestFor(t, models.Coin{Name: "1 escudo 1986 – Portugal", ReverseDescription: "A caravel sailing left; value below"})
	if theme != "Navigation" || source != "description" || match != "caravel" {
		t.Errorf("from the description: %s (%s, %q)", theme, source, match)
	}
	if got := SuggestThemes([]models.Coin{{Name: "2 euro – Jogos Olímpicos", Theme: "Art"}}, defaultThemes, nil); len(got) != 0 {
		t.Errorf("a coin with a theme: %+v", got)
	}
}

// Only Admin › Propriedades' themes are suggested; one of the admin's own is
// found by its name and its Portuguese name.
func TestSuggestThemesOfTheConfiguredThemes(t *testing.T) {
	coin := models.Coin{ID: 9, Kind: models.CoinKindBanknote, Name: "100 escudos 1990 – Jogos Olímpicos e Religião", Country: "Portugal"}
	got := SuggestThemes([]models.Coin{coin}, []string{"Religion", "Fauna"}, map[string]string{"Religion": "Religião"})
	if len(got) != 1 || got[0].Theme != "Religion" || got[0].Match != "Religião" || got[0].Kind != "banknote" || got[0].CoinID != 9 || got[0].Country != "Portugal" {
		t.Errorf("got %+v", got)
	}
}

// A coin or banknote added with no theme gets the one its name tells; one
// chosen stays, and nothing is guessed from its descriptions alone.
func TestCreateCoinGivesTheThemeItsNameTells(t *testing.T) {
	svc := newTestCoinService(setupTestDB(t))
	for _, c := range []struct {
		coin models.Coin
		want string
	}{
		{models.Coin{Name: "2 euro 2024 – Jogos Olímpicos de Paris", Denomination: "2 Euro", Country: "França"}, "Sport"},
		{models.Coin{Name: "1000 escudos 1996 – Ano Internacional dos Oceanos", Kind: models.CoinKindBanknote, Denomination: "1000 Escudos"}, "Navigation"},
		{models.Coin{Name: "2 euro 2022 – 35º Aniversário - Programa Erasmus", Denomination: "2 Euro", IsWishlist: true}, "Europe"},
		{models.Coin{Name: "2 euro 2024 – Jogos Olímpicos de Paris", Denomination: "2 Euro", Theme: "Fauna"}, "Fauna"},
		{models.Coin{Name: "1 euro 2002", Denomination: "1 Euro", ReverseDescription: "Castelo de Guimarães"}, ""},
		{models.Coin{Name: "2 libras 2016 – Reino Unido", Denomination: "2 Libras", Country: "Reino Unido"}, ""},
	} {
		coin := c.coin
		coin.UserID = 1
		if err := svc.CreateCoin(&coin); err != nil {
			t.Fatalf("%s: %v", coin.Name, err)
		}
		if coin.Theme != c.want {
			t.Errorf("%s: theme %q, want %q", coin.Name, coin.Theme, c.want)
		}
	}
}

// Its own themes, found by their names and Portuguese names.
func TestAutomaticThemeOfTheConfiguredThemes(t *testing.T) {
	themes := []string{"Sport", "Comboios"}
	if got := AutomaticTheme(models.Coin{Name: "5 euro 2023 – 100 anos dos Comboios"}, themes, nil); got != "Comboios" {
		t.Errorf("own theme: %q", got)
	}
	if got := AutomaticTheme(models.Coin{Name: "2 euro – Estádio"}, []string{"Desportos"}, map[string]string{"Desportos": "Desporto"}); got != "" {
		t.Errorf("a theme with none of its words: %q", got)
	}
}
