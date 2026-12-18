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

type fakeRoyalMintClient struct {
	mu    sync.Mutex
	pages map[string][]byte
	asked []string
}

func (f *fakeRoyalMintClient) Page(_ context.Context, path string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, path)
	if page, ok := f.pages[path]; ok {
		return page, nil
	}
	return nil, errors.New("no such page")
}

func newTestRoyalMintCache(t *testing.T) *NumistaResponseCache {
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
	return NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)
}

// royalMintSitemap is a batch of the sitemap listing the paths, each twice
// (as the Royal Mint's does).
func royalMintSitemap(paths ...string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, page := range paths {
		for range 2 {
			fmt.Fprintf(&b, "<url><loc>https://www.royalmint.com%s</loc><lastmod>2026-12-16T04:01:55+00:00</lastmod></url>", strings.ReplaceAll(page, "&", "&amp;"))
		}
	}
	b.WriteString("</urlset>")
	return []byte(b.String())
}

// royalMintPage is a coin's page: its main photo (the pack), and the photos
// the page shows, some of another folder (other products).
func royalMintPage(folder, main string, photos ...string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<html><head><meta property="og:image" content="%s%s" /></head><body>`, folder, main)
	for _, photo := range photos {
		fmt.Fprintf(&b, `<img src="%s?width=400" /><script>{&quot;images&quot;:[&quot;%s&quot;]}</script>`, photo, photo)
	}
	b.WriteString("</body></html>")
	return []byte(b.String())
}

func TestRoyalMintCoinOf(t *testing.T) {
	for _, c := range []struct {
		path   string
		year   int
		value  float64
		colour bool
	}{
		{"/shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/sauron-2026-50p-brilliant-uncirculated-coin/", 2026, 0.5, false},
		{"/shop/limited-editions/monopoly/monopoly-2025-fifty-pence-brilliant-uncirculated-colour-coin/", 2025, 0.5, true},
		{"/shop/limited-editions/hms-belfast/hms-belfast-2025-uk-2-pound-brilliant-uncirculated-coin/", 2025, 2, false},
		{"/shop/limited-editions/200-years-of-the-modern-railway/200-years-of-the-modern-railway-2025-brilliant-uncirculated-coin/", 2025, 0, false},
		{"/shop/limited-editions/the-angel/the-angel-2026-5-pound-brilliant-uncirculated-coin/", 2026, 5, false},
		{"/collect/archive/2025-uk-coins/the-flying-car-2025-50p-brilliant-uncirculated-coin/", 2025, 0.5, false},
		{"/shop/commemorative/childhood-characters/the-snowman/the-snowman-2026-50p-brilliant-uncirculated-coin/", 2026, 0.5, false},
		// Not the coin of base metal on its own, or not a coin of the shop's.
		{"/shop/limited-editions/cluedo/cluedo-2026-50p-gold-proof-coin/", 0, 0, false},
		{"/shop/limited-editions/winnie-the-pooh/collection/100-years-of-winnie-the-pooh-2026-50p-brilliant-uncirculated-three-coin-collection/", 0, 0, false},
		{"/shop/limited-editions/stories-of-the-second-world-war/stories-of-the-second-world-war-2025-50p-brilliant-uncirculated-coin-cover/", 0, 0, false},
		{"/shop/commemorative/childhood-characters/the-snowman/the-snowman-2026-50p-brilliant-uncirculated-colour-coin-signed/", 0, 0, false},
		{"/shop/limited-editions/star-trek/collection/60-years-of-star-trek-2026-50p-brilliant-uncirculated-two-coin-set/", 0, 0, false},
		{"/annual-sets/2026/the-2026-united-kingdom-brilliant-uncirculated-annual-coin-set/", 0, 0, false},
		{"/shop/limited-editions/red-arrows/The-Red-Arrows-Coin-Set/", 0, 0, false},
	} {
		coin, ok := royalMintCoinOf(c.path)
		if ok != (c.year != 0) || ok && (coin.Year != c.year || coin.Value != c.value || coin.Colour != c.colour || coin.Path != c.path) {
			t.Errorf("%s = %+v, %v", c.path, coin, ok)
		}
	}
	coin, _ := royalMintCoinOf("/shop/limited-editions/200-years-of-zsl/200-years-of-zsl-2026-brilliant-uncirculated-coin/")
	if words := strings.Join(coin.Words, " "); words != "shop limited editions 200 years of zsl brilliant uncirculated coin" {
		t.Errorf("words = %q", words)
	}
}

func TestParseRoyalMintSitemap(t *testing.T) {
	body := royalMintSitemap("/shop/a/", "/shop/b/?x=1&y=2")
	body = append(body, []byte("<url><loc>https://elsewhere.example/shop/c/</loc></url>")...)
	if paths := ParseRoyalMintSitemap(body); strings.Join(paths, " ") != "/shop/a/ /shop/b/?x=1&y=2" {
		t.Fatalf("paths = %v", paths)
	}
}

func TestParseRoyalMintReverse(t *testing.T) {
	folder := "/globalassets/_ecommerce/commemorative/launches/2026-launches/snowman/product-images/"
	page := royalMintPage(folder, "uk26smbu--the-snowman-2026-uk-50p-brilliant-uncirculated-coin-greetings-card-front.jpg",
		folder+"uk26smbu--the-snowman-2026-uk-50p-brilliant-uncirculated-coin-greetings-card-front.jpg",
		folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-obverse.jpg",
		folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-with-edge-and-shadow.jpg",
		folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-with-edge.jpg",
		folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-obverse.jpg",
		folder+"uk26smbc---the-snowman-2026-uk-50p-brilliant-uncirculated-colour-coin-reverse-with-edge.jpg",
		folder+"uk26smgp-the-snowman-2026-uk-50p-gold-proof-coin-reverse.jpg",
		"/globalassets/_ecommerce/commemorative/launches/2026-launches/wicked/product-images/uk26wkbu-wicked-2026-uk-50p-brilliant-uncirculated-coin-reverse.jpg",
	)
	if got := ParseRoyalMintReverse(page, false); got != royalMintURL+folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-with-edge.jpg" {
		t.Errorf("reverse = %q", got)
	}
	if got := ParseRoyalMintReverse(page, true); got != royalMintURL+folder+"uk26smbc---the-snowman-2026-uk-50p-brilliant-uncirculated-colour-coin-reverse-with-edge.jpg" {
		t.Errorf("coloured reverse = %q", got)
	}
	// No photo of the reverse alone, or no main photo: none.
	if got := ParseRoyalMintReverse(royalMintPage(folder, "pack-front.jpg", folder+"pack-front.jpg", folder+"coin-obverse.jpg"), false); got != "" {
		t.Errorf("without a reverse = %q", got)
	}
	if got := ParseRoyalMintReverse([]byte(`<img src="`+folder+`coin-reverse.jpg">`), false); got != "" {
		t.Errorf("without a main photo = %q", got)
	}
}

// The coin's own photos, its main one and then its gallery, show its design
// first, whatever their names say.
func TestParseRoyalMintReverse_TheShopsGallery(t *testing.T) {
	folder := "/globalassets/_ecommerce/commemorative/launches/2026-launches/zsl/product-images/"
	gallery := func(main string, pictures ...string) []byte {
		quoted := []string{}
		for _, picture := range pictures {
			quoted = append(quoted, "&quot;"+folder+picture+"&quot;")
		}
		return []byte(`<html><head><meta property="og:image" content="` + folder + `pack-front.jpg" /></head><body><div data-settings="{&quot;productDefaultPicture&quot;:&quot;` +
			folder + main + `&quot;,&quot;productPictures&quot;:[` + strings.Join(quoted, ",") + `]}"></div>` +
			`<img src="` + folder + `pack-front.jpg"><img src="` + folder + `coin-reverse-edge.jpg"></body></html>`)
	}
	// Its reverse named obverse, and its obverse reverse: the first of one side.
	if got := ParseRoyalMintReverse(gallery("uk26zsbu-pack-front.jpg", "uk26zsbu-pack-front.jpg", "uk26zsbu-coin-obverse-edge.jpg", "uk26zsbu-coin-reverse-edge.jpg", "uk26zsbu-pack-open.jpg"), false); got != royalMintURL+folder+"uk26zsbu-coin-obverse-edge.jpg" {
		t.Errorf("the gallery's first side = %q", got)
	}
	// The main photo the reverse, the gallery the obverse.
	if got := ParseRoyalMintReverse(gallery("uk26smbc-colour-coin-reverse-with-edge.jpg", "uk26smbc-colour-coin-obverse-with-edge.jpg"), true); got != royalMintURL+folder+"uk26smbc-colour-coin-reverse-with-edge.jpg" {
		t.Errorf("the main photo = %q", got)
	}
	// Neither of a side alone: the photos of the main one's folder, by their name.
	if got := ParseRoyalMintReverse(gallery("pack-front.jpg", "pack-open.jpg", "coin-reverse-obverse.jpg"), false); got != royalMintURL+folder+"coin-reverse-edge.jpg" {
		t.Errorf("without a side in the gallery = %q", got)
	}
}

