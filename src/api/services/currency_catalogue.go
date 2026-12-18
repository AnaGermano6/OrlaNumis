package services

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// The catalogue's coins in currencies other than the euro and the escudo:
// the commemorative coins struck for circulation of countries before the
// euro (Germany's marks, France's francs, Spain's pesetas, Italy's lire)
// and of countries outside it (the United Kingdom, Switzerland, the United
// States, Canada, Australia and others), from Numista: year by year, or by
// face value for the countries with many collector coins. Their collector
// coins (silver, gold, proofs) are left out. Numista's searches are read in
// the background, within a share of requests a day, and kept: a past
// year's a year, this year's a week, a face value's three months.

// currencyUnit is a unit of a currency's face values as Numista's titles
// write it after the number ("Deutsche Mark", "Pfennig"), and what it is
// worth in the currency's main unit.
type currencyUnit struct {
	name  string
	worth float64
}

// currencyCatalogue is a country's coins in a currency, from Numista.
type currencyCatalogue struct {
	country  string
	currency string
	issuer   string
	// years are the years searched, from the first to the last (0: this year).
	from, to int
	// queries, when set, search the country's coins of a face value ("50
	// cents") of every year at once, in place of a search for each year:
	// for the countries whose collector coins, of higher face values, are
	// too many to read year by year.
	queries []string
	// extraYears are searched too (the United States' Bicentennial).
	extraYears []int
	units      []currencyUnit
	// max is the highest face value the country struck for circulation.
	max float64
	// span is how many years after its first a commemorative may still be
	// dated (Spain's coins for the 1982 World Cup, dated 1980 to 1982).
	span int
	// allow, when set, keeps only the coins of the country's programmes of
	// circulating commemoratives (the United States', Switzerland's).
	allow func(title string, value float64, year int) bool
	// newInBaseMetal: the country no longer puts its commemoratives into
	// circulation, but strikes them in its coins' metal and face values,
	// sold uncirculated (the United Kingdom since the Coronation's 50 pence,
	// 2023: Numista calls each new one non-circulating). Among the new
	// releases such a commemorative is one too, not in a precious metal; the
	// catalogue keeps those struck for circulation.
	newInBaseMetal bool
	// numistaSays: the titles cannot tell a commemorative from a collector
	// coin (France's, Italy's and the United Kingdom's silver coins say no
	// metal), so a coin the titles keep enters only once Numista's details
	// of it say it is a commemorative struck for circulation; they are asked
	// for in the background, once.
	numistaSays bool
	// value reads a title's face value; built from units.
	value *regexp.Regexp
}

// swissCommemorative keeps Switzerland's circulating commemoratives: its
// 5 francs; its smaller coins with a design of their own are gold.
func swissCommemorative(_ string, value float64, _ int) bool {
	return value == 5
}

// usDollarProgrammes are the United States' dollar coins struck for
// circulation with a design of their own each year; its other dollar
// commemoratives are silver collector coins.
var usDollarProgrammes = regexp.MustCompile(`(?i)presidential|native american|sacagawea|innovation`)

// usCirculatingCommemorative keeps the United States' circulating
// commemoratives: the quarters of the states, parks and women, the
// Bicentennial's quarter, half dollar and dollar (1976), the Westward Journey
// nickels (2004–2005), the Lincoln Bicentennial cents (2009), and the
// Presidential, Native American and Innovation dollars.
func usCirculatingCommemorative(title string, value float64, year int) bool {
	switch value {
	case 0.25:
		return true
	case 0.01:
		return year == 2009
	case 0.05:
		return year == 2004 || year == 2005
	case 0.5:
		return year == 1975 || year == 1976
	case 1:
		return year == 1975 || year == 1976 || usDollarProgrammes.MatchString(title)
	}
	return false
}

