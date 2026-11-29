package services

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/repository"
)

func TestIsExtinctCountry(t *testing.T) {
	for country, want := range map[string]bool{
		"Jugoslávia": true,
		"Jugoslávia, República Federal Socialista da": true,
		"União Soviética (URSS)":                      true,
		"URSS":                                        true,
		"Checoslováquia":                              true,
		"Czechoslovakia":                              true,
		"Antilhas Holandesas":                         true,
		"Antilhas Neerlandesas":                       true,
		"Império Otomano":                             true,
		"Indochina Francesa":                          true,
		"  república democrática alemã ":              true,
		"East Germany":                                true,
		// Countries that still exist, or only changed their name.
		"Alemanha":             false,
		"Alemanha (1871-1948)": false,
		"Portugal":             false,
		"Rússia":               false,
		"Ceilão":               false,
		"Sri Lanka":            false,
		"Eslovénia ":           false,
		"":                     false,
	} {
		if got := IsExtinctCountry(country); got != want {
			t.Errorf("IsExtinctCountry(%q) = %v, want %v", country, got, want)
		}
	}
}

func TestExtinctCountryOfCountsColoniesByYear(t *testing.T) {
	year := func(y int) *int { return &y }
	for _, tc := range []struct {
		country string
		year    *int
		want    string
	}{
		{"Angola", year(1974), "portuguese-angola"},
		{"Angola", year(1977), ""},
		{"Angola", nil, ""},
		{"Macau", year(1999), "portuguese-macau"},
		{"Macau", year(2005), ""},
		{"Irlanda", year(1928), "irish-free-state"},
		{"Ireland", year(1939), ""},
		{"Croácia", year(1941), "independent-croatia"},
		{"Croácia", year(1999), ""},
		{"Hamburgo", year(1875), "hamburg"},
		{"Hamburg", year(1923), ""},
		{"Timor", year(1970), "portuguese-timor"},
		{"Timor-Leste", year(2004), ""},
		{"Jugoslávia, República Federal Socialista da", year(1980), "yugoslavia"},
		{"União Soviética (URSS)", nil, "ussr"},
		{"Baden", nil, "baden"},
		{"Grão-Ducado da Toscana", year(1850), "tuscany"},
		{"Guiné Portuguesa", year(1952), "portuguese-guinea"},
		{"Alemanha (1871-1948)", year(1900), ""},
		{"Portugal", year(1950), ""},
	} {
		got, ok := ExtinctCountryOf(tc.country, tc.year)
		if (tc.want == "") == ok || (ok && got.Key != tc.want) {
			t.Errorf("ExtinctCountryOf(%q, %v) = %q, %v; want %q", tc.country, tc.year, got.Key, ok, tc.want)
		}
	}
}

func TestExtinctCountriesAreWellFormed(t *testing.T) {
	keys := map[string]bool{}
	groups := map[string]int{}
	for _, country := range ExtinctCountries {
		if keys[country.Key] {
			t.Errorf("%s twice", country.Key)
		}
		keys[country.Key] = true
		groups[country.Group]++
		if found, ok := ExtinctCountryOf(country.Name, nil); !ok || found.Key != country.Key {
			t.Errorf("%s: its name %q is %q", country.Key, country.Name, found.Key)
		}
		if country.From > country.To || len(country.Today) == 0 || len(country.names)+len(country.yearNames) == 0 {
			t.Errorf("%s: from %d to %d, today %v, names %v %v", country.Key, country.From, country.To, country.Today, country.names, country.yearNames)
		}
		for _, code := range country.Today {
			if len(code) != 2 {
				t.Errorf("%s: today %q", country.Key, code)
			}
		}
	}
	if len(groups) != 3 || groups[ExtinctGroupTwentieth] == 0 || groups[ExtinctGroupEmpires] == 0 || groups[ExtinctGroupColonies] == 0 {
		t.Errorf("groups %v", groups)
	}
}

func TestReportExtinctCountries(t *testing.T) {
	year := func(y int) *int { return &y }
	report := ReportExtinctCountries(
		[]repository.CoinCountryYear{{Country: "URSS", Year: year(1970)}, {Country: "União Soviética"}, {Country: "Angola", Year: year(1972)}, {Country: "Angola", Year: year(2000)}, {Country: "Portugal"}},
		[]repository.CoinCountryYear{{Country: "Jugoslávia", Year: year(1980)}},
	)
	if report.Total != len(ExtinctCountries) || report.Owned != 2 || len(report.Countries) != len(ExtinctCountries) {
		t.Fatalf("report = %d of %d, %d countries", report.Owned, report.Total, len(report.Countries))
	}
	counts := map[string]ExtinctCountryCount{}
	for _, country := range report.Countries {
		counts[country.Key] = country
	}
	if counts["ussr"].Coins != 2 || counts["portuguese-angola"].Coins != 1 || counts["yugoslavia"].Wishlist != 1 || counts["yugoslavia"].Coins != 0 {
		t.Fatalf("counts = %+v %+v %+v", counts["ussr"], counts["portuguese-angola"], counts["yugoslavia"])
	}
	groups := map[string]ExtinctGroupCount{}
	total := 0
	for _, group := range report.Groups {
		groups[group.Group] = group
		total += group.Total
	}
	if total != report.Total || groups[ExtinctGroupTwentieth].Owned != 1 || groups[ExtinctGroupColonies].Owned != 1 || groups[ExtinctGroupEmpires].Owned != 0 || report.Groups[0].Group != ExtinctGroupTwentieth {
		t.Fatalf("groups = %+v", report.Groups)
	}
}