func TestWithRoyalMintPhotos(t *testing.T) {
	coin := func(page string) mintShopCoin {
		coin, ok := royalMintCoinOf(page)
		if !ok {
			t.Fatalf("not a coin: %s", page)
		}
		coin.Reverse = "https://www.royalmint.com/globalassets/" + strings.Trim(page, "/") + "-reverse.jpg"
		return coin
	}
	coins := []mintShopCoin{
		coin("/shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/sauron-2026-50p-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/sauron-2026-50p-brilliant-uncirculated-colour-coin/"),
		coin("/shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/frodo-and-samwise-2026-50p-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/the-lord-of-the-rings/the-one-ring/the-lord-of-the-rings-2026-50p-brilliant-uncirculated-coin/"),
		// Its coloured version's page is not named alike.
		coin("/shop/limited-editions/game-of-thrones/game-of-throne-ice-2026-50p-brilliant-uncirculated-colour-coin/"),
		coin("/shop/limited-editions/game-of-thrones/game-of-thrones-ice-2026-50p-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/200-years-of-zsl/200-years-of-zsl-2026-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/stories-of-the-second-world-war/stories-of-the-second-world-war-2025-50p-brilliant-uncirculated-coin/"),
		coin("/shop/commemorative/childhood-characters/the-snowman/the-snowman-2025-50p-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/the-angel/the-angel-2026-5-pound-brilliant-uncirculated-coin/"),
		coin("/shop/limited-editions/zog/zog-2025-50p-brilliant-uncirculated-colour-coin/"),
	}
	release := func(country, title string, value float64, year int) CoinRelease {
		return CoinRelease{Country: country, Title: title, FaceValue: value, From: fmt.Sprintf("%d-01", year), ImageURL: "numista"}
	}
	releases := withMintShopPhotos([]CoinRelease{
		release("GB", "Lord of the Rings - Sauron", 0.5, 2026),
		release("GB", "Lord of the Rings - Frodo Baggins & Samwise Gamgee", 0.5, 2026),
		release("GB", "Lord of the Rings - The One Ring", 0.5, 2026),
		release("GB", "Game of Thrones - Ice", 0.5, 2026),
		release("GB", "200 years of Zoological Society of London", 2, 2026),
		release("GB", "Stories of the Second World War", 0.5, 2025),
		// Half its words name the same page as the coin above, which names it all: not its photo.
		release("GB", "End of World War II", 0.5, 2025),
		// The Snowman of 2025, not of 2026; an angel of another value; a coin the shop does not sell.
		release("GB", "The Snowman", 0.5, 2026),
		release("GB", "The Angel", 0.5, 2026),
		release("GB", "The King's Trust", 0.5, 2026),
		// Only its coloured version.
		release("GB", "Zog", 0.5, 2025),
		release("CA", "Zog", 0.5, 2025),
	}, "GB", coins, royalMintThumbnail)
	got := map[string]string{}
	for _, release := range releases {
		got[release.Country+" "+release.Title] = strings.TrimSuffix(strings.TrimPrefix(release.ImageURL, "https://www.royalmint.com/globalassets/"), "-reverse.jpg?width=400")
	}
	want := map[string]string{
		"GB Lord of the Rings - Sauron":                         "shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/sauron-2026-50p-brilliant-uncirculated-coin",
		"GB Lord of the Rings - Frodo Baggins & Samwise Gamgee": "shop/limited-editions/the-lord-of-the-rings/the-fellowship-of-the-ring/frodo-and-samwise-2026-50p-brilliant-uncirculated-coin",
		"GB Lord of the Rings - The One Ring":                   "shop/limited-editions/the-lord-of-the-rings/the-one-ring/the-lord-of-the-rings-2026-50p-brilliant-uncirculated-coin",
		"GB Game of Thrones - Ice":                              "shop/limited-editions/game-of-thrones/game-of-thrones-ice-2026-50p-brilliant-uncirculated-coin",
		"GB 200 years of Zoological Society of London":          "shop/limited-editions/200-years-of-zsl/200-years-of-zsl-2026-brilliant-uncirculated-coin",
		"GB Stories of the Second World War":                    "shop/limited-editions/stories-of-the-second-world-war/stories-of-the-second-world-war-2025-50p-brilliant-uncirculated-coin",
		"GB End of World War II":                                "numista",
		"GB The Snowman":                                        "numista",
		"GB The Angel":                                          "numista",
		"GB The King's Trust":                                   "numista",
		"GB Zog":                                                "shop/limited-editions/zog/zog-2025-50p-brilliant-uncirculated-colour-coin",
		"CA Zog":                                                "numista",
	}
	for key, photo := range want {
		if got[key] != photo {
			t.Errorf("%s = %q, want %q", key, got[key], photo)
		}
	}
}