// currencyCatalogues are the countries and currencies of the catalogue
// besides the euro and Portugal's escudos.
var currencyCatalogues = func() []currencyCatalogue {
	catalogues := []currencyCatalogue{
		{country: "DE", currency: "DEM", issuer: "allemagne", from: 1952, to: 2001, max: 10,
			units: []currencyUnit{{`deutsche\s+marks?|marks?`, 1}, {`pfennigs?`, 0.01}}},
		{country: "ES", currency: "ESP", issuer: "espagne", from: 1975, to: 2001, max: 500, span: 2,
			units: []currencyUnit{{`pesetas?`, 1}, {`c[eé]ntimos?`, 0.01}}},
		{country: "FR", currency: "FRF", issuer: "france", from: 1960, to: 2001, max: 20, numistaSays: true,
			units: []currencyUnit{{`francs?`, 1}, {`centimes?`, 0.01}}},
		{country: "IT", currency: "ITL", issuer: "italie", from: 1958, to: 2001, max: 1000, numistaSays: true,
			units: []currencyUnit{{`lire|lira`, 1}}},
		{country: "GB", currency: "GBP", issuer: "royaume-uni", from: 1965, max: 2, numistaSays: true, newInBaseMetal: true,
			units: []currencyUnit{{`pounds?`, 1}, {`(?:new\s+)?(?:pence|penny)`, 0.01}, {`shillings?`, 0.05}, {`crowns?`, 0.25}}},
		{country: "CH", currency: "CHF", issuer: "suisse", from: 1936, max: 5, allow: swissCommemorative,
			units: []currencyUnit{{`francs?|franken`, 1}, {`rappen|centimes?`, 0.01}}},
		{country: "US", currency: "USD", issuer: "etats-unis", from: 1999, extraYears: []int{1975, 1976}, max: 1, span: 1, allow: usCirculatingCommemorative,
			units: []currencyUnit{{`dollars?`, 1}, {`cents?`, 0.01}, {`dimes?`, 0.1}}},
		// Searched by face value; Numista's details tell their commemoratives
		// struck for circulation from their collector coins, except Poland's
		// 2 złote, all struck for circulation.
		{country: "CA", currency: "CAD", issuer: "canada", queries: []string{"25 cents", "1 dollar", "2 dollars"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`dollars?`, 1}, {`cents?`, 0.01}}},
		{country: "AU", currency: "AUD", issuer: "australie", queries: []string{"20 cents", "50 cents", "1 dollar", "2 dollars"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`dollars?`, 1}, {`cents?`, 0.01}}},
		{country: "NZ", currency: "NZD", issuer: "nouvelle-zelande", queries: []string{"50 cents", "1 dollar"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`dollars?`, 1}, {`cents?`, 0.01}}},
		{country: "PL", currency: "PLN", issuer: "pologne", queries: []string{"2 złote"}, max: 2,
			units: []currencyUnit{{`z[łl]ot(?:ych|ys|y|e)`, 1}, {`gros(?:zy|ze|z)`, 0.01}}},
		{country: "HU", currency: "HUF", issuer: "hongrie", queries: []string{"50 forint", "100 forint", "200 forint"}, max: 200, numistaSays: true,
			units: []currencyUnit{{`forint`, 1}}},
		{country: "RO", currency: "RON", issuer: "roumanie", queries: []string{"50 bani"}, max: 0.5, numistaSays: true,
			units: []currencyUnit{{`lei|leu`, 1}, {`bani|ban`, 0.01}}},
		{country: "RU", currency: "RUB", issuer: "russie", queries: []string{"2 rubles", "5 rubles", "10 rubles", "25 rubles"}, max: 25, numistaSays: true,
			units: []currencyUnit{{`roubles?|rubles?`, 1}, {`kopecks?|kopeks?`, 0.01}}},
		{country: "BR", currency: "BRL", issuer: "bresil", queries: []string{"1 real"}, max: 1, numistaSays: true,
			units: []currencyUnit{{`reais|real`, 1}, {`centavos?`, 0.01}}},
		{country: "MX", currency: "MXN", issuer: "mexique", queries: []string{"5 pesos", "10 pesos", "20 pesos"}, max: 20, numistaSays: true,
			units: []currencyUnit{{`pesos?`, 1}, {`centavos?`, 0.01}}},
		{country: "AR", currency: "ARS", issuer: "argentine", queries: []string{"1 peso", "2 pesos"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`pesos?`, 1}, {`centavos?`, 0.01}}},
		{country: "JP", currency: "JPY", issuer: "japon", queries: []string{"100 yen", "500 yen"}, max: 500, numistaSays: true,
			units: []currencyUnit{{`yen`, 1}}},
		{country: "DK", currency: "DKK", issuer: "danemark", queries: []string{"10 kroner", "20 kroner"}, max: 20, numistaSays: true,
			units: []currencyUnit{{`kroner|krone`, 1}, {`øre|ore`, 0.01}}},
		{country: "NO", currency: "NOK", issuer: "norvege", queries: []string{"10 kroner", "20 kroner"}, max: 20, numistaSays: true,
			units: []currencyUnit{{`kroner|krone`, 1}, {`øre|ore`, 0.01}}},
		{country: "GI", currency: "GIP", issuer: "gibraltar", queries: []string{"50 pence", "1 pound", "2 pounds"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`pounds?`, 1}, {`(?:new\s+)?(?:pence|penny)`, 0.01}}},
		{country: "IM", currency: "IMP", issuer: "ile_de_man", queries: []string{"50 pence", "1 pound", "2 pounds"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`pounds?`, 1}, {`(?:new\s+)?(?:pence|penny)`, 0.01}}},
		{country: "JE", currency: "JEP", issuer: "jersey", queries: []string{"50 pence", "1 pound", "2 pounds"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`pounds?`, 1}, {`(?:new\s+)?(?:pence|penny)`, 0.01}}},
		{country: "GG", currency: "GGP", issuer: "guernesey", queries: []string{"50 pence", "1 pound", "2 pounds"}, max: 2, numistaSays: true,
			units: []currencyUnit{{`pounds?`, 1}, {`(?:new\s+)?(?:pence|penny)`, 0.01}}},
	}
	for i := range catalogues {
		names := make([]string, len(catalogues[i].units))
		for j, unit := range catalogues[i].units {
			names[j] = "(" + unit.name + ")"
		}
		catalogues[i].value = regexp.MustCompile(`(?i)^\s*(\d+(?:[.,]\d+)?|\d*[¼½¾])\s*(?:` + strings.Join(names, "|") + `)\b`)
	}
	return catalogues
}()

