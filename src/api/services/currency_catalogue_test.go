package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func currencyCatalogueOf(t *testing.T, currency string) currencyCatalogue {
	t.Helper()
	for _, catalogue := range currencyCatalogues {
		if catalogue.currency == currency {
			return catalogue
		}
	}
	t.Fatalf("no catalogue of %s", currency)
	return currencyCatalogue{}
}

func TestCurrencyCatalogue_Release(t *testing.T) {
	year := func(value int) *int { return &value }
	for _, c := range []struct {
		currency, title, classification string
		min, max                        int
		name                            string
		value                           float64
	}{
		// Commemoratives struck for circulation: what they mark, and their face value.
		{"DEM", "5 Deutsche Mark (Germanisches Nationalmuseum)", "", 1952, 1952, "Germanisches Nationalmuseum", 5},
		// Where only Numista can tell (France, Italy, the United Kingdom), its details say so.
		{"FRF", "5 Francs (Eiffel Tower)", "Moedas circulantes comemorativas", 1989, 1989, "Eiffel Tower", 5},
		{"FRF", "½ Franc (Example)", "Circulating commemorative coins", 1990, 1990, "Example", 0.5},
		{"ESP", "25 Pesetas - Juan Carlos I (España '82)", "", 1980, 1982, "España '82", 25},
		{"ITL", "500 Lire (Unità d'Italia)", "Moedas circulantes comemorativas", 1961, 1961, "Unità d'Italia", 500},
		{"GBP", "50 Pence - Elizabeth II (4th portrait; Brexit)", "Moedas circulantes comemorativas", 2020, 2020, "Brexit", 0.5},
		{"GBP", "1 Pound - Elizabeth II (2nd portrait; Royal Arms)", "Moedas circulantes comemorativas", 1983, 1983, "Royal Arms", 1},
		{"GBP", "1 Crown - Elizabeth II (Churchill)", "Moedas circulantes comemorativas", 1965, 1965, "Churchill", 0.25},
		{"CHF", "5 Francs (Gotthard)", "", 1980, 1980, "Gotthard", 5},
		{"USD", `¼ Dollar "Washington Quarter" (Shawnee National Forest, Illinois)`, "", 2016, 2016, "Shawnee National Forest, Illinois", 0.25},
		{"USD", `1 Dollar "Presidential Dollar" (George Washington)`, "", 2007, 2007, "George Washington", 1},
		{"USD", `½ Dollar "Kennedy Half Dollar" (Bicentennial)`, "", 1975, 1976, "Bicentennial", 0.5},
		{"USD", `1 Cent "Lincoln Cent" (Formative Years)`, "", 2009, 2009, "Formative Years", 0.01},
		// Searched by face value: Poland's 2 złote by their titles, the others by Numista's details.
		{"PLN", "2 Złote (Nicolaus Copernicus)", "", 2023, 2023, "Nicolaus Copernicus", 2},
		// As Numista writes them.
		{"PLN", "2 Zlotys (Polish Olympic Team)", "", 1998, 1998, "Polish Olympic Team", 2},
		{"PLN", "2 Zlote 1924 (Obverse of The Knight; Trial strike Ag)", "", 1924, 1924, "", 0},
		{"CAD", "25 Cents - Elizabeth II (Remembrance Day)", "Circulating commemorative coins", 2004, 2004, "Remembrance Day", 0.25},
		// Australia's titles start with the King's portrait: not what they mark.
		{"AUD", "2 Dollars - Charles III (1st Portrait - Matildas)", "Circulating commemorative", 2026, 2026, "Matildas", 2},
		{"AUD", "2 Dollars - Charles III (1st Portrait - Bluey; Bingo Hooray - Coloured)", "Circulating commemorative", 2026, 2026, "Bluey; Bingo Hooray - Coloured", 2},
		{"RUB", "10 Rubles (Yaroslavl)", "Moedas circulantes comemorativas", 2010, 2010, "Yaroslavl", 10},
		{"HUF", "50 Forint (Hungarian Presidency of the EU)", "Circulating commemorative coins", 2011, 2011, "Hungarian Presidency of the EU", 50},
		{"RON", "50 Bani (Romanian Aviation)", "Circulating commemorative coins", 2010, 2010, "Romanian Aviation", 0.5},
		{"JPY", "500 Yen (Hokkaido)", "Circulating commemorative coins", 2008, 2008, "Hokkaido", 500},
		{"BRL", "1 Real (Rio 2016 Olympics - Swimming)", "Circulating commemorative coins", 2014, 2014, "Rio 2016 Olympics - Swimming", 1},
		{"DKK", "20 Kroner (Tower of Copenhagen City Hall)", "Circulating commemorative coins", 2003, 2003, "Tower of Copenhagen City Hall", 20},
		{"IMP", "50 Pence - Elizabeth II (Christmas)", "Circulating commemorative coins", 2015, 2015, "Christmas", 0.5},
		// Not commemoratives struck for circulation:
		{"FRF", "10 Francs / 1½ Euro (Le Penseur)", "Moedas não circulantes", 1996, 1996, "", 0},
		{"FRF", "1 centime Épi (Pré-série)", "", 1960, 1960, "", 0},
		{"FRF", "5 centime Epi (Piéfort en argent)", "", 1961, 1961, "", 0},
		{"FRF", "50 centimes Marianne (Essai-Piéfort bronze-aluminium)", "", 1962, 1962, "", 0},
		{"CHF", "¼ Franc (Albert Einstein)", "", 2020, 2020, "", 0},
		// Only Numista can tell, and its details are not known yet.
		{"FRF", "5 Francs (Eiffel Tower)", "", 1989, 1989, "", 0},
		{"GBP", "50 Pence - Elizabeth II (4th portrait; Brexit)", "", 2020, 2020, "", 0},
		{"DEM", "50 Pfennigs", "", 1949, 2001, "", 0},
		{"FRF", "100 Francs (Panthéon)", "", 1989, 1989, "", 0},
		{"FRF", "1 Franc (Signature \"O. Roty\")", "", 1960, 2001, "", 0},
		{"ITL", "500 Lire (Columbus)", "Moedas não circulantes", 1989, 1989, "", 0},
		{"GBP", "50 Pence - Elizabeth II (4th portrait; Brexit; Silver Proof)", "", 2020, 2020, "", 0},
		{"GBP", "2 Pence - Elizabeth II (4th portrait; non-magnetic)", "", 1998, 1999, "", 0},
		{"GBP", "5 Pounds - Elizabeth II (Queen Mother)", "", 2000, 2000, "", 0},
		{"GBP", "20 Pence - Elizabeth II (3rd portrait)", "Moedas circulantes comuns", 1985, 1985, "", 0},
		{"CHF", "5 Francs (Pattern)", "", 1985, 1985, "", 0},
		{"USD", `1 Dollar (Jamestown 400th Anniversary)`, "", 2007, 2007, "", 0},
		{"USD", `½ Dollar (Apollo 11 50th Anniversary)`, "", 2019, 2019, "", 0},
		{"USD", `5 Cents "Jefferson Nickel" (1st portrait)`, "", 1938, 2003, "", 0},
		{"CAD", "25 Cents - Elizabeth II (Remembrance Day)", "", 2004, 2004, "", 0},
		{"CAD", "1 Dollar - Elizabeth II (Voyageur)", "Moedas não circulantes", 1985, 1985, "", 0},
		{"AUD", "5 Dollars - Elizabeth II (Bicentenary)", "Circulating commemorative coins", 1988, 1988, "", 0},
		{"RUB", "3 Rubles (Saint Petersburg; silver)", "", 2003, 2003, "", 0},
	} {
		catalogue := currencyCatalogueOf(t, c.currency)
		coin, ok := catalogue.release(7, c.title, year(c.min), year(c.max), c.classification)
		if ok != (c.name != "") || ok && (coin.Title != c.name || coin.FaceValue != c.value) {
			t.Errorf("%s %q = %+v, %v", c.currency, c.title, coin, ok)
		}
		if ok && (coin.Kind != CoinReleaseKindCommemorative || coin.Currency != c.currency || coin.Country != catalogue.country || coin.From != fmt.Sprint(c.min)+"-01" || coin.Keys[0] != "numista:7" || coin.PageURL != "https://en.numista.com/catalogue/pieces7.html") {
			t.Errorf("%s %q = %+v", c.currency, c.title, coin)
		}
	}
}

