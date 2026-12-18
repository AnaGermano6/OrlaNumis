package services

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

func canadianMintSitemap(paths ...string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><urlset>`)
	for _, page := range paths {
		b.WriteString("<url><loc>" + royalCanadianMintURL + page + "</loc></url>")
	}
	b.WriteString("</urlset>")
	return []byte(b.String())
}

func canadianMintPage(photos ...string) []byte {
	var b strings.Builder
	for _, photo := range photos {
		b.WriteString(`<img alt="" data-src="` + photo + `?hash=639231820650000000" src="` + photo + `?width=40&amp;quality=10">`)
	}
	return []byte(b.String())
}

func TestRoyalCanadianMintCoinOf(t *testing.T) {
	cases := []struct {
		path   string
		ok     bool
		year   int
		value  float64
		colour bool
	}{
		{"/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-non-colourized-special-wrap-roll", true, 2026, 2, false},
		{"/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-colourized-special-wrap-roll", true, 2026, 2, true},
		{"/en/shop/coins/2025/2025-1-150th-anniversary-of-the-supreme-court-of-canada-uncoloured-special-wrap-roll", true, 2025, 1, false},
		{"/en/shop/coins/2025/2025-1-150th-anniversary-of-the-supreme-court-of-canada-coloured-special-wrap-roll", true, 2025, 1, true},
		{"/en/shop/coins/2026/2026-1-fifa-world-cup-2026tm-non-colourized-special-wrap-roll", true, 2026, 1, false},
		// A box of rolls, the year's collection, a coin not put into circulation, a silver coin, the French shop.
		{"/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-special-wrap-roll-box-set-pack-254328", false, 0, 0, false},
		{"/en/shop/coins/2026/the-2026-special-wrap-roll-commemorative-collection-prod-256795", false, 0, 0, false},
		{"/en/shop/coins/2026/lucky-loonie-collector-s-edition-non-circulation-1-special-wrap-roll", false, 0, 0, false},
		{"/en/shop/coins/2026/100th-anniversary-of-the-royal-canadian-legion-fine-silver-proof-dollar-2026", false, 0, 0, false},
		{"/fr/boutique/pieces/2026/2026-2-legion-royale-canadienne-rouleau-emballage-special", false, 0, 0, false},
	}
	for _, c := range cases {
		coin, ok := royalCanadianMintCoinOf(c.path)
		if ok != c.ok || coin.Year != c.year || coin.Value != c.value || coin.Colour != c.colour {
			t.Errorf("%s = %+v, %v", c.path, coin, ok)
		}
	}
}

func TestParseRoyalCanadianMintReverse(t *testing.T) {
	folder := "/globalassets/products/2026/l8/legion-cccp/254429-uncolour-swr/"
	page := canadianMintPage(folder+"254429_hero-en_1200.png", folder+"254429_obvcoin_1200.png", folder+"254429_revcoin_1200.png")
	if got := ParseRoyalCanadianMintReverse(page); got != royalCanadianMintURL+folder+"254429_revcoin_1200.png" {
		t.Fatalf("reverse = %q", got)
	}
	// Not a turned view, a glowing one, nor the artist's drawing.
	other := "/globalassets/products/2026/l8/cn-tower/254408/"
	page = canadianMintPage(other+"254408_rev-right_1200.png", other+"254408_revglow_1200.png", other+"254408_rev_artist.png", other+"254408_rev_1200.png")
	if got := ParseRoyalCanadianMintReverse(page); got != royalCanadianMintURL+other+"254408_rev_1200.png" {
		t.Fatalf("reverse = %q", got)
	}
	if got := ParseRoyalCanadianMintReverse(canadianMintPage(folder + "254429_hero-en_1200.png")); got != "" {
		t.Fatalf("no reverse = %q", got)
	}
}

// Canada's releases take the photo of their roll: the version without
// colour, or the coloured one when their title says so; never the other.
func TestWithMintShopPhotos_Canada(t *testing.T) {
	coin := func(page string) mintShopCoin {
		coin, ok := royalCanadianMintCoinOf(page)
		if !ok {
			t.Fatalf("not a coin: %s", page)
		}
		coin.Reverse = royalCanadianMintURL + "/globalassets/products/" + strings.TrimPrefix(page, "/en/shop/coins/") + ".png"
		return coin
	}
	coins := []mintShopCoin{
		coin("/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-non-colourized-special-wrap-roll"),
		coin("/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-colourized-special-wrap-roll"),
		coin("/en/shop/coins/2025/2025-2-honouring-canadas-unknown-soldier-non-colourized-special-wrap-roll"),
		coin("/en/shop/coins/2026/2026-1-fifa-world-cup-2026tm-non-colourized-special-wrap-roll"),
		coin("/en/shop/coins/2026/2026-2-50th-anniversary-of-the-cn-tower-non-colourized-special-wrap-roll"),
	}
	release := func(title string, value float64, year int) CoinRelease {
		return CoinRelease{Country: "CA", Title: title, FaceValue: value, From: fmt.Sprintf("%d-01", year), ImageURL: "numista"}
	}
	releases := withMintShopPhotos([]CoinRelease{
		release("Royal Canadian Legion", 2, 2026),
		release("Royal Canadian Legion; Colourized", 2, 2026),
		release("Tomb of the Unknown Soldier", 2, 2025),
		release("FIFA World Cup 2026", 1, 2026),
		// Its coloured roll is not sold: not the one without colour.
		release("CN Tower; colourized", 2, 2026),
		// Another value.
		release("FIFA World Cup 2026", 2, 2026),
	}, "CA", coins, royalCanadianMintThumbnail)
	want := []string{
		"2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-non-colourized-special-wrap-roll",
		"2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-colourized-special-wrap-roll",
		"2025/2025-2-honouring-canadas-unknown-soldier-non-colourized-special-wrap-roll",
		"2026/2026-1-fifa-world-cup-2026tm-non-colourized-special-wrap-roll",
		"",
		"",
	}
	for i, release := range releases {
		photo := "numista"
		if want[i] != "" {
			photo = royalCanadianMintURL + "/globalassets/products/" + want[i] + ".png" + royalCanadianMintThumbnail
		}
		if release.ImageURL != photo {
			t.Errorf("%s (%g) = %q, want %q", release.Title, release.FaceValue, release.ImageURL, photo)
		}
	}
}

func bankOfRussiaList(numbers ...string) []byte {
	var b strings.Builder
	for _, number := range numbers {
		b.WriteString(`<div class="coins-tile_item col-md-3"><a href="ShowCoins/?cat_num=` + number + `"><img src="/legacy/PhotoStore/img/` + number + `r.jpg" alt="` + number + `"></a></div>`)
	}
	return []byte(b.String())
}

func bankOfRussiaPage(number, title, value, reverse string) []byte {
	return []byte(fmt.Sprintf(`<h1><span class="referenceable">%s</span> </h1>
<div class="commemor-coin_images row"><a href="/dzi/?tilesources=%[2]s"><img src="/legacy/PhotoStore/img/%[2]s.jpg"></a><a href="/dzi/?tilesources=%[2]sr"><img src="/legacy/PhotoStore/img/%[2]sr.jpg"></a></div>
<div class="commemor-coin_info_characteristic"> <div class="characteristic_denomenation col-md-9">Номинал</div> <div class="characteristic_value col-md-5 offset-md-1">%s</div> </div>
<h2>Реверс</h2> <p>%s</p>`, title, number, value, reverse))
}

func TestParseBankOfRussia(t *testing.T) {
	if numbers := ParseBankOfRussiaList(bankOfRussiaList("5015-0078", "5715-0004", "5015-0078", "5111-0178-26")); strings.Join(numbers, " ") != "5015-0078 5715-0004 5111-0178-26" {
		t.Fatalf("numbers = %v", numbers)
	}
	coloured := ParseBankOfRussiaCoin(bankOfRussiaPage("5015-0078", "Фиксики", "25 рублей", "выполненное в цвете изображение героев мультсериала «Фиксики»"), "5015-0078")
	if coloured.Title != "Фиксики" || coloured.Value != 25 || !coloured.Colour || coloured.Reverse != bankOfRussiaURL+BankOfRussiaImagePath+"5015-0078r.jpg" {
		t.Fatalf("coloured = %+v", coloured)
	}
	plain := ParseBankOfRussiaCoin(bankOfRussiaPage("5715-0004", "Фиксики", "25 рублей", "рельефное изображение героев мультсериала «Фиксики»"), "5715-0004")
	if plain.Colour || plain.Value != 25 || plain.Reverse != bankOfRussiaURL+BankOfRussiaImagePath+"5715-0004r.jpg" {
		t.Fatalf("plain = %+v", plain)
	}
	if big := ParseBankOfRussiaCoin(bankOfRussiaPage("5221-0036", "Золото", "1 000 рублей", ""), "5221-0036"); big.Value != 1000 {
		t.Fatalf("value = %g", big.Value)
	}
	if none := ParseBankOfRussiaCoin([]byte(`<h1>Барнаул</h1>`), "5714-0108"); none.Reverse != "" || none.Title != "Барнаул" {
		t.Fatalf("without a photo = %+v", none)
	}
}

// Russia's releases take the photo of the coin of the number Numista gives
// them in the Bank of Russia's catalogue; else of the only coin of their
// year and value whose name their reverse reads, without colour.
func TestWithBankOfRussiaPhotos(t *testing.T) {
	photo := func(number string) string { return bankOfRussiaURL + BankOfRussiaImagePath + number + "r.jpg" }
	coins := []mintShopCoin{
		{Number: "5714-0108", Title: "Барнаул", Year: 2026, Value: 10, Reverse: photo("5714-0108")},
		{Number: "5714-0109", Title: "Каменск-Уральский", Year: 2026, Value: 10, Reverse: photo("5714-0109")},
		{Number: "5015-0084", Title: "Золотая антилопа", Year: 2026, Value: 25, Colour: true, Reverse: photo("5015-0084")},
		{Number: "5715-0005", Title: "Золотая антилопа", Year: 2026, Value: 25, Reverse: photo("5715-0005")},
		{Number: "5015-0079", Title: "Динамо", Year: 2026, Value: 25, Colour: true, Reverse: photo("5015-0079")},
		{Number: "5015-0080", Title: "ЦСКА", Year: 2026, Value: 25, Colour: true, Reverse: photo("5015-0080")},
		{Number: "5015-0081", Title: "Город", Year: 2026, Value: 10, Reverse: photo("5015-0081")},
		{Number: "5015-0082", Title: "Город", Year: 2026, Value: 10, Reverse: photo("5015-0082")},
	}
	facts := map[int]NumistaTypeFacts{
		1: {References: []models.NumistaCatalogReference{{Catalogue: "Y", Number: "2129"}, {Catalogue: "CBR", Number: "5714-0108"}}, ReverseLettering: "БАРНАУЛ\nГОРОДА ТРУДОВОЙ ДОБЛЕСТИ"},
		2: {ReverseLettering: "ЗОЛОТАЯ АНТИЛОПА"},
		3: {ReverseLettering: "ДИНАМО"},
		// A number the bank does not list: its lettering.
		4: {References: []models.NumistaCatalogReference{{Catalogue: "CBR", Number: "5714-0199"}}, ReverseLettering: "КАМЕНСК-УРАЛЬСКИЙ"},
		5: {ReverseLettering: "ГОРОД"},
	}
	lookup := func(id int) (NumistaTypeFacts, bool) {
		fact, ok := facts[id]
		return fact, ok
	}
	release := func(title string, value float64, ids ...int) CoinRelease {
		keys := []string{}
		for _, id := range ids {
			keys = append(keys, numistaReleaseKey(id))
		}
		return CoinRelease{Country: "RU", Title: title, FaceValue: value, From: "2026-01", ImageURL: "numista", Keys: keys}
	}
	releases := withBankOfRussiaPhotos([]CoinRelease{
		release("Barnaul", 10, 1),
		release("Golden Antelope", 25, 2),
		// Only its coloured version is listed.
		release("Dynamo", 25, 3),
		release("Kamensk-Uralsky", 10, 4),
		// Two coins of that name: neither.
		release("City", 10, 5),
		// Not described.
		release("Unknown", 10, 9),
	}, coins, lookup)
	want := []string{photo("5714-0108"), photo("5715-0005"), "numista", photo("5714-0109"), "numista", "numista"}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s = %q, want %q", release.Title, release.ImageURL, want[i])
		}
	}
	other := withBankOfRussiaPhotos([]CoinRelease{{Country: "CA", Title: "Barnaul", FaceValue: 10, From: "2026-01", ImageURL: "numista", Keys: []string{numistaReleaseKey(1)}}}, coins, lookup)
	if other[0].ImageURL != "numista" {
		t.Fatalf("another country = %q", other[0].ImageURL)
	}
}

// The Bank of Russia's coins are read in the background: the lists of base
// metal of this year and the last, each coin's page once, kept a week.
func TestBankOfRussiaPhotoService_ReadsInTheBackground(t *testing.T) {
	client := &fakeRoyalMintClient{pages: map[string][]byte{
		fmt.Sprintf(bankOfRussiaListPath, 2025):        bankOfRussiaList("5715-0004"),
		fmt.Sprintf(bankOfRussiaListPath, 2026):        bankOfRussiaList("5714-0108", "5715-0004", "5714-0109"),
		fmt.Sprintf(bankOfRussiaCoinPath, "5715-0004"): bankOfRussiaPage("5715-0004", "Фиксики", "25 рублей", "рельефное изображение"),
		fmt.Sprintf(bankOfRussiaCoinPath, "5714-0108"): bankOfRussiaPage("5714-0108", "Барнаул", "10 рублей", "рельефное изображение"),
		// Its page has no photo of the reverse.
		fmt.Sprintf(bankOfRussiaCoinPath, "5714-0109"): []byte(`<h1>Каменск-Уральский</h1>`),
	}}
	cache := newTestRoyalMintCache(t)
	service := NewBankOfRussiaPhotoService(client, cache)
	service.now = func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	coins, version := service.Coins()
	got := []string{}
	for _, coin := range coins {
		got = append(got, fmt.Sprintf("%s %d %g %s", coin.Number, coin.Year, coin.Value, coin.Title))
	}
	if version != 1 || strings.Join(got, ", ") != "5715-0004 2025 25 Фиксики, 5714-0108 2026 10 Барнаул" {
		t.Fatalf("coins = %v, version %d", got, version)
	}
	if len(client.asked) != 5 {
		t.Fatalf("asked = %v", client.asked)
	}
	again := NewBankOfRussiaPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{}}, cache)
	again.now = service.now
	again.Coins()
	again.loads.Wait()
	if coins, _ := again.Coins(); len(coins) != 2 {
		t.Fatalf("from the cache = %+v", coins)
	}
}

// The Royal Canadian Mint's coins are read in the background: its sitemap,
// each roll's page of this year and the last once.
func TestRoyalCanadianMintPhotoService_ReadsInTheBackground(t *testing.T) {
	legion := "/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-non-colourized-special-wrap-roll"
	old := "/en/shop/coins/2024/2024-2-old-non-colourized-special-wrap-roll"
	folder := "/globalassets/products/2026/l8/legion-cccp/254429-uncolour-swr/"
	client := &fakeRoyalMintClient{pages: map[string][]byte{
		royalCanadianMintSitemapPath: canadianMintSitemap("/en", legion, old, "/en/shop/coins/2026/100th-anniversary-of-the-royal-canadian-legion-pure-gold-coin-2026"),
		legion:                       canadianMintPage(folder+"254429_hero-en_1200.png", folder+"254429_revcoin_1200.png"),
	}}
	service := NewRoyalCanadianMintPhotoService(client, newTestRoyalMintCache(t))
	service.now = func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	coins, _ := service.Coins()
	if len(coins) != 1 || coins[0].Path != legion || coins[0].Reverse != royalCanadianMintURL+folder+"254429_revcoin_1200.png" || coins[0].Value != 2 {
		t.Fatalf("coins = %+v", coins)
	}
	if strings.Join(client.asked, " ") != royalCanadianMintSitemapPath+" "+legion {
		t.Fatalf("asked = %v", client.asked)
	}
}

// The new releases show Russia's coins with the Bank of Russia's photos and
// Canada's with the Royal Canadian Mint's, once read.
func TestCoinReleases_RussiaAndCanadaPhotosFromTheirMints(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"russie|2026": `{"count": 2, "types": [
			{"id": 577306, "title": "10 Roubles (Barnaul)", "issuer": {"code": "russie"}, "min_year": 2026, "max_year": 2026},
			{"id": 606481, "title": "25 Roubles (Golden Antelope)", "issuer": {"code": "russie"}, "min_year": 2026, "max_year": 2026}
		]}`,
		"canada|2026": `{"count": 1, "types": [
			{"id": 600765, "title": "2 Dollars ‐ Charles III (Royal Canadian Legion)", "issuer": {"code": "canada"}, "min_year": 2026, "max_year": 2026}
		]}`,
	}, details: map[int]string{
		577306: `{"id": 577306, "title": "10 Roubles (Barnaul)", "category": "coin", "issuer": {"code": "russie", "name": "Russia"}, "min_year": 2026, "max_year": 2026, "type": "Circulating commemorative coins",
			"reverse": {"lettering": "БАРНАУЛ\nГОРОДА ТРУДОВОЙ ДОБЛЕСТИ"}, "references": [{"catalogue": {"id": 203, "code": "CBR"}, "number": "5714-0108"}]}`,
		606481: `{"id": 606481, "title": "25 Roubles (Golden Antelope)", "category": "coin", "issuer": {"code": "russie", "name": "Russia"}, "min_year": 2026, "max_year": 2026, "type": "Circulating commemorative coins",
			"reverse": {"lettering": "ЗОЛОТАЯ АНТИЛОПА"}}`,
		600765: `{"id": 600765, "title": "2 Dollars ‐ Charles III (Royal Canadian Legion)", "category": "coin", "issuer": {"code": "canada", "name": "Canada"}, "min_year": 2026, "max_year": 2026, "type": "Circulating commemorative coins"}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	russia := NewBankOfRussiaPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{
		fmt.Sprintf(bankOfRussiaListPath, 2025):        bankOfRussiaList(),
		fmt.Sprintf(bankOfRussiaListPath, 2026):        bankOfRussiaList("5714-0108", "5015-0084", "5715-0005"),
		fmt.Sprintf(bankOfRussiaCoinPath, "5714-0108"): bankOfRussiaPage("5714-0108", "Барнаул", "10 рублей", "рельефное изображение"),
		fmt.Sprintf(bankOfRussiaCoinPath, "5015-0084"): bankOfRussiaPage("5015-0084", "Золотая антилопа", "25 рублей", "выполненное в цвете изображение"),
		fmt.Sprintf(bankOfRussiaCoinPath, "5715-0005"): bankOfRussiaPage("5715-0005", "Золотая антилопа", "25 рублей", "рельефное изображение"),
	}}, newTestRoyalMintCache(t))
	russia.now = service.now
	legion := "/en/shop/coins/2026/2026-2-100th-anniversary-of-the-royal-canadian-legion-non-colourized-special-wrap-roll"
	folder := "/globalassets/products/2026/l8/legion-cccp/254429-uncolour-swr/"
	canada := NewRoyalCanadianMintPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{
		royalCanadianMintSitemapPath: canadianMintSitemap(legion),
		legion:                       canadianMintPage(folder + "254429_revcoin_1200.png"),
	}}, newTestRoyalMintCache(t))
	canada.now = service.now
	service.WithReleasePhotos(russia, canada)

	service.Releases(context.Background())
	service.currencyLoads.Wait()
	russia.loads.Wait()
	canada.loads.Wait()
	groups := service.Releases(context.Background())
	if len(groups) != 3 {
		t.Fatalf("groups = %+v", groups)
	}
	got := map[string]string{}
	for _, release := range groups[2].Releases {
		got[release.Country+" "+release.Title] = release.ImageURL
	}
	want := map[string]string{
		"RU Barnaul":               bankOfRussiaURL + BankOfRussiaImagePath + "5714-0108r.jpg",
		"RU Golden Antelope":       bankOfRussiaURL + BankOfRussiaImagePath + "5715-0005r.jpg",
		"CA Royal Canadian Legion": royalCanadianMintURL + folder + "254429_revcoin_1200.png" + royalCanadianMintThumbnail,
	}
	for key, photo := range want {
		if got[key] != photo {
			t.Errorf("%s = %q, want %q (releases %v)", key, got[key], photo, got)
		}
	}
}