// catalogueCurrencyCountries are the countries outside the euro the
// catalogue has, by their names in English and Portuguese.
var catalogueCurrencyCountries = map[string][]string{
	"GB": {"United Kingdom", "Reino Unido", "UK", "Great Britain", "Grã-Bretanha", "Inglaterra", "England", "royaume-uni"},
	"CH": {"Switzerland", "Suíça", "suisse"},
	"US": {"United States", "Estados Unidos", "United States of America", "Estados Unidos da América", "USA", "EUA", "etats-unis"},
	"CA": {"Canada", "Canadá"},
	"AU": {"Australia", "Austrália", "australie"},
	"NZ": {"New Zealand", "Nova Zelândia", "nouvelle-zelande"},
	"PL": {"Poland", "Polónia", "Polônia", "pologne"},
	"HU": {"Hungary", "Hungria", "hongrie"},
	"RO": {"Romania", "Roménia", "Romênia", "roumanie"},
	"RU": {"Russia", "Rússia", "Russian Federation", "Federação Russa", "russie"},
	"BR": {"Brazil", "Brasil", "bresil"},
	"MX": {"Mexico", "México", "mexique"},
	"AR": {"Argentina", "argentine"},
	"JP": {"Japan", "Japão", "japon"},
	"DK": {"Denmark", "Dinamarca", "danemark"},
	"NO": {"Norway", "Noruega", "norvege"},
	"GI": {"Gibraltar"},
	"IM": {"Isle of Man", "Ilha de Man", "ile_de_man"},
	"JE": {"Jersey"},
	"GG": {"Guernsey", "guernesey"},
}

// catalogueCurrencyCountryCode is the ISO code of a country outside the euro
// the catalogue has, from its name; "" for another.
func catalogueCurrencyCountryCode(name string) string {
	wanted := foldASCII(name)
	for code, names := range catalogueCurrencyCountries {
		for _, candidate := range names {
			if foldASCII(candidate) == wanted {
				return code
			}
		}
	}
	return ""
}

// CatalogueCurrency tells whether the catalogue has a country's coins in a
// currency other than the euro: Portugal's escudos (PTE), and the countries
// and currencies of currencyCatalogues.
func CatalogueCurrency(country, currency string) bool {
	if country == "PT" && currency == "PTE" {
		return true
	}
	for _, catalogue := range currencyCatalogues {
		if catalogue.country == country && catalogue.currency == currency {
			return true
		}
	}
	return false
}

// currencySearch is one of a catalogue's searches of Numista: of a year, or
// of a face value (query) of every year.
type currencySearch struct {
	year  int
	query string
}

// searches are a catalogue's searches: its face values', or its years',
// oldest first. A country still issuing its currency and searched by face
// value is searched by its last two years too, for the new releases.
func (c currencyCatalogue) searches(thisYear int) []currencySearch {
	searches := []currencySearch{}
	for _, query := range c.queries {
		searches = append(searches, currencySearch{query: query})
	}
	if len(c.queries) > 0 {
		if c.to == 0 {
			searches = append(searches, currencySearch{year: thisYear - 1}, currencySearch{year: thisYear})
		}
		return searches
	}
	last := c.to
	if last == 0 {
		last = thisYear
	}
	years := append([]int{}, c.extraYears...)
	for year := c.from; year <= last; year++ {
		years = append(years, year)
	}
	sort.Ints(years)
	for _, year := range years {
		searches = append(searches, currencySearch{year: year})
	}
	return searches
}

// issuerQueryCacheTTL keeps a country's coins of a face value three months:
// new ones come out through the year.
const issuerQueryCacheTTL = 90 * 24 * time.Hour

// searchKey is where a search is kept (its pages under it, ":1", ":2"…), and
// for how long it is fresh.
func (c currencyCatalogue) searchKey(search currencySearch, thisYear int) (string, time.Duration) {
	switch {
	case search.query != "":
		return fmt.Sprintf("issuer-query:v1:%s:%s:en", c.issuer, strings.ReplaceAll(search.query, " ", "_")), issuerQueryCacheTTL
	case search.year == thisYear:
		return fmt.Sprintf("issuer-this-year:v1:%s:%d:en", c.issuer, search.year), issuerThisYearCacheTTL
	}
	return fmt.Sprintf("issuer-year:v1:%s:%d:en", c.issuer, search.year), issuerYearCacheTTL
}