// Only a country that no longer puts its commemoratives into circulation
// has its non-circulating ones of base metal among the new releases.
func TestCurrencyCatalogue_NewReleaseInBaseMetal(t *testing.T) {
	year := func(y int) *int { return &y }
	for _, c := range []struct {
		currency, title, classification, composition, name string
		value                                              float64
	}{
		{"GBP", "50 Pence - Charles III (The Snowman)", "Non-circulating coins", "Copper-nickel", "The Snowman", 0.5},
		{"GBP", "50 Pence - Charles III (Cluedo; Strike Your Own)", "Non-circulating coins", "Copper-nickel", "Cluedo", 0.5},
		{"GBP", "2 Pounds - Charles III (Copper-Nickel - Off-Metal Error)", "Non-circulating coins", "Copper-nickel", "", 0},
		{"GBP", "2 Pounds - Charles III (HMS Beagle)", "Moedas não circulantes", "Bimetálica: núcleo de cuproníquel, anel de níquel-latão", "HMS Beagle", 2},
		{"GBP", "1 Penny - Charles III (Maundy Money)", "Non-circulating coins", "Silver (.925)", "", 0},
		{"GBP", "50 Pence - Charles III (The Snowman; Silver Proof)", "Non-circulating coins", "Silver", "", 0},
		{"GBP", "5 Pounds - Charles III (Coronation)", "Non-circulating coins", "Copper-nickel", "", 0},
		{"GBP", "50 Pence - Charles III (Coronation)", "Circulating commemorative coins", "Copper-nickel", "", 0},
		{"GBP", "50 Pence - Charles III (The Snowman)", "Non-circulating coins", "", "", 0},
		{"CAD", "25 Cents - Charles III (Remembrance)", "Non-circulating coins", "Nickel plated steel", "", 0},
	} {
		catalogue := currencyCatalogueOf(t, c.currency)
		coin, ok := catalogue.newReleaseInBaseMetal(7, c.title, year(2026), year(2026), NumistaTypeFacts{Classification: c.classification, Composition: c.composition})
		if ok != (c.name != "") || ok && (coin.Title != c.name || coin.FaceValue != c.value || coin.Kind != CoinReleaseKindCollector || coin.Keys[0] != "numista:7") {
			t.Errorf("%s %q = %+v, %v", c.currency, c.title, coin, ok)
		}
	}
}