// The coins are read in the background: the sitemap's batches until the
// shop's end, each coin's page once; kept a week, so that a restart does not
// read the shop again.
func TestRoyalMintPhotoService_ReadsInTheBackground(t *testing.T) {
	folder := "/globalassets/_ecommerce/commemorative/launches/2026-launches/hms-beagle/product-images/"
	beagle := "/shop/limited-editions/hms-beagle/hms-beagle-2026-brilliant-uncirculated-coin/"
	client := &fakeRoyalMintClient{pages: map[string][]byte{
		fmt.Sprintf(royalMintSitemapPath, 0): royalMintSitemap("/annual-sets/2026/", "/collect/archive/2024-uk-coins/old-2024-50p-brilliant-uncirculated-coin/"),
		fmt.Sprintf(royalMintSitemapPath, 1): royalMintSitemap("/shop/limited-editions/hms-beagle/", beagle, "/shop/limited-editions/hms-beagle/hms-beagle-2026-uk-2-gold-proof-coin/"),
		fmt.Sprintf(royalMintSitemapPath, 2): royalMintSitemap("/sovereign/all/", "/shop/limited-editions/late/late-2026-50p-brilliant-uncirculated-coin/"),
		beagle:                               royalMintPage(folder, "uk26hbbu-pack-front.jpg", folder+"uk26hbbu-pack-front.jpg", folder+"uk26hbbu-hms-beagle-2026-uk-2-brilliant-uncirculated-coin-reverse-edge.jpg"),
	}}
	cache := newTestRoyalMintCache(t)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	service := NewRoyalMintPhotoService(client, cache)
	service.now = func() time.Time { return now }

	if coins, version := service.Coins(); coins != nil || version != 0 {
		t.Fatalf("before reading = %v, %d", coins, version)
	}
	service.loads.Wait()
	coins, version := service.Coins()
	if version != 1 || len(coins) != 1 || coins[0].Path != beagle || coins[0].Reverse != royalMintURL+folder+"uk26hbbu-hms-beagle-2026-uk-2-brilliant-uncirculated-coin-reverse-edge.jpg" {
		t.Fatalf("coins = %+v, version %d", coins, version)
	}
	// Batches 0 to 2 (the last past the shop), the coin's page; not the 2024 coin's, nor the gold one's.
	if strings.Join(client.asked, " ") != strings.Join([]string{fmt.Sprintf(royalMintSitemapPath, 0), fmt.Sprintf(royalMintSitemapPath, 1), beagle, fmt.Sprintf(royalMintSitemapPath, 2)}, " ") {
		t.Fatalf("asked = %v", client.asked)
	}

	// Another start reads them from the cache.
	other := &fakeRoyalMintClient{pages: map[string][]byte{}}
	again := NewRoyalMintPhotoService(other, cache)
	again.now = service.now
	again.Coins()
	again.loads.Wait()
	if coins, _ := again.Coins(); len(coins) != 1 || len(other.asked) != 0 {
		t.Fatalf("from the cache = %+v, asked %v", coins, other.asked)
	}

	// The shop cannot be read: nothing, tried again later, not on every call.
	failing := &fakeRoyalMintClient{pages: map[string][]byte{}}
	empty := NewRoyalMintPhotoService(failing, newTestRoyalMintCache(t))
	empty.now = service.now
	empty.Coins()
	empty.loads.Wait()
	empty.Coins()
	empty.loads.Wait()
	if coins, _ := empty.Coins(); coins != nil || len(failing.asked) != 1 {
		t.Fatalf("unreadable = %+v, asked %v", coins, failing.asked)
	}
}