// keptSearch is what the app keeps of a search, however old, without asking
// Numista; kept is false when it never was, fresh whether it is still.
func (s *CoinReleasesService) keptSearch(c currencyCatalogue, search currencySearch, thisYear int) (items []models.NumistaCatalogSearchItem, kept, fresh bool) {
	key, ttl := c.searchKey(search, thisYear)
	cache := s.numista.cache
	for page := 1; ; page++ {
		entry := cache.find(fmt.Sprintf("%s:%d", key, page))
		if entry == nil {
			// A page missing: what was kept, to be asked for again.
			return items, page > 1, false
		}
		if page == 1 {
			kept, fresh = true, cache.clock.Now().Sub(entry.FetchedAt) < ttl
		}
		found, count, err := parseNumistaSearchPage([]byte(entry.Payload))
		if err != nil {
			return items, page > 1, false
		}
		items = append(items, found...)
		if len(found) < NumistaCatalogMaxPageSize || page*NumistaCatalogMaxPageSize >= count {
			return items, true, fresh
		}
	}
}

// askSearch asks Numista for a search, page after page, keeping each, while
// within says the day's share allows another request; the pages kept fresh
// are not asked again, so a search stopped is taken up where it stopped.
func (s *CoinReleasesService) askSearch(ctx context.Context, c currencyCatalogue, search currencySearch, thisYear int, within func() bool) error {
	key, ttl := c.searchKey(search, thisYear)
	numistaSearch := NumistaTypeSearch{Issuer: c.issuer, Year: search.year, Query: search.query, Lang: "en", Count: NumistaCatalogMaxPageSize}
	if search.query != "" {
		numistaSearch.Year = 0
	}
	for page := 1; ; page++ {
		if !within() {
			return nil
		}
		numistaSearch.Page = page
		body, _, _, err := s.numista.cache.Get(ctx, fmt.Sprintf("%s:%d", key, page), ttl, func(ctx context.Context) ([]byte, error) {
			return s.numista.client.SearchTypes(ctx, numistaSearch)
		})
		if err != nil {
			return err
		}
		found, count, err := parseNumistaSearchPage(body)
		if err != nil {
			return err
		}
		if len(found) < NumistaCatalogMaxPageSize || page*NumistaCatalogMaxPageSize >= count {
			return nil
		}
	}
}

// currencyRetry is how long after a reading that left searches out the
// next one may start.
const currencyRetry = 15 * time.Minute

// currencyDailyRequests is how many requests the readings in the background
// may make a day for each Numista key, unless the admin set another
// (SettingNumistaCatalogueDailyRequests): the catalogue fills over days, and
// the app's other uses of Numista keep their share of the month's quota.
const currencyDailyRequests = 50

// currencyCoins lists the coins of currencyCatalogues from the searches the
// app has kept (however old), asking Numista for none; complete is false
// while a search is missing or stale, or a candidate's details are, and
// start then reads them in the background (not again within a quarter of an
// hour), after which version changes.
func (s *CoinReleasesService) currencyCoins(ctx context.Context, start bool) (coins []CoinRelease, complete bool, version int) {
	return s.currencyCoinsOf(start, false, func(currencyCatalogue) bool { return true })
}

// recentCurrencyCoins lists, as currencyCoins, the commemoratives of this
// year and the last of the countries outside the euro (those still issuing
// their currency), for the new releases.
func (s *CoinReleasesService) recentCurrencyCoins(context.Context) []CoinRelease {
	thisYear := s.now().Year()
	all, _, _ := s.currencyCoinsOf(true, true, func(catalogue currencyCatalogue) bool { return catalogue.to == 0 })
	current := s.now().Format("2006-01")
	coins := []CoinRelease{}
	for _, coin := range all {
		if year, err := strconv.Atoi(coin.From[:4]); err == nil && year >= thisYear-1 && year <= thisYear {
			coin.Upcoming = releaseUpcoming(coin.From, coin.To, current)
			coins = append(coins, coin)
		}
	}
	return coins
}