func TestCatalogueCurrency(t *testing.T) {
	for _, known := range [][2]string{{"PT", "PTE"}, {"DE", "DEM"}, {"FR", "FRF"}, {"ES", "ESP"}, {"IT", "ITL"}, {"GB", "GBP"}, {"CH", "CHF"}, {"US", "USD"}} {
		if !CatalogueCurrency(known[0], known[1]) {
			t.Errorf("%s in %s", known[0], known[1])
		}
	}
	for _, unknown := range [][2]string{{"PT", "DEM"}, {"GB", "EUR"}, {"CN", "CNY"}} {
		if CatalogueCurrency(unknown[0], unknown[1]) {
			t.Errorf("%s in %s", unknown[0], unknown[1])
		}
	}
}

// currencyNumista answers searches of an issuer's year, counting them, until
// it refuses (out of quota).
type currencyNumista struct {
	mu      sync.Mutex
	bodies  map[string]string
	refuse  bool
	refused int
	calls   int
	// inReading counts the requests of the readings in the background (those within the day's share).
	inReading int
	// pages are a search's pages by "issuer|query", page 1 first.
	pages map[string][]string
	// details are the types Numista describes, by id; described counts the asks.
	details   map[int]string
	described []int
	issuers   map[string]int
}

func (n *currencyNumista) SearchTypes(ctx context.Context, search NumistaTypeSearch) ([]byte, error) {
	recordNumistaAttempt(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	n.calls++
	if ctx.Value(numistaOperationRecorderKey{}) != nil {
		n.inReading++
	}
	n.issuers[search.Issuer]++
	// Portugal's escudos and the euro collector coins are answered: the
	// other currencies' searches come after them.
	if n.refuse && search.Year != 0 && search.Issuer != "portugal" {
		n.refused++
		return nil, &NumistaError{Kind: NumistaErrorQuotaLimited}
	}
	if body, ok := n.bodies[fmt.Sprintf("%s|%d", search.Issuer, search.Year)]; ok && search.Query == "" {
		return []byte(body), nil
	}
	if body, ok := n.bodies[search.Issuer+"|"+search.Query]; ok && search.Query != "" {
		return []byte(body), nil
	}
	if pages, ok := n.pages[search.Issuer+"|"+search.Query]; ok && search.Page >= 1 && search.Page <= len(pages) {
		return []byte(pages[search.Page-1]), nil
	}
	return []byte(`{"count": 0, "types": []}`), nil
}
func (n *currencyNumista) TypeDetail(ctx context.Context, typeID int, _ string) ([]byte, error) {
	recordNumistaAttempt(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if ctx.Value(numistaOperationRecorderKey{}) != nil {
		n.inReading++
	}
	n.described = append(n.described, typeID)
	if body, ok := n.details[typeID]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("not asked")
}
func (n *currencyNumista) Issuers(context.Context, string) ([]byte, error) { return []byte(`[]`), nil }
func (n *currencyNumista) Issues(context.Context, int) ([]byte, error) {
	return nil, errors.New("not asked")
}

// serviceNumistaClock is a Numista clock that reads a test's day.
type serviceNumistaClock func() time.Time

func (c serviceNumistaClock) Now() time.Time { return c() }

func newCurrencyCatalogue(t *testing.T, client *currencyNumista, now time.Time) *CoinReleasesService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&models.NumistaCacheEntry{}); err != nil {
		t.Fatal(err)
	}
	// The cache tells fresh from old by the test's first day, not the real
	// one: a test written for a past day keeps working on the days after (and,
	// as the real clock within one run, it stands still while the test's days
	// go by).
	clock := serviceNumistaClock(func() time.Time { return now })
	cache := NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), clock, nil)
	service := NewCoinReleasesService(nil).WithNumista(NewNumistaCatalogService(client, cache)).WithCurrencies()
	service.now = func() time.Time { return now }
	// Every search in one reading, unless a test sets the day's share.
	service.currencyDailyLimit = 100000
	return service
}

