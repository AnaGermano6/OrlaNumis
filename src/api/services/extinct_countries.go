package services

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/repository"
)

// Groups of the countries that no longer exist.
const (
	// ExtinctGroupTwentieth: states dissolved, split or absorbed in the 20th
	// century (or just after), and short-lived ones.
	ExtinctGroupTwentieth = "twentieth"
	// ExtinctGroupEmpires: empires, kingdoms and the older states (the
	// German and Italian states before their unification).
	ExtinctGroupEmpires = "empires"
	// ExtinctGroupColonies: colonies and colonial federations that ended.
	ExtinctGroupColonies = "colonies"
)

// ExtinctCountry is a country that no longer exists (dissolved, split,
// absorbed, or a colony or empire that ended). A country that only changed
// its name (Ceylon, Burma) is not one, nor one that carried on as the same
// state (West Germany). A colony with the name of today's country (Angola)
// is known by its coins' years.
type ExtinctCountry struct {
	// Key names it in the app (its name is the app's, in each language).
	Key string `json:"key" example:"ussr"`
	// Name is how a coin of it is written so that it counts whatever its
	// year ("Angola Portuguesa", not "Angola").
	Name  string `json:"name" example:"União Soviética"`
	Group string `json:"group" enums:"twentieth,empires,colonies"`
	// From and To are the years it existed (as a coin issuer), roughly.
	From int `json:"from" example:"1922"`
	To   int `json:"to" example:"1991"`
	// Today are the ISO codes of the countries it is part of today.
	Today []string `json:"today" example:"RU,UA,BY"`
	// Flag is a name its flag is shown by: its own (a drawing of a country
	// that no longer exists), or the one it flew (a colony its mother
	// country's, Czechoslovakia the Czech Republic's); "" when the app has none.
	Flag string `json:"flag,omitempty" example:"União Soviética"`
	// names are how coins write it, in Portuguese and English; yearNames
	// are names of today's country, counting only for coins of its years.
	names     []string
	yearNames []string
}

// extinct builds an entry: its names, then "|" and the names that count
// only for coins of its years.
func extinct(key, group string, from, to int, today, flag string, names ...string) ExtinctCountry {
	country := ExtinctCountry{Key: key, Group: group, From: from, To: to, Today: strings.Fields(today), Flag: flag}
	byYear := false
	for _, name := range names {
		if name == "|" {
			byYear = true
			continue
		}
		if byYear {
			country.yearNames = append(country.yearNames, name)
		} else {
			country.names = append(country.names, name)
		}
	}
	if len(country.names) > 0 {
		country.Name = country.names[0]
	}
	return country
}