// currencyCoinsOf is currencyCoins of the catalogues wanted; for the new
// releases (recent), with the commemoratives of base metal of a country
// that no longer puts them into circulation (newInBaseMetal).
func (s *CoinReleasesService) currencyCoinsOf(start, recent bool, wanted func(currencyCatalogue) bool) (coins []CoinRelease, complete bool, version int) {
	if s.numista == nil || !s.withCurrencies {
		return nil, true, 0
	}
	thisYear := s.now().Year()
	complete = true
	seen := map[int]bool{}
	// The new releases of base metal already listed, by what they are: Numista
	// catalogues a design's coloured version, and the one its visitors strike,
	// apart; they are one release, with the keys of each.
	inBaseMetal := map[string]int{}
	// Each catalogue read, whether it is still to be read (see currencyCataloguePending).
	pending := map[string]bool{}
	for _, catalogue := range currencyCatalogues {
		if !wanted(catalogue) {
			continue
		}
		key := currencyCatalogueKey(catalogue.country, catalogue.currency)
		pending[key] = false
		for _, search := range catalogue.searches(thisYear) {
			types, kept, fresh := s.keptSearch(catalogue, search, thisYear)
			if !fresh {
				complete = false
			}
			if !kept {
				pending[key] = true
				continue
			}
			for _, item := range types {
				if seen[item.ID] {
					continue
				}
				facts, known := s.numista.CachedTypeFacts(item.ID)
				if catalogue.numistaSays && !known && catalogue.candidate(item.Title, item.MinYear, item.MaxYear) {
					// Its details are still to be asked for.
					complete, pending[key] = false, true
					continue
				}
				coin, ok := catalogue.release(item.ID, item.Title, item.MinYear, item.MaxYear, facts.Classification)
				if !ok && recent && known {
					if coin, ok = catalogue.newReleaseInBaseMetal(item.ID, item.Title, item.MinYear, item.MaxYear, facts); ok {
						same := fmt.Sprintf("%s|%s|%g|%s", coin.Country, strings.ToLower(coin.Title), coin.FaceValue, coin.From)
						if at, listed := inBaseMetal[same]; listed {
							seen[item.ID] = true
							coins[at].Keys = append(coins[at].Keys, coin.Keys...)
							continue
						}
						inBaseMetal[same] = len(coins)
					}
				}
				if ok {
					coin.ImageURL = numistaThumbnail(item)
					seen[item.ID] = true
					coins = append(coins, coin)
				}
			}
		}
	}
	s.currencyMu.Lock()
	if s.currencyPending == nil {
		s.currencyPending = map[string]bool{}
	}
	for key, still := range pending {
		s.currencyPending[key] = still
	}
	if !complete && start && !s.currencyLoading && s.now().Sub(s.currencyLoadedAt) >= currencyRetry {
		s.currencyLoading = true
		s.currencyLoads.Add(1)
		go s.loadCurrencyCatalogues(thisYear)
	}
	version = s.currencyVersion
	s.currencyMu.Unlock()
	return coins, complete, version
}

// currencyCoinsVersion is the version of the coins of currencyCatalogues
// the app has read: it changes when a reading in the background ends.
func (s *CoinReleasesService) currencyCoinsVersion() int {
	s.currencyMu.Lock()
	defer s.currencyMu.Unlock()
	return s.currencyVersion
}

// currencyShareKey is where the requests the readings made on a day are
// kept (with Numista's answers): a restart does not give the day's share again.
func currencyShareKey(day string) string {
	return "currency-share:v1:" + day
}

// currencySpent is how many requests the readings made on a day.
func (s *CoinReleasesService) currencySpent(day string) int {
	entry := s.numista.cache.find(currencyShareKey(day))
	if entry == nil {
		return 0
	}
	spent, _ := strconv.Atoi(strings.TrimSpace(entry.Payload))
	return spent
}

// addCurrencySpent adds requests to the day's count.
func (s *CoinReleasesService) addCurrencySpent(day string, requests int) {
	if requests <= 0 {
		return
	}
	entry := &models.NumistaCacheEntry{Key: currencyShareKey(day), Payload: strconv.Itoa(s.currencySpent(day) + requests), FetchedAt: s.now()}
	if err := s.numista.cache.store.Save(entry); err != nil && s.logger != nil {
		s.logger.Warn("numista", "Could not keep the day's count of the other currencies' readings: %v", err)
	}
}

// currencyBudget is how many requests today's readings may still make.
func (s *CoinReleasesService) currencyBudget() int {
	return s.currencyDailyRequests() - s.currencySpent(s.now().Format("2006-01-02"))
}

func (s *CoinReleasesService) currencyDailyRequests() int {
	if s.currencyDailyLimit > 0 {
		return s.currencyDailyLimit
	}
	keys, perKey := 1, currencyDailyRequests
	if s.numistaKeys != nil {
		keys = max(1, s.numistaKeys())
	}
	if s.dailyShare != nil {
		perKey = s.dailyShare()
	}
	return perKey * keys
}

// forNewReleases tells the searches the new releases need: those of the
// last two years of a country still issuing its currency.
func (c currencyCatalogue) forNewReleases(search currencySearch, thisYear int) bool {
	return c.to == 0 && search.query == "" && search.year >= thisYear-1
}

// currencyCatalogueKey names a catalogue: its country and currency.
func currencyCatalogueKey(country, currency string) string {
	return country + "|" + currency
}