func TestCoinCatalogue_OtherCurrenciesReadInTheBackground(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, details: map[int]string{
		// Where only Numista can tell (the United Kingdom), its details say so.
		501: `{"id": 501, "title": "50 Pence - Elizabeth II (4th portrait; Brexit)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2020, "max_year": 2020, "type": "Circulating commemorative coins"}`,
	}, bodies: map[string]string{
		"royaume-uni|2020": `{"count": 2, "types": [
			{"id": 501, "title": "50 Pence - Elizabeth II (4th portrait; Brexit)", "issuer": {"code": "royaume-uni"}, "min_year": 2020, "max_year": 2020},
			{"id": 502, "title": "50 Pence - Elizabeth II (4th portrait; Brexit; Silver Proof)", "issuer": {"code": "royaume-uni"}, "min_year": 2020, "max_year": 2020}
		]}`,
		"allemagne|1952": `{"count": 1, "types": [
			{"id": 601, "title": "5 Deutsche Mark (Germanisches Nationalmuseum)", "issuer": {"code": "allemagne"}, "min_year": 1952, "max_year": 1952}
		]}`,
		// This year's coins, kept a week.
		"etats-unis|2026": `{"count": 1, "types": [
			{"id": 701, "title": "¼ Dollar \"Washington Quarter\" (Semiquincentennial)", "issuer": {"code": "etats-unis"}, "min_year": 2026, "max_year": 2026}
		]}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))

	// Nothing kept yet: none listed, the catalogue not complete, and Numista asked in the background.
	first := service.Catalogue(context.Background())
	for _, coin := range first {
		if coin.Currency != "" {
			t.Fatalf("listed before Numista answered: %+v", coin)
		}
	}
	if service.CatalogueComplete() {
		t.Fatal("complete before Numista answered")
	}
	service.currencyLoads.Wait()
	// Every country's years, once each.
	if client.issuers["royaume-uni"] != 62 || client.issuers["etats-unis"] != 30 || client.issuers["allemagne"] != 50 || client.issuers["suisse"] != 91 {
		t.Fatalf("searches = %v", client.issuers)
	}

	byKey := map[string]CoinRelease{}
	for _, coin := range service.Catalogue(context.Background()) {
		if coin.Currency != "" {
			byKey[coin.Keys[0]] = coin
		}
	}
	if len(byKey) != 3 || byKey["numista:501"].Title != "Brexit" || byKey["numista:501"].Currency != "GBP" || byKey["numista:601"].Country != "DE" || byKey["numista:701"].FaceValue != 0.25 {
		t.Fatalf("other currencies = %+v", byKey)
	}
	if !service.CatalogueComplete() {
		t.Fatal("not complete once Numista answered every search")
	}
	// Only the United Kingdom's candidate was described: not its silver proof, not the others'.
	if len(client.described) != 1 || client.described[0] != 501 {
		t.Fatalf("described = %v", client.described)
	}
	// Kept: read again, Numista is not asked.
	calls := client.calls
	service.catalogueLoadedAt = time.Time{}
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.calls != calls {
		t.Fatalf("asked Numista again: %d searches", client.calls-calls)
	}
}

func TestCoinCatalogue_OtherCurrenciesStopWhenNumistaRefuses(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, refuse: true}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	// Refused (the first search, the new releases' United Kingdom of last
	// year): no other search, and none again within a quarter of an hour.
	if client.refused != 1 || client.issuers["royaume-uni"] != 1 || client.issuers["allemagne"] != 0 || client.issuers["suisse"] != 0 {
		t.Fatalf("searches after a refusal = %d, %v", client.refused, client.issuers)
	}
	service.catalogueLoadedAt = time.Time{}
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.refused != 1 || service.CatalogueComplete() {
		t.Fatalf("searches = %d, complete = %v", client.refused, service.CatalogueComplete())
	}
}

func TestCoinCatalogue_NoOtherCurrenciesUnlessAsked(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	service.withCurrencies = false
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.issuers["royaume-uni"] != 0 {
		t.Fatalf("searches = %v", client.issuers)
	}
}

func TestCoinReleases_CountriesOutsideTheEuro(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"etats-unis|2026": `{"count": 1, "types": [
			{"id": 701, "title": "¼ Dollar \"Washington Quarter\" (Semiquincentennial)", "issuer": {"code": "etats-unis"}, "min_year": 2026, "max_year": 2026,
				"obverse_thumbnail": "https://en.numista.com/catalogue/photos/etats-unis/701-o-180.jpg", "reverse_thumbnail": "https://en.numista.com/catalogue/photos/etats-unis/701-r-180.jpg"}
		]}`,
		"suisse|2025": `{"count": 1, "types": [
			{"id": 801, "title": "5 Francs (Matterhorn)", "issuer": {"code": "suisse"}, "min_year": 2025, "max_year": 2025,
				"obverse_thumbnail": "https://en.numista.com/catalogue/photos/suisse/801-o-180.jpg"}
		]}`,
		// Too old for the new releases; before the euro, none new.
		"suisse|2020": `{"count": 1, "types": [
			{"id": 802, "title": "5 Francs (Older)", "issuer": {"code": "suisse"}, "min_year": 2020, "max_year": 2020}
		]}`,
		"allemagne|2001": `{"count": 1, "types": [
			{"id": 601, "title": "10 Deutsche Mark (Farewell)", "issuer": {"code": "allemagne"}, "min_year": 2001, "max_year": 2001}
		]}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))

	// Not listed by Numista yet: no group of theirs; they are asked for in the background.
	if groups := service.Releases(context.Background()); len(groups) != 2 {
		t.Fatalf("groups before Numista answered = %d", len(groups))
	}
	service.currencyLoads.Wait()
	groups := service.Releases(context.Background())
	if len(groups) != 3 || groups[2].Source != CoinReleaseGroupOthers || groups[2].Year != 2026 {
		t.Fatalf("groups = %+v", groups)
	}
	titles := []string{}
	for _, release := range groups[2].Releases {
		titles = append(titles, release.Title)
		if release.Upcoming || release.Source != CoinReleaseSourceNumista || release.Kind != CoinReleaseKindCommemorative {
			t.Fatalf("release = %+v", release)
		}
	}
	if len(titles) != 2 || titles[0] != "Semiquincentennial" || titles[1] != "Matterhorn" {
		t.Fatalf("outside the euro = %v", titles)
	}
	// Numista's thumbnails, as its search gave them: the reverse, where the
	// design is, else the obverse.
	if images := []string{groups[2].Releases[0].ImageURL, groups[2].Releases[1].ImageURL}; images[0] != "https://en.numista.com/catalogue/photos/etats-unis/701-r-180.jpg" ||
		images[1] != "https://en.numista.com/catalogue/photos/suisse/801-o-180.jpg" {
		t.Fatalf("images = %v", images)
	}
}