// ExtinctCountries are the countries that no longer exist the app knows, by group.
var ExtinctCountries = []ExtinctCountry{
	// The 20th century.
	extinct("ussr", ExtinctGroupTwentieth, 1922, 1991, "RU UA BY MD EE LV LT GE AM AZ KZ KG TJ TM UZ", "União Soviética",
		"União Soviética", "União das Repúblicas Socialistas Soviéticas", "URSS", "Soviet Union", "USSR", "Union of Soviet Socialist Republics"),
	extinct("yugoslavia", ExtinctGroupTwentieth, 1918, 2003, "RS ME HR SI BA MK XK", "Jugoslávia",
		"Jugoslávia", "Iugoslávia", "Reino da Jugoslávia", "Yugoslavia", "Kingdom of Yugoslavia"),
	extinct("serbia-montenegro", ExtinctGroupTwentieth, 2003, 2006, "RS ME", "Sérvia e Montenegro", "Sérvia e Montenegro", "Serbia and Montenegro"),
	extinct("czechoslovakia", ExtinctGroupTwentieth, 1918, 1992, "CZ SK", "Checoslováquia", "Checoslováquia", "Tchecoslováquia", "Czechoslovakia"),
	extinct("east-germany", ExtinctGroupTwentieth, 1949, 1990, "DE", "Alemanha Oriental",
		"Alemanha Oriental", "República Democrática Alemã", "RDA", "East Germany", "German Democratic Republic", "GDR", "DDR"),
	extinct("netherlands-antilles", ExtinctGroupTwentieth, 1954, 2010, "CW SX BQ", "Antilhas Holandesas",
		"Antilhas Holandesas", "Antilhas Neerlandesas", "Netherlands Antilles"),
	extinct("united-arab-republic", ExtinctGroupTwentieth, 1958, 1971, "EG SY", "República Árabe Unida", "República Árabe Unida", "United Arab Republic"),
	extinct("south-yemen", ExtinctGroupTwentieth, 1967, 1990, "YE", "Iémen do Sul", "Iémen do Sul", "Iêmen do Sul", "South Yemen"),
	extinct("north-yemen", ExtinctGroupTwentieth, 1962, 1990, "YE", "Iémen do Norte", "Iémen do Norte", "Iêmen do Norte", "North Yemen"),
	extinct("south-vietnam", ExtinctGroupTwentieth, 1955, 1975, "VN", "Vietname do Sul", "Vietname do Sul", "Vietnã do Sul", "South Vietnam"),
	extinct("zaire", ExtinctGroupTwentieth, 1971, 1997, "CD", "Zaire", "Zaire"),
	extinct("rhodesia", ExtinctGroupTwentieth, 1923, 1979, "ZW", "Rodésia", "Rodésia", "Rhodesia", "Rodésia do Sul", "Southern Rhodesia"),
	extinct("biafra", ExtinctGroupTwentieth, 1967, 1970, "NG", "Biafra", "Biafra"),
	extinct("katanga", ExtinctGroupTwentieth, 1960, 1963, "CD", "", "Katanga"),
	extinct("manchukuo", ExtinctGroupTwentieth, 1932, 1945, "CN", "Manchukuo", "Manchukuo", "Manchúria"),
	extinct("tannu-tuva", ExtinctGroupTwentieth, 1921, 1944, "RU", "", "Tannu Tuva", "Tuva"),
	extinct("newfoundland", ExtinctGroupTwentieth, 1907, 1949, "CA", "Terra Nova", "Terra Nova", "Newfoundland"),
	extinct("danzig", ExtinctGroupTwentieth, 1920, 1939, "PL", "", "Cidade Livre de Danzig", "Danzig", "Free City of Danzig"),
	extinct("saar", ExtinctGroupTwentieth, 1947, 1956, "DE", "Sarre", "Sarre", "Saar", "Saarland", "Protetorado do Sarre"),
	extinct("irish-free-state", ExtinctGroupTwentieth, 1922, 1937, "IE", "Irlanda",
		"Estado Livre da Irlanda", "Irish Free State", "Saorstát Éireann", "|", "Irlanda", "Ireland"),
	extinct("independent-croatia", ExtinctGroupTwentieth, 1941, 1945, "HR", "",
		"Estado Independente da Croácia", "Independent State of Croatia", "|", "Croácia", "Croatia"),
	extinct("slovak-republic-1939", ExtinctGroupTwentieth, 1939, 1945, "SK", "",
		"República Eslovaca (1939–1945)", "Slovak Republic (1939–1945)", "|", "Eslováquia", "Slovakia"),
	extinct("bohemia-moravia", ExtinctGroupTwentieth, 1939, 1945, "CZ", "",
		"Boémia e Morávia", "Boêmia e Morávia", "Protetorado da Boémia e Morávia", "Bohemia and Moravia", "Protectorate of Bohemia and Moravia"),

	// Empires, kingdoms and the older states.
	extinct("ottoman-empire", ExtinctGroupEmpires, 1299, 1922, "TR", "Império Otomano", "Império Otomano", "Ottoman Empire"),
	extinct("russian-empire", ExtinctGroupEmpires, 1721, 1917, "RU", "Império Russo", "Império Russo", "Russian Empire"),
	extinct("austria-hungary", ExtinctGroupEmpires, 1867, 1918, "AT HU CZ SK SI HR BA", "Áustria-Hungria",
		"Áustria-Hungria", "Império Austro-Húngaro", "Austria-Hungary", "Austro-Hungarian Empire"),
	extinct("austrian-empire", ExtinctGroupEmpires, 1804, 1867, "AT", "Império Austríaco", "Império Austríaco", "Austrian Empire"),
	extinct("german-empire", ExtinctGroupEmpires, 1871, 1918, "DE", "Império Alemão", "Império Alemão", "German Empire"),
	extinct("prussia", ExtinctGroupEmpires, 1701, 1918, "DE PL", "Prússia", "Prússia", "Prussia"),
	extinct("bavaria", ExtinctGroupEmpires, 1806, 1918, "DE", "Baviera", "Baviera", "Bavaria"),
	extinct("saxony", ExtinctGroupEmpires, 1806, 1918, "DE", "Saxónia", "Saxónia", "Saxônia", "Saxony"),
	extinct("wurttemberg", ExtinctGroupEmpires, 1806, 1918, "DE", "Württemberg", "Württemberg"),
	extinct("hanover", ExtinctGroupEmpires, 1814, 1866, "DE", "Hanôver", "Hanôver", "Hanover"),
	extinct("baden", ExtinctGroupEmpires, 1806, 1918, "DE", "", "Baden", "Grão-Ducado de Baden", "Grand Duchy of Baden"),
	extinct("hesse", ExtinctGroupEmpires, 1806, 1918, "DE", "", "Hesse", "Hesse-Darmstadt", "Grão-Ducado de Hesse", "Grand Duchy of Hesse"),
	extinct("hesse-kassel", ExtinctGroupEmpires, 1803, 1866, "DE", "", "Hesse-Kassel", "Hesse-Cassel", "Eleitorado de Hesse", "Electorate of Hesse"),
	extinct("mecklenburg-schwerin", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Mecklemburgo-Schwerin", "Mecklenburg-Schwerin"),
	extinct("mecklenburg-strelitz", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Mecklemburgo-Strelitz", "Mecklenburg-Strelitz"),
	extinct("oldenburg", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Oldemburgo", "Oldenburg"),
	extinct("brunswick", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Brunsvique", "Brunswick", "Braunschweig"),
	extinct("saxe-weimar", ExtinctGroupEmpires, 1809, 1918, "DE", "", "Saxe-Weimar-Eisenach", "Saxe-Weimar", "Sachsen-Weimar-Eisenach"),
	extinct("saxe-coburg-gotha", ExtinctGroupEmpires, 1826, 1918, "DE", "", "Saxe-Coburgo e Gota", "Saxe-Coburgo-Gota", "Saxe-Coburg and Gotha", "Sachsen-Coburg-Gotha"),
	extinct("saxe-meiningen", ExtinctGroupEmpires, 1680, 1918, "DE", "", "Saxe-Meiningen", "Sachsen-Meiningen"),
	extinct("saxe-altenburg", ExtinctGroupEmpires, 1826, 1918, "DE", "", "Saxe-Altenburgo", "Saxe-Altenburg", "Sachsen-Altenburg"),
	extinct("anhalt", ExtinctGroupEmpires, 1863, 1918, "DE", "", "Anhalt", "Ducado de Anhalt", "Duchy of Anhalt"),
	extinct("nassau", ExtinctGroupEmpires, 1806, 1866, "DE", "", "Nassau", "Ducado de Nassau", "Duchy of Nassau"),
	extinct("lippe", ExtinctGroupEmpires, 1789, 1918, "DE", "", "Lippe", "Lippe-Detmold"),
	extinct("schaumburg-lippe", ExtinctGroupEmpires, 1807, 1918, "DE", "", "Schaumburg-Lippe"),
	extinct("waldeck", ExtinctGroupEmpires, 1712, 1918, "DE", "", "Waldeck", "Waldeck-Pyrmont"),
	extinct("reuss", ExtinctGroupEmpires, 1778, 1918, "DE", "", "Reuss", "Reuss-Greiz", "Reuss-Schleiz", "Reuss-Gera"),
	extinct("schwarzburg-rudolstadt", ExtinctGroupEmpires, 1710, 1918, "DE", "", "Schwarzburg-Rudolstadt"),
	extinct("schwarzburg-sondershausen", ExtinctGroupEmpires, 1697, 1918, "DE", "", "Schwarzburg-Sondershausen"),
	extinct("frankfurt", ExtinctGroupEmpires, 1815, 1866, "DE", "", "Cidade Livre de Frankfurt", "Free City of Frankfurt", "|", "Frankfurt"),
	extinct("hamburg", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Cidade Livre de Hamburgo", "Free City of Hamburg", "|", "Hamburgo", "Hamburg"),
	extinct("bremen", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Cidade Livre de Bremen", "Free City of Bremen", "|", "Bremen"),
	extinct("lubeck", ExtinctGroupEmpires, 1815, 1918, "DE", "", "Cidade Livre de Lübeck", "Free City of Lübeck", "|", "Lübeck", "Lubeck"),
	extinct("papal-states", ExtinctGroupEmpires, 754, 1870, "IT VA", "Estados Papais", "Estados Papais", "Estados Pontifícios", "Papal States"),
	extinct("two-sicilies", ExtinctGroupEmpires, 1816, 1861, "IT", "Duas Sicílias",
		"Reino das Duas Sicílias", "Duas Sicílias", "Two Sicilies", "Kingdom of the Two Sicilies"),
	extinct("sardinia", ExtinctGroupEmpires, 1720, 1861, "IT", "Reino da Sardenha", "Reino da Sardenha", "Kingdom of Sardinia"),
	extinct("naples", ExtinctGroupEmpires, 1282, 1816, "IT", "", "Reino de Nápoles", "Kingdom of Naples", "Nápoles", "Naples"),
	extinct("tuscany", ExtinctGroupEmpires, 1569, 1859, "IT", "", "Grão-Ducado da Toscana", "Toscana", "Tuscany", "Grand Duchy of Tuscany"),
	extinct("parma", ExtinctGroupEmpires, 1545, 1859, "IT", "", "Ducado de Parma", "Parma", "Duchy of Parma"),
	extinct("modena", ExtinctGroupEmpires, 1452, 1859, "IT", "", "Ducado de Módena", "Módena", "Modena", "Duchy of Modena"),
	extinct("lombardy-venetia", ExtinctGroupEmpires, 1815, 1866, "IT", "", "Reino Lombardo-Véneto", "Lombardo-Véneto", "Lombardy-Venetia", "Kingdom of Lombardy–Venetia"),
	extinct("venice", ExtinctGroupEmpires, 697, 1797, "IT", "", "República de Veneza", "Republic of Venice", "Veneza", "Venice"),
	extinct("lucca", ExtinctGroupEmpires, 1805, 1847, "IT", "", "Ducado de Lucca", "Principado de Lucca", "Lucca"),
	extinct("hawaii", ExtinctGroupEmpires, 1795, 1898, "US", "Reino do Havai",
		"Reino do Havai", "Reino do Havaí", "Kingdom of Hawaii", "Havai", "Havaí", "Hawaii"),
	extinct("transvaal", ExtinctGroupEmpires, 1852, 1902, "ZA", "Transvaal", "Transvaal", "República Sul-Africana (ZAR)", "South African Republic"),
	extinct("orange-free-state", ExtinctGroupEmpires, 1854, 1902, "ZA", "", "Estado Livre de Orange", "Orange Free State"),

	// Colonies and colonial federations.
	extinct("french-indochina", ExtinctGroupColonies, 1887, 1954, "VN LA KH", "Indochina Francesa", "Indochina Francesa", "French Indochina"),
	extinct("french-west-africa", ExtinctGroupColonies, 1895, 1958, "SN ML GN CI BF NE BJ MR", "França", "África Ocidental Francesa", "French West Africa"),
	extinct("french-equatorial-africa", ExtinctGroupColonies, 1910, 1958, "GA CG CF TD", "França", "África Equatorial Francesa", "French Equatorial Africa"),
	extinct("british-east-africa", ExtinctGroupColonies, 1895, 1920, "KE UG TZ", "Reino Unido", "África Oriental Britânica", "British East Africa"),
	extinct("british-west-africa", ExtinctGroupColonies, 1907, 1958, "NG GH SL GM", "Reino Unido", "África Ocidental Britânica", "British West Africa"),
	extinct("dutch-east-indies", ExtinctGroupColonies, 1800, 1949, "ID", "Países Baixos",
		"Índias Orientais Holandesas", "Índias Orientais Neerlandesas", "Netherlands East Indies", "Dutch East Indies"),
	extinct("british-india", ExtinctGroupColonies, 1858, 1947, "IN PK BD MM", "Reino Unido", "Índia Britânica", "British India"),
	extinct("portuguese-india", ExtinctGroupColonies, 1510, 1961, "IN", "Portugal", "Índia Portuguesa", "Portuguese India"),
	extinct("straits-settlements", ExtinctGroupColonies, 1826, 1946, "SG MY", "Reino Unido", "Estabelecimentos do Estreito", "Straits Settlements"),
	extinct("rhodesia-nyasaland", ExtinctGroupColonies, 1953, 1963, "ZW ZM MW", "Reino Unido",
		"Rodésia e Niassalândia", "Federação da Rodésia e Niassalândia", "Rhodesia and Nyasaland"),
	extinct("portuguese-angola", ExtinctGroupColonies, 1575, 1975, "AO", "Portugal", "Angola Portuguesa", "Portuguese Angola", "|", "Angola"),
	extinct("portuguese-mozambique", ExtinctGroupColonies, 1505, 1975, "MZ", "Portugal", "Moçambique Português", "Portuguese Mozambique", "|", "Moçambique", "Mozambique"),
	extinct("portuguese-cape-verde", ExtinctGroupColonies, 1462, 1975, "CV", "Portugal", "Cabo Verde Português", "Portuguese Cape Verde", "|", "Cabo Verde", "Cape Verde"),
	extinct("portuguese-guinea", ExtinctGroupColonies, 1879, 1974, "GW", "Portugal", "Guiné Portuguesa", "Portuguese Guinea"),
	extinct("portuguese-sao-tome", ExtinctGroupColonies, 1470, 1975, "ST", "Portugal",
		"São Tomé e Príncipe Português", "|", "São Tomé e Príncipe", "Sao Tome and Principe", "São Tomé and Príncipe"),
	extinct("portuguese-timor", ExtinctGroupColonies, 1702, 1975, "TL", "Portugal", "Timor Português", "Portuguese Timor", "|", "Timor"),
	extinct("portuguese-macau", ExtinctGroupColonies, 1557, 1999, "MO", "Portugal", "Macau Português", "Portuguese Macau", "|", "Macau", "Macao"),
	extinct("belgian-congo", ExtinctGroupColonies, 1908, 1960, "CD", "Bélgica",
		"Congo Belga", "Belgian Congo", "Congo Belga e Ruanda-Urundi", "Belgian Congo and Ruanda-Urundi"),
	extinct("ruanda-urundi", ExtinctGroupColonies, 1922, 1962, "RW BI", "Bélgica", "Ruanda-Urundi"),
	extinct("british-guiana", ExtinctGroupColonies, 1831, 1966, "GY", "Reino Unido", "Guiana Britânica", "British Guiana", "British Guiana and West Indies"),
	extinct("british-honduras", ExtinctGroupColonies, 1862, 1973, "BZ", "Reino Unido", "Honduras Britânicas", "British Honduras"),
	extinct("italian-somaliland", ExtinctGroupColonies, 1889, 1941, "SO", "Itália", "Somália Italiana", "Somalilândia Italiana", "Italian Somaliland", "Somalia Italiana"),
	extinct("french-madagascar", ExtinctGroupColonies, 1897, 1958, "MG", "França", "Madagáscar Francês", "French Madagascar", "|", "Madagáscar", "Madagascar"),
	extinct("german-east-africa", ExtinctGroupColonies, 1885, 1919, "TZ RW BI", "Império Alemão", "África Oriental Alemã", "German East Africa", "Deutsch-Ostafrika"),
	extinct("german-new-guinea", ExtinctGroupColonies, 1884, 1919, "PG", "Império Alemão", "Nova Guiné Alemã", "German New Guinea", "Deutsch-Neuguinea"),
	extinct("malaya", ExtinctGroupColonies, 1939, 1963, "MY SG BN", "Reino Unido", "Malaia", "Malaya", "Malaia e Bornéu Britânico", "Malaya and British Borneo"),
	extinct("mandate-palestine", ExtinctGroupColonies, 1920, 1948, "IL PS", "Reino Unido",
		"Mandato Britânico da Palestina", "British Mandate of Palestine", "|", "Palestina", "Palestine"),
	extinct("french-cameroon", ExtinctGroupColonies, 1919, 1959, "CM", "França", "Camarões Franceses", "French Cameroon", "|", "Camarões", "Cameroon", "Cameroun"),
	extinct("french-togo", ExtinctGroupColonies, 1919, 1959, "TG", "França", "Togo Francês", "French Togo", "|", "Togo"),
}

// extinctByName are the entries by the names coins write them by, folded;
// extinctByYearName by the names of today's country counting by year.
var extinctByName, extinctByYearName = func() (map[string]*ExtinctCountry, map[string][]*ExtinctCountry) {
	byName, byYearName := map[string]*ExtinctCountry{}, map[string][]*ExtinctCountry{}
	for i := range ExtinctCountries {
		country := &ExtinctCountries[i]
		for _, name := range country.names {
			byName[foldCountry(name)] = country
		}
		for _, name := range country.yearNames {
			byYearName[foldCountry(name)] = append(byYearName[foldCountry(name)], country)
		}
	}
	return byName, byYearName
}()

var countryParentheses = regexp.MustCompile(`\([^)]*\)`)

func foldCountry(name string) string {
	return strings.Join(strings.FieldsFunc(foldASCII(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

// countryCandidates are the names a coin's country may be known by:
// Numista's forms count too, "Jugoslávia, República Federal Socialista da"
// by the name before the comma, "União Soviética (URSS)" with or without
// the brackets.
func countryCandidates(country string) []string {
	candidates := []string{country, countryParentheses.ReplaceAllString(country, " ")}
	if head, _, found := strings.Cut(country, ","); found {
		candidates = append(candidates, head, countryParentheses.ReplaceAllString(head, " "))
	}
	for _, match := range countryParentheses.FindAllString(country, -1) {
		candidates = append(candidates, strings.Trim(match, "()"))
	}
	return candidates
}

// ExtinctCountryOf is the country that no longer exists a coin is of: by its
// country's name, or by the name of today's country and the coin's year
// (Angola before 1976 is Portuguese Angola). ok is false for another.
func ExtinctCountryOf(country string, year *int) (ExtinctCountry, bool) {
	country = strings.TrimSpace(country)
	if country == "" {
		return ExtinctCountry{}, false
	}
	candidates := countryCandidates(country)
	for _, candidate := range candidates {
		if found := extinctByName[foldCountry(candidate)]; found != nil {
			return *found, true
		}
	}
	if year == nil {
		return ExtinctCountry{}, false
	}
	for _, candidate := range candidates {
		for _, found := range extinctByYearName[foldCountry(candidate)] {
			if *year >= found.From && *year <= found.To {
				return *found, true
			}
		}
	}
	return ExtinctCountry{}, false
}

// IsExtinctCountry tells whether a country's name is one of a country that
// no longer exists, whatever the year (a colony with today's country's name
// needs its coin's year: ExtinctCountryOf).
func IsExtinctCountry(country string) bool {
	_, ok := ExtinctCountryOf(country, nil)
	return ok
}

// ExtinctCountryCount is a country that no longer exists with how many of
// the collection's items are of it, and how many of the wishlist's.
type ExtinctCountryCount struct {
	ExtinctCountry
	Coins    int64 `json:"coins" example:"3"`
	Wishlist int64 `json:"wishlist" example:"1"`
}

// ExtinctGroupCount counts a group's countries, and those the collection has.
type ExtinctGroupCount struct {
	Group string `json:"group" enums:"twentieth,empires,colonies"`
	Owned int    `json:"owned" example:"4"`
	Total int    `json:"total" example:"23"`
}

// ExtinctCountriesReport is every country that no longer exists the app
// knows, by group, with how many of the collection's items are of each.
type ExtinctCountriesReport struct {
	Owned     int                   `json:"owned" example:"12"`
	Total     int                   `json:"total" example:"98"`
	Groups    []ExtinctGroupCount   `json:"groups"`
	Countries []ExtinctCountryCount `json:"countries"`
}

// ReportExtinctCountries counts the collection's and the wishlist's items
// of each country that no longer exists.
func ReportExtinctCountries(collection, wishlist []repository.CoinCountryYear) ExtinctCountriesReport {
	coins, wanted := map[string]int64{}, map[string]int64{}
	for _, coin := range collection {
		if country, ok := ExtinctCountryOf(coin.Country, coin.Year); ok {
			coins[country.Key]++
		}
	}
	for _, coin := range wishlist {
		if country, ok := ExtinctCountryOf(coin.Country, coin.Year); ok {
			wanted[country.Key]++
		}
	}
	report := ExtinctCountriesReport{Total: len(ExtinctCountries), Groups: []ExtinctGroupCount{}, Countries: make([]ExtinctCountryCount, 0, len(ExtinctCountries))}
	groups := map[string]int{}
	for _, country := range ExtinctCountries {
		i, ok := groups[country.Group]
		if !ok {
			i = len(report.Groups)
			groups[country.Group] = i
			report.Groups = append(report.Groups, ExtinctGroupCount{Group: country.Group})
		}
		report.Groups[i].Total++
		if coins[country.Key] > 0 {
			report.Owned++
			report.Groups[i].Owned++
		}
		report.Countries = append(report.Countries, ExtinctCountryCount{ExtinctCountry: country, Coins: coins[country.Key], Wishlist: wanted[country.Key]})
	}
	return report
}