// currencyCataloguePending tells whether a catalogue is still to be read: a
// search Numista has not answered, or a candidate only Numista can tell
// (numistaSays) it has not described.
func (s *CoinReleasesService) currencyCataloguePending(c currencyCatalogue, thisYear int) bool {
	for _, search := range c.searches(thisYear) {
		types, kept, _ := s.keptSearch(c, search, thisYear)
		if !kept {
			return true
		}
		if !c.numistaSays {
			continue
		}
		for _, item := range types {
			if _, known := s.numista.CachedTypeFacts(item.ID); !known && c.candidate(item.Title, item.MinYear, item.MaxYear) {
				return true
			}
		}
	}
	return false
}

// PendingCurrencyCatalogues names the catalogues in other currencies still
// to be read (by country and currency: "GB|GBP"), as the catalogue was last
// built (see Catalogue), when Numista is set up: the catalogue lists them
// already, their coins coming as Numista answers. One never built yet is.
func (s *CoinReleasesService) PendingCurrencyCatalogues() map[string]bool {
	pending := map[string]bool{}
	if s.numista == nil || !s.withCurrencies || s.numistaKeys != nil && s.numistaKeys() == 0 {
		return pending
	}
	s.currencyMu.Lock()
	defer s.currencyMu.Unlock()
	for _, catalogue := range currencyCatalogues {
		key := currencyCatalogueKey(catalogue.country, catalogue.currency)
		if still, known := s.currencyPending[key]; still || !known {
			pending[key] = true
		}
	}
	return pending
}

// WantCurrencyCatalogue puts a catalogue the user opened (a country's coins
// in another currency) before the others in the readings, and starts one
// when it is still to be read: at once the first time it is opened, else
// not within a quarter of an hour of the last reading.
func (s *CoinReleasesService) WantCurrencyCatalogue(country, currency string) {
	if s.numista == nil || !s.withCurrencies {
		return
	}
	thisYear := s.now().Year()
	key := currencyCatalogueKey(country, currency)
	found := false
	for _, catalogue := range currencyCatalogues {
		if currencyCatalogueKey(catalogue.country, catalogue.currency) == key {
			found = s.currencyCataloguePending(catalogue, thisYear)
		}
	}
	if !found {
		return
	}
	s.currencyMu.Lock()
	defer s.currencyMu.Unlock()
	if s.currencyWanted == nil {
		s.currencyWanted = map[string]time.Time{}
	}
	_, before := s.currencyWanted[key]
	s.currencyWanted[key] = s.now()
	if s.currencyLoading || before && s.now().Sub(s.currencyLoadedAt) < currencyRetry {
		return
	}
	s.currencyLoading = true
	s.currencyLoads.Add(1)
	go s.loadCurrencyCatalogues(thisYear)
}

// wantedCurrencyCatalogues are the catalogues the user opened that are
// still to be read, the last opened first.
func (s *CoinReleasesService) wantedCurrencyCatalogues() []currencyCatalogue {
	s.currencyMu.Lock()
	wanted := make(map[string]time.Time, len(s.currencyWanted))
	for key, at := range s.currencyWanted {
		wanted[key] = at
	}
	s.currencyMu.Unlock()
	catalogues := []currencyCatalogue{}
	for _, catalogue := range currencyCatalogues {
		if _, ok := wanted[currencyCatalogueKey(catalogue.country, catalogue.currency)]; ok {
			catalogues = append(catalogues, catalogue)
		}
	}
	sort.SliceStable(catalogues, func(i, j int) bool {
		return wanted[currencyCatalogueKey(catalogues[i].country, catalogues[i].currency)].After(wanted[currencyCatalogueKey(catalogues[j].country, catalogues[j].currency)])
	})
	return catalogues
}