// The United Kingdom no longer puts its commemoratives into circulation:
// its new 50 pence and 2 pounds of base metal, sold uncirculated, are among
// the new releases (as collector coins), not those of silver nor its errors;
// a design's coloured version, and the one visitors strike, are the same
// release; the catalogue keeps those struck for circulation.
func TestCoinReleases_TheUnitedKingdomsNewCommemorativesOfBaseMetal(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"royaume-uni|2026": `{"count": 7, "types": [
			{"id": 611, "title": "50 Pence - Charles III (The Snowman)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 615, "title": "50 Pence - Charles III (The Snowman)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 616, "title": "50 Pence - Charles III (The Snowman; Strike Your Own)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 617, "title": "2 Pounds - Charles III (Copper-Nickel - Off-Metal Error)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 612, "title": "2 Pounds - Charles III (HMS Beagle)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 613, "title": "1 Penny - Charles III (Maundy Money)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026},
			{"id": 614, "title": "50 Pence - Charles III (The Snowman; Silver Proof)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026}
		]}`,
	}, details: map[int]string{
		611: `{"id": 611, "title": "50 Pence - Charles III (The Snowman)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Copper-nickel"}}`,
		612: `{"id": 612, "title": "2 Pounds - Charles III (HMS Beagle)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Bimetallic: copper-nickel centre in nickel brass ring"}}`,
		615: `{"id": 615, "title": "50 Pence - Charles III (The Snowman)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Copper-nickel"}}`,
		616: `{"id": 616, "title": "50 Pence - Charles III (The Snowman; Strike Your Own)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Copper-nickel"}}`,
		613: `{"id": 613, "title": "1 Penny - Charles III (Maundy Money)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Silver (.925)"}}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	service.Releases(context.Background())
	service.currencyLoads.Wait()

	groups := service.Releases(context.Background())
	if len(groups) != 3 || groups[2].Source != CoinReleaseGroupOthers {
		t.Fatalf("groups = %+v", groups)
	}
	titles := []string{}
	for _, release := range groups[2].Releases {
		if release.Country != "GB" {
			continue
		}
		titles = append(titles, release.Title)
		if release.Title == "The Snowman" && strings.Join(release.Keys, ",") != "numista:611,numista:615,numista:616" {
			t.Fatalf("the Snowman's keys = %v", release.Keys)
		}
		if release.Kind != CoinReleaseKindCollector || release.Currency != "GBP" || release.Upcoming {
			t.Fatalf("release = %+v", release)
		}
	}
	if strings.Join(titles, ", ") != "HMS Beagle, The Snowman" && strings.Join(titles, ", ") != "The Snowman, HMS Beagle" {
		t.Fatalf("the United Kingdom's new releases = %v", titles)
	}
	coins, _, _ := service.currencyCoins(context.Background(), false)
	for _, coin := range coins {
		if coin.Country == "GB" {
			t.Fatalf("in the catalogue: %+v", coin)
		}
	}
}

// A new install shows the coins outside the euro on its first day: their
// last two years come before the rest of the catalogue.
func TestCoinReleases_OutsideTheEuroReadFirst(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"etats-unis|2026": `{"count": 1, "types": [
			{"id": 701, "title": "¼ Dollar \"Washington Quarter\" (Semiquincentennial)", "issuer": {"code": "etats-unis"}, "min_year": 2026, "max_year": 2026}
		]}`,
		"suisse|2025": `{"count": 1, "types": [
			{"id": 801, "title": "5 Francs (Matterhorn)", "issuer": {"code": "suisse"}, "min_year": 2025, "max_year": 2025}
		]}`,
		"canada|2026": `{"count": 2, "types": [
			{"id": 901, "title": "2 Dollars - Charles III (Polar bear)", "issuer": {"code": "canada"}, "min_year": 2026, "max_year": 2026},
			{"id": 902, "title": "1 Dollar - Charles III (Loon; Tribute)", "issuer": {"code": "canada"}, "min_year": 2026, "max_year": 2026}
		]}`,
	}, details: map[int]string{
		901: `{"id": 901, "title": "2 Dollars - Charles III (Polar bear)", "category": "coin", "issuer": {"code": "canada", "name": "Canada"}, "min_year": 2026, "max_year": 2026, "type": "Circulating commemorative coins"}`,
		902: `{"id": 902, "title": "1 Dollar - Charles III (Loon; Tribute)", "category": "coin", "issuer": {"code": "canada", "name": "Canada"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins"}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	// The day's share: the last two years of the countries still issuing
	// their currency (3 by year, 17 by face value) and Canada's two details.
	service.currencyDailyLimit = 42

	service.Releases(context.Background())
	service.currencyLoads.Wait()
	if client.issuers["allemagne"] != 0 || client.issuers["royaume-uni"] != 2 || client.issuers["suisse"] != 2 || client.issuers["canada"] != 2 || client.issuers["guernesey"] != 2 {
		t.Fatalf("searches on the first day = %v", client.issuers)
	}
	if len(client.described) != 2 {
		t.Fatalf("described = %v", client.described)
	}
	groups := service.Releases(context.Background())
	if len(groups) != 3 || groups[2].Source != CoinReleaseGroupOthers {
		t.Fatalf("groups = %+v", groups)
	}
	titles := []string{}
	for _, release := range groups[2].Releases {
		titles = append(titles, release.Country+" "+release.Title)
	}
	// Canada's circulating commemorative, not its collector coin.
	if strings.Join(titles, ", ") != "CA Polar bear, US Semiquincentennial, CH Matterhorn" {
		t.Fatalf("outside the euro = %v", titles)
	}
}

// The catalogue is read country by country, each whole (its searches, then
// the details only Numista can tell) before the next, so that each is listed
// as soon as it is read; a country the user opened comes before the others;
// the countries still to be read are named.
func TestCoinCatalogue_OtherCurrenciesCountryByCountryTheOpenedFirst(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"france|1989": `{"count": 1, "types": [
			{"id": 401, "title": "5 Francs (Eiffel Tower)", "issuer": {"code": "france"}, "min_year": 1989, "max_year": 1989}
		]}`,
	}, details: map[int]string{
		401: `{"id": 401, "title": "5 Francs (Eiffel Tower)", "category": "coin", "issuer": {"code": "france", "name": "France"}, "min_year": 1989, "max_year": 1989, "type": "Circulating commemorative coins"}`,
	}}
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	service := newCurrencyCatalogue(t, client, now)
	service.now = func() time.Time { return now }
	// Nothing built yet: every country is still to be read.
	if pending := service.PendingCurrencyCatalogues(); len(pending) != len(currencyCatalogues) {
		t.Fatalf("pending before any reading = %v", pending)
	}

	// Japan opened: after the new releases' searches (the last two years of
	// 3 countries by year and of 17 by face value), its two face values,
	// before Germany's years.
	service.currencyDailyLimit = 42
	service.WantCurrencyCatalogue("JP", "JPY")
	service.currencyLoads.Wait()
	if client.issuers["japon"] != 4 || client.issuers["allemagne"] != 0 {
		t.Fatalf("searches = %v", client.issuers)
	}
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if pending := service.PendingCurrencyCatalogues(); pending["JP|JPY"] || !pending["DE|DEM"] || !pending["FR|FRF"] {
		t.Fatalf("pending = %v", pending)
	}
	// Read whole, it is wanted no more.
	service.currencyMu.Lock()
	wanted := len(service.currencyWanted)
	service.currencyMu.Unlock()
	if wanted != 0 {
		t.Fatalf("still wanted: %d", wanted)
	}

	// The next day: Germany's and Spain's years, then France's and the
	// details of its candidate at once, before Italy's years.
	// (Spain, France and Italy are searched for their euro collector coins too: counted apart.)
	now = now.Add(24 * time.Hour)
	before := map[string]int{}
	for issuer, count := range client.issuers {
		before[issuer] = count
	}
	service.currencyDailyLimit = 50 + 27 + 42 + 1
	service.catalogueLoadedAt = time.Time{}
	service.currencyLoadedAt = time.Time{}
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if read := func(issuer string) int { return client.issuers[issuer] - before[issuer] }; read("allemagne") != 50 || read("espagne") != 27 || read("france") != 42 || read("italie") != 0 {
		t.Fatalf("searches = %v, before %v", client.issuers, before)
	}
	if len(client.described) != 1 || client.described[0] != 401 {
		t.Fatalf("described = %v", client.described)
	}
	service.catalogueLoadedAt = time.Time{}
	titles := []string{}
	for _, coin := range service.Catalogue(context.Background()) {
		if coin.Currency == "FRF" {
			titles = append(titles, coin.Title)
		}
	}
	if fmt.Sprint(titles) != "[Eiffel Tower]" {
		t.Fatalf("France = %v", titles)
	}
	if pending := service.PendingCurrencyCatalogues(); pending["FR|FRF"] || pending["DE|DEM"] || !pending["IT|ITL"] {
		t.Fatalf("pending = %v", pending)
	}
}