// The new releases show the United Kingdom's coins with the Royal Mint's
// photos once read.
func TestCoinReleases_TheUnitedKingdomsPhotosFromTheRoyalMint(t *testing.T) {
	client := &currencyNumista{issuers: map[string]int{}, bodies: map[string]string{
		"royaume-uni|2026": `{"count": 1, "types": [
			{"id": 611, "title": "50 Pence - Charles III (The Snowman)", "issuer": {"code": "royaume-uni"}, "min_year": 2026, "max_year": 2026,
				"reverse_thumbnail": "https://en.numista.com/catalogue/photos/royaume-uni/611-r-180.jpg"}
		]}`,
	}, details: map[int]string{
		611: `{"id": 611, "title": "50 Pence - Charles III (The Snowman)", "category": "coin", "issuer": {"code": "royaume-uni", "name": "United Kingdom"}, "min_year": 2026, "max_year": 2026, "type": "Non-circulating coins", "composition": {"text": "Copper-nickel"}}`,
	}}
	service := newCurrencyCatalogue(t, client, time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	folder := "/globalassets/_ecommerce/commemorative/launches/2026-launches/snowman/product-images/"
	snowman := "/shop/commemorative/childhood-characters/the-snowman/the-snowman-2026-50p-brilliant-uncirculated-coin/"
	royalMint := NewRoyalMintPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{
		fmt.Sprintf(royalMintSitemapPath, 0): royalMintSitemap(snowman),
		fmt.Sprintf(royalMintSitemapPath, 1): royalMintSitemap(),
		snowman:                              royalMintPage(folder, "card-front.jpg", folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-with-edge.jpg"),
	}}, newTestRoyalMintCache(t))
	royalMint.now = service.now
	service.WithReleasePhotos(royalMint)

	service.Releases(context.Background())
	service.currencyLoads.Wait()
	royalMint.loads.Wait()
	groups := service.Releases(context.Background())
	if len(groups) != 3 || len(groups[2].Releases) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	if image := groups[2].Releases[0].ImageURL; image != royalMintURL+folder+"uk26smbu-the-snowman-2026-uk-50p-brilliant-uncirculated-coin-reverse-with-edge.jpg?width=400" {
		t.Fatalf("image = %q", image)
	}
}