// loadCurrencyCatalogues asks Numista for what currencyCoins misses or
// keeps stale, country by country: a country's searches, then the details
// of its candidates only Numista can tell (numistaSays), so that each
// country is listed whole as soon as it is read; within the day's share of
// requests, and when Numista refuses (its quota, no key) it stops, to go on
// at a later reading. First the new releases' searches (the last two years
// of the countries still issuing their currency), then the countries the
// user opened in the catalogue, the last first, then the others in turn: a
// new install shows the coins outside the euro on its first day, and a
// country opened before the rest.
func (s *CoinReleasesService) loadCurrencyCatalogues(thisYear int) {
	defer s.currencyLoads.Done()
	ctx, recorder := withNumistaOperationRecorder(WithNumistaBackground(context.Background()))
	day := s.now().Format("2006-01-02")
	budget := s.currencyBudget()
	spent := func() int { return int(recorder.attempts.Load()) }
	within := func() bool { return spent() < budget }
	asked, stopped := false, budget <= 0
	// read asks for a catalogue's searches wanted, then for the details of their candidates.
	read := func(catalogue currencyCatalogue, wanted func(currencySearch) bool) {
		for _, search := range catalogue.searches(thisYear) {
			if stopped {
				return
			}
			if !wanted(search) {
				continue
			}
			if _, _, fresh := s.keptSearch(catalogue, search, thisYear); fresh {
				continue
			}
			err := s.askSearch(ctx, catalogue, search, thisYear, within)
			if err == nil {
				asked = true
			}
			stopped = err != nil && numistaRefuses(err) || !within()
		}
		if !catalogue.numistaSays {
			return
		}
		for _, search := range catalogue.searches(thisYear) {
			if stopped {
				return
			}
			if !wanted(search) {
				continue
			}
			types, kept, _ := s.keptSearch(catalogue, search, thisYear)
			if !kept {
				continue
			}
			for _, item := range types {
				if _, known := s.numista.CachedTypeFacts(item.ID); known || !catalogue.candidate(item.Title, item.MinYear, item.MaxYear) {
					continue
				}
				if !within() {
					stopped = true
					return
				}
				_, err := s.numista.typeDetail(ctx, item.ID, "en")
				if err == nil {
					asked = true
				}
				if stopped = err != nil && numistaRefuses(err) || !within(); stopped {
					return
				}
			}
		}
	}
	every := func(currencySearch) bool { return true }
	for _, catalogue := range currencyCatalogues {
		read(catalogue, func(search currencySearch) bool { return catalogue.forNewReleases(search, thisYear) })
	}
	for _, catalogue := range s.wantedCurrencyCatalogues() {
		read(catalogue, every)
	}
	for _, catalogue := range currencyCatalogues {
		read(catalogue, every)
	}
	s.addCurrencySpent(day, spent())
	s.currencyMu.Lock()
	// A catalogue opened and read whole is wanted no more.
	for key := range s.currencyWanted {
		for _, catalogue := range currencyCatalogues {
			if currencyCatalogueKey(catalogue.country, catalogue.currency) == key && !s.currencyCataloguePending(catalogue, thisYear) {
				delete(s.currencyWanted, key)
			}
		}
	}
	s.currencyLoading = false
	s.currencyLoadedAt = s.now()
	if asked {
		s.currencyVersion++
	}
	s.currencyMu.Unlock()
}

var (
	currencyTopic = regexp.MustCompile(`\(([^)]+)\)\s*$`)
	// Trials, projects, pre-series, specimens, restrikes, medals and errors
	// were not issued: in the languages Numista's titles keep them in.
	currencyNotIssued = regexp.MustCompile(`(?i)\b(pattern|ensaio|prova|essai|trial|pr[ée].?s[ée]rie|projet|specimen|sp[ée]cimen|uniface|[ée]preuve|prueba|probe|muster|restrike|refrappe|fantasy|m[ée]daille|mule|error)\b`)
	// A version in a precious metal, or struck as a proof or for sets, is a
	// collector coin: in English, Portuguese, French, German, Italian and
	// Spanish; and the abbreviations, in capitals.
	currencyPrecious     = regexp.MustCompile(`(?i)\b(silver|gold|proof|pi[eé]d?fort|platinum|palladium|bullion|prata|ouro|argent|en\s+or|silber|argento|oro|plata|belle\s+[ée]preuve|fleur\s+de\s+coin|brilliant\s+uncirculated|polierte\s+platte|spiegelglanz)\b`)
	currencyPreciousMark = regexp.MustCompile(`\b(BU|BE|PP|FDC)\b`)
	// What the parentheses say of the design rather than of what it marks:
	// a portrait, a type, a metal ("4th portrait; Brexit"), or the Royal
	// Mint's coins its visitors strike themselves ("Cluedo; Strike Your Own").
	currencyDesignNote = regexp.MustCompile(`(?i)^\s*(\d+(st|nd|rd|th)\s+portrait|.*\btype\b.*|(non-)?magnetic|copper-nickel|cupronickel|nickel-brass|strike\s+your\s+own)\s*$`)
	// The portrait a topic starts with ("1st Portrait - Matildas", Australia's):
	// not what it marks, nor a series.
	currencyPortraitFirst = regexp.MustCompile(`(?i)^\s*\d+(st|nd|rd|th)\s+portrait\s*[-–—]\s*`)
)

// faceValue reads a title's face value in the currency's main unit.
func (c currencyCatalogue) faceValue(title string) (float64, bool) {
	match := c.value.FindStringSubmatch(title)
	if match == nil {
		return 0, false
	}
	number := strings.ReplaceAll(match[1], ",", ".")
	fraction := map[string]float64{"¼": 0.25, "½": 0.5, "¾": 0.75}
	value := 0.0
	for symbol, worth := range fraction {
		if strings.HasSuffix(number, symbol) {
			number, value = strings.TrimSuffix(number, symbol), worth
		}
	}
	if number != "" {
		whole, err := strconv.ParseFloat(number, 64)
		if err != nil {
			return 0, false
		}
		value += whole
	}
	for i, unit := range c.units {
		if match[i+2] != "" {
			return value * unit.worth, value > 0
		}
	}
	return 0, false
}