func TestIsNumistaImage(t *testing.T) {
	for image, want := range map[string]bool{
		"https://en.numista.com/catalogue/photos/canada/2965-180.jpg": true,
		"https://numista.com/x.jpg":                                   true,
		"https://www.ecb.europa.eu/euro/coins/comm/html/x.jpg":        false,
		"https://notnumista.com/x.jpg":                                false,
		"https://en.numista.com.evil.example/x.jpg":                   false,
		"": false,
	} {
		if got := IsNumistaImage(image); got != want {
			t.Errorf("IsNumistaImage(%q) = %v, want %v", image, got, want)
		}
	}
}

func TestCoinCatalogue_OtherCurrenciesByFaceValueWithinTheDaysShare(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, details: map[int]string{
		901: `{"id": 901, "title": "25 Cents - Elizabeth II (Remembrance Day)", "category": "coin", "issuer": {"code": "canada", "name": "Canada"}, "min_year": 2004, "max_year": 2004, "type": "Circulating commemorative coins"}`,
		902: `{"id": 902, "title": "25 Cents - Elizabeth II (Coloured Butterfly)", "category": "coin", "issuer": {"code": "canada", "name": "Canada"}, "min_year": 2004, "max_year": 2004, "type": "Non-circulating coins"}`,
	}, bodies: map[string]string{
		"canada|25 cents": `{"count": 3, "types": [
			{"id": 901, "title": "25 Cents - Elizabeth II (Remembrance Day)", "issuer": {"code": "canada"}, "min_year": 2004, "max_year": 2004},
			{"id": 902, "title": "25 Cents - Elizabeth II (Coloured Butterfly)", "issuer": {"code": "canada"}, "min_year": 2004, "max_year": 2004},
			{"id": 903, "title": "25 Cents - Elizabeth II (Caribou)", "issuer": {"code": "canada"}, "min_year": 1968, "max_year": 1989}
		]}`,
		"pologne|2 złote": `{"count": 1, "types": [
			{"id": 951, "title": "2 Złote (Nicolaus Copernicus)", "issuer": {"code": "pologne"}, "min_year": 2023, "max_year": 2023}
		]}`,
	}}
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	service := newCurrencyCatalogue(t, client, now)
	service.now = func() time.Time { return now }
	service.currencyDailyLimit = 40

	// A day's share: the reading stops when it is spent.
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.inReading != 40 {
		t.Fatalf("requests on the first day = %d", client.inReading)
	}
	// Later the same day: none more.
	now = now.Add(time.Hour)
	service.catalogueLoadedAt = time.Time{}
	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.inReading != 40 {
		t.Fatalf("requests later the same day = %d", client.inReading)
	}
	// The days after: the rest, searches by face value (one each) and the
	// details of Canada's candidates only (not of a coin of many years).
	for day := 1; day <= 30 && !service.CatalogueComplete(); day++ {
		now = now.Add(24 * time.Hour)
		service.catalogueLoadedAt = time.Time{}
		service.Catalogue(context.Background())
		service.currencyLoads.Wait()
		service.catalogueLoadedAt = time.Time{}
		service.Catalogue(context.Background())
	}
	if !service.CatalogueComplete() {
		t.Fatal("never complete")
	}
	// Each face value once, and the last two years for the new releases.
	if client.issuers["canada"] != 5 || client.issuers["pologne"] != 3 {
		t.Fatalf("searches = %v", client.issuers)
	}
	if len(client.described) != 2 {
		t.Fatalf("described = %v", client.described)
	}
	byKey := map[string]CoinRelease{}
	for _, coin := range service.Catalogue(context.Background()) {
		if coin.Currency != "" {
			byKey[coin.Keys[0]] = coin
		}
	}
	// Canada's commemorative struck for circulation, not its collector coin; Poland's by its title.
	if len(byKey) != 2 || byKey["numista:901"].Currency != "CAD" || byKey["numista:901"].FaceValue != 0.25 || byKey["numista:951"].Title != "Nicolaus Copernicus" {
		t.Fatalf("coins = %+v", byKey)
	}

	// Three months on, the searches by face value are stale: their coins
	// still listed while they are asked for again.
	now = now.Add(100 * 24 * time.Hour)
	service.catalogueLoadedAt = time.Time{}
	coins := service.Catalogue(context.Background())
	listed := 0
	for _, coin := range coins {
		if coin.Currency == "CAD" || coin.Currency == "PLN" {
			listed++
		}
	}
	if listed != 2 || service.CatalogueComplete() {
		t.Fatalf("stale: %d listed, complete %v", listed, service.CatalogueComplete())
	}
	service.currencyLoads.Wait()
}