// currencyTopicName is what a commemorative marks, from its title's last
// parentheses, without what they say of the design ("4th portrait; Brexit"
// → "Brexit"); the title itself when they say nothing else.
func currencyTopicName(title string) string {
	topic := currencyTopic.FindStringSubmatch(title)
	if topic == nil {
		return title
	}
	parts := []string{}
	for _, part := range strings.Split(topic[1], ";") {
		if part = strings.TrimSpace(currencyPortraitFirst.ReplaceAllString(part, "")); part != "" && !currencyDesignNote.MatchString(part) {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return title
	}
	return strings.Join(parts, "; ")
}

// candidate tells whether a type may be a commemorative struck for
// circulation, by its title and years: it names what it marks, its face
// value circulated (not a collector's value), it is dated one year (or a
// few, span), it was issued (no trial, project or medal), it is no proof or
// precious version, and of one of the country's programmes (allow).
func (c currencyCatalogue) candidate(title string, minYear, maxYear *int) bool {
	value, ok := c.faceValue(title)
	return ok && minYear != nil && maxYear != nil && *maxYear-*minYear <= c.span &&
		currencyTopic.MatchString(title) && value <= c.max+1e-9 &&
		!escudoPattern.MatchString(title) && !currencyNotIssued.MatchString(title) &&
		!currencyPrecious.MatchString(title) && !currencyPreciousMark.MatchString(title) &&
		(c.allow == nil || c.allow(title, value, *minYear))
}

// release describes a Numista type of the catalogue's country as a coin of
// the catalogue, when it is a commemorative struck for circulation: a
// candidate, which Numista's classification, when the app has its details,
// confirms; without them, a candidate is one except where only Numista can
// tell (numistaSays). A coin Numista's details call a commemorative is one
// only as a candidate too: its title must still say what it marks.
func (c currencyCatalogue) release(id int, title string, minYear, maxYear *int, classification string) (CoinRelease, bool) {
	if !c.candidate(title, minYear, maxYear) {
		return CoinRelease{}, false
	}
	value, _ := c.faceValue(title)
	switch {
	case classCommemorative.MatchString(classification) && !classCollector.MatchString(classification):
	case classification != "", c.numistaSays:
		// A circulation coin, or a collector one; or not known yet where
		// only Numista can tell.
		return CoinRelease{}, false
	}
	return CoinRelease{
		Source:    CoinReleaseSourceNumista,
		Kind:      CoinReleaseKindCommemorative,
		Country:   c.country,
		Title:     currencyTopicName(title),
		FaceValue: value,
		Currency:  c.currency,
		PageURL:   fmt.Sprintf("https://en.numista.com/catalogue/pieces%d.html", id),
		From:      fmt.Sprintf("%04d-01", *minYear),
		To:        fmt.Sprintf("%04d-12", *minYear),
		Keys:      []string{numistaReleaseKey(id)},
	}, true
}

// preciousComposition is a metal a commemorative of base metal is not:
// Numista's composition, in English or Portuguese.
var preciousComposition = regexp.MustCompile(`(?i)\b(silver|gold|platinum|palladium|prata|ouro|platina|pal[áa]dio)\b`)

// newReleaseInBaseMetal describes, for the new releases, a type of a
// country that no longer puts its commemoratives into circulation
// (newInBaseMetal) as one of them: a candidate by its title (the face value
// of its coins, what it marks, no proof nor precious version) that Numista
// calls non-circulating and says is of a base metal ("Copper-nickel", the
// 2 pounds' "Bimetallic"). It is a collector coin, sold uncirculated.
func (c currencyCatalogue) newReleaseInBaseMetal(id int, title string, minYear, maxYear *int, facts NumistaTypeFacts) (CoinRelease, bool) {
	composition := strings.TrimSpace(facts.Composition)
	if !c.newInBaseMetal || !c.candidate(title, minYear, maxYear) || !classCollector.MatchString(facts.Classification) ||
		composition == "" || preciousComposition.MatchString(composition) {
		return CoinRelease{}, false
	}
	value, _ := c.faceValue(title)
	return CoinRelease{
		Source:    CoinReleaseSourceNumista,
		Kind:      CoinReleaseKindCollector,
		Country:   c.country,
		Title:     currencyTopicName(title),
		FaceValue: value,
		Currency:  c.currency,
		PageURL:   fmt.Sprintf("https://en.numista.com/catalogue/pieces%d.html", id),
		From:      fmt.Sprintf("%04d-01", *minYear),
		To:        fmt.Sprintf("%04d-12", *minYear),
		Keys:      []string{numistaReleaseKey(id)},
	}, true
}