func TestCoinCatalogue_OtherCurrenciesDaysShareForEachKey(t *testing.T) {
	service := newCurrencyCatalogue(t, &currencyNumista{issuers: map[string]int{}}, time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC))
	service.currencyDailyLimit = 0
	if got := service.currencyDailyRequests(); got != 50 {
		t.Fatalf("one key: %d a day", got)
	}
	service.WithNumistaKeys(func() int { return 2 })
	if got := service.currencyDailyRequests(); got != 100 {
		t.Fatalf("two keys: %d a day", got)
	}
	// As many a key as the admin set.
	service.WithDailyShare(func() int { return 200 })
	if got := service.currencyDailyRequests(); got != 400 {
		t.Fatalf("200 a key, two keys: %d a day", got)
	}
}

// A search of many pages: asked page after page within the day's share,
// taken up the next day where it stopped; and the day's count is kept, so a
// restart gives no new share.
func TestCoinCatalogue_OtherCurrenciesPageByPageAndAfterARestart(t *testing.T) {
	page := func(from, count int) string {
		types := []string{}
		for id := from; id < from+50 && id < count+1000; id++ {
			types = append(types, fmt.Sprintf(`{"id": %d, "title": "1 Dollar - Elizabeth II (Kangaroo %d; silver)", "issuer": {"code": "australie"}, "min_year": 2000, "max_year": 2000}`, id, id))
		}
		return fmt.Sprintf(`{"count": %d, "types": [%s]}`, count, strings.Join(types, ","))
	}
	client := &currencyNumista{issuers: map[string]int{}, pages: map[string][]string{
		"australie|1 dollar": {page(1000, 120), page(1050, 120), page(1100, 120)},
	}}
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	service := newCurrencyCatalogue(t, client, now)
	service.now = func() time.Time { return now }
	// Every other search already kept: only Australia's dollars are asked.
	for _, catalogue := range currencyCatalogues {
		for _, search := range catalogue.searches(now.Year()) {
			if catalogue.issuer == "australie" && search.query == "1 dollar" {
				continue
			}
			key, _ := catalogue.searchKey(search, now.Year())
			if err := service.numista.cache.store.Save(&models.NumistaCacheEntry{Key: key + ":1", Payload: `{"count": 0, "types": []}`, FetchedAt: now}); err != nil {
				t.Fatal(err)
			}
		}
	}
	service.currencyDailyLimit = 2

	service.Catalogue(context.Background())
	service.currencyLoads.Wait()
	if client.inReading != 2 || service.currencySpent(now.Format("2006-01-02")) != 2 {
		t.Fatalf("first day: %d requests, %d kept", client.inReading, service.currencySpent(now.Format("2006-01-02")))
	}
	if _, kept, fresh := service.keptSearch(currencyCatalogueOf(t, "AUD"), currencySearch{query: "1 dollar"}, now.Year()); !kept || fresh {
		t.Fatalf("a search stopped half way: kept %v, fresh %v", kept, fresh)
	}

	// A restart the same day: the share is spent.
	restarted := NewCoinReleasesService(nil).WithNumista(service.numista).WithCurrencies()
	restarted.now = service.now
	restarted.currencyDailyLimit = 2
	restarted.Catalogue(context.Background())
	restarted.currencyLoads.Wait()
	if client.inReading != 2 {
		t.Fatalf("after a restart: %d requests", client.inReading)
	}

	// The next day: the last page only.
	now = now.Add(24 * time.Hour)
	restarted.catalogueLoadedAt = time.Time{}
	restarted.Catalogue(context.Background())
	restarted.currencyLoads.Wait()
	if client.inReading != 3 {
		t.Fatalf("next day: %d requests", client.inReading)
	}
	if _, kept, fresh := restarted.keptSearch(currencyCatalogueOf(t, "AUD"), currencySearch{query: "1 dollar"}, now.Year()); !kept || !fresh {
		t.Fatalf("the search taken up: kept %v, fresh %v", kept, fresh)
	}
}
