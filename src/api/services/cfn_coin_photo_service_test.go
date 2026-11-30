package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/briandenicola/ancient-coins-api/models"
)

func TestCfnCoinFromProduct(t *testing.T) {
	for _, c := range []struct {
		name                  string
		ok                    bool
		value                 float64
		year                  int
		metal, variant, title string
	}{
		{"25 euro AG col. with gold 2026 400th St. Peter's Basilica", true, 25, 2026, "silver", "Prata", "400th St. Peter's Basilica"},
		{"2 euro BU 2026 Magisterium of Pope Leo XIV", true, 2, 2026, "common metal", "BNC", "Magisterium of Pope Leo XIV"},
		{"10 euro gold 2026 proof Baptism MMXXVI", true, 10, 2026, "gold", "Ouro Proof", "Baptism MMXXVI"},
		{"5 € bimetallic coin proof 2026 St. Francis of Assisi", true, 5, 2026, "common metal", "Proof", "St. Francis of Assisi"},
		{"10 euro AG/AU 2024 The twelve Apostles: Saint Bartholomew", true, 10, 2024, "silver", "Prata", "The twelve Apostles: Saint Bartholomew"},
		{"25 euro coloured silver coin 2025 proof Holy Year MMXXV", true, 25, 2025, "silver", "Prata Proof", "Holy Year MMXXV"},
		// A design's year stays: the coin's is the first.
		{"200 euro gold coin 2024 Towards the Holy Year 2025", true, 200, 2024, "gold", "Ouro", "Towards the Holy Year 2025"},
		{"200 euro gold coin Holy Year 2025", true, 200, 2025, "gold", "Ouro", "Holy Year"},
		// Sets, cards, volumes and coins whose name says nothing of their design are not coins of their own.
		{"Euro coin set 2026 proof with 50 euro gold coin", false, 0, 0, "", "", ""},
		{"Series of Coin card 2025 with 1 euro coin The Holy Doors", false, 0, 0, "", "", ""},
		{"Stamp&Coin Card 2024 - € 3,20", false, 0, 0, "", "", ""},
		{"10th Numismatic Volume 2024", false, 0, 0, "", "", ""},
		{"20 euro copper coin BU year 2024", false, 0, 0, "", "", ""},
		{"Art and Faith: Saint Peter and the Rooster", false, 0, 0, "", "", ""},
	} {
		coin, ok := cfnCoinFromProduct(cfnProduct{name: c.name, page: "https://www.cfn.va/en/numismatics/1-x.html", photo: "https://www.cfn.va/1-home_default/x.jpg"})
		if ok != c.ok {
			t.Errorf("%q: ok = %v", c.name, ok)
			continue
		}
		if ok && (coin.Value != c.value || coin.Year != c.year || coin.Metal != c.metal || coin.Variant != c.variant || coin.Title != c.title) {
			t.Errorf("%q = %+v", c.name, coin)
		}
	}
	// A topic's €2 and €25 coins are two designs.
	two, _ := cfnCoinFromProduct(cfnProduct{name: "2 euro proof 2025 Holy Year MMXXV", page: "p", photo: "i"})
	twentyFive, _ := cfnCoinFromProduct(cfnProduct{name: "25 euro coloured silver coin 2025 proof Holy Year MMXXV", page: "p", photo: "i"})
	if two.DesignKey == twentyFive.DesignKey || two.Title != twentyFive.Title {
		t.Fatalf("design keys %q and %q", two.DesignKey, twentyFive.DesignKey)
	}
}

// cfnListingHTML is a page of the catalogue as the shop writes it.
func cfnListingHTML(total int, products ...[3]string) string {
	var b strings.Builder
	for _, p := range products {
		fmt.Fprintf(&b, `<div class="ajax_block_product"><article class="product-miniature js-product-miniature" data-id-product="1"> <div class="thumbnail-container"> <div class="product-image"> <a href="%s" class="thumbnail product-thumbnail"> <img class="img-fluid" src = "%s" alt = "%s" data-full-size-image-url = "x" > </a></div> <div class="product-meta"> <h3 class="h3 product-title"><a href="%s">%s</a></h3> <span class="price"> €37.00 </span> </div> </div> </article></div>`, p[0], p[1], p[2], p[0], p[2])
	}
	fmt.Fprintf(&b, `<nav class="pagination" data-total="%d"> Showing 1-12 of %d item(s)</nav>`, total, total)
	return b.String()
}

func TestParseCfnListing(t *testing.T) {
	listing := ParseCfnListing([]byte(cfnListingHTML(71,
		[3]string{"https://www.cfn.va/en/numismatics/1204-25-euro.html", "https://www.cfn.va/5844-home_default/25-euro.jpg", "25 euro AG col. with gold 2026 400th St. Peter&#039;s Basilica"},
		[3]string{"https://www.cfn.va/en/numismatics/1192-set.html", "https://www.cfn.va/5800-home_default/set.jpg", "Euro coin set 2026 proof with 50 euro gold coin"},
	)))
	if listing.total != 71 || len(listing.products) != 2 {
		t.Fatalf("listing = %+v", listing)
	}
	if p := listing.products[0]; p.name != "25 euro AG col. with gold 2026 400th St. Peter's Basilica" || p.page != "https://www.cfn.va/en/numismatics/1204-25-euro.html" || p.photo != "https://www.cfn.va/5844-home_default/25-euro.jpg" {
		t.Fatalf("product = %+v", p)
	}
}

type fakeCFNShop struct {
	mu     sync.Mutex
	pages  map[int]string
	images map[string][]byte
	reads  []string
}

func (f *fakeCFNShop) ListingPage(_ context.Context, page int) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads = append(f.reads, fmt.Sprintf("page %d", page))
	body, ok := f.pages[page]
	if !ok {
		body = f.pages[len(f.pages)]
	}
	return []byte(body), nil
}

func (f *fakeCFNShop) Image(_ context.Context, url string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads = append(f.reads, url)
	return f.images[url], nil
}

func newCfnService(t *testing.T, shop *fakeCFNShop) *CfnCoinPhotoService {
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
	service := NewCfnCoinPhotoService(shop, NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil))
	service.imageDelay = 0
	return service
}

// The shop's coins come from every page of its catalogue; the €2 coin in
// BNC, shown in its card, takes its proof's photo once the photos are checked.
func TestCfnCoinPhotoService_Coins(t *testing.T) {
	disc := syntheticPhoto(t, 200, 200, func(x, y int) bool { return (x-100)*(x-100)+(y-100)*(y-100) < 80*80 })
	card := syntheticPhoto(t, 200, 200, func(x, y int) bool { return x > 20 && x < 180 && y > 20 && y < 180 })
	const (
		buPhoto    = "https://www.cfn.va/5832-home_default/2-euro-bu.jpg"
		proofPhoto = "https://www.cfn.va/5847-home_default/2-euro-proof.jpg"
		goldPhoto  = "https://www.cfn.va/5837-home_default/10-euro-gold.jpg"
	)
	shop := &fakeCFNShop{
		pages: map[int]string{
			1: cfnListingHTML(3,
				[3]string{"https://www.cfn.va/en/numismatics/1205-bu.html", buPhoto, "2 euro BU 2026 Magisterium of Pope Leo XIV"},
				[3]string{"https://www.cfn.va/en/numismatics/1194-proof.html", proofPhoto, "2 euro proof 2026 Magisterium of Pope Leo XIV"}),
			2: cfnListingHTML(3,
				[3]string{"https://www.cfn.va/en/numismatics/1195-gold.html", goldPhoto, "10 euro gold 2026 proof Baptism MMXXVI"}),
		},
		images: map[string][]byte{buPhoto: card, proofPhoto: disc, goldPhoto: card},
	}
	service := newCfnService(t, shop)
	coins, err := service.Coins(context.Background())
	if err != nil || len(coins) != 3 {
		t.Fatalf("coins = %+v, %v", coins, err)
	}
	// The photos themselves, not the catalogue's smaller copies.
	large := func(photo string) string { return strings.Replace(photo, "-home_default/", "-large_default/", 1) }
	if coins[0].Obverse != large(buPhoto) || coins[0].CoinPhoto {
		t.Fatalf("before the photos are checked: %+v", coins[0])
	}
	service.checks.Wait()
	coins, _ = service.Coins(context.Background())
	if coins[0].Obverse != large(proofPhoto) || !coins[0].CoinPhoto || !coins[1].CoinPhoto {
		t.Fatalf("the €2 coins = %+v / %+v", coins[0], coins[1])
	}
	// A photo of both sides together is kept: the design has no other.
	if coins[2].Obverse != large(goldPhoto) || coins[2].CoinPhoto || coins[2].Metal != "gold" {
		t.Fatalf("the gold coin = %+v", coins[2])
	}
	// The photos were checked by their smaller copies.
	if got := strings.Join(shop.reads, ","); got != "page 1,page 2,"+buPhoto+","+proofPhoto+","+goldPhoto {
		t.Fatalf("reads = %v", shop.reads)
	}
	if service.Country() != "Vatican City" || service.Source() != models.CoinPhotoSourceCFN || service.Thumbnail(large(goldPhoto)) != goldPhoto {
		t.Fatal("the shop is not described as the Vatican's")
	}
}

// In the catalogue's search, a Vatican coin shows the shop's photo of both
// sides; the shop gives no photo to add to a coin.
func TestNumistaCatalog_ShowsTheCFNPhotoOfAVaticanCoin(t *testing.T) {
	const photo = "https://www.cfn.va/5829-home_default/5-bimetallic-coin-2026-st-francis-of-assisi.jpg"
	shop := &fakeCFNShop{pages: map[int]string{1: cfnListingHTML(1,
		[3]string{"https://www.cfn.va/en/numismatics/1193-st-francis.html", photo, "5 € bimetallic coin proof 2026 St. Francis of Assisi"})}}
	cfn := newCfnService(t, shop)
	catalog, _, client, _ := newCatalogFixture()
	catalog.WithMint(cfn)
	client.searchBody = `{"count": 1, "types": [
		{"id": 9, "title": "5 Euros (St. Francis of Assisi)", "issuer": {"code": "vatican", "name": "Vaticano"}, "min_year": 2026, "max_year": 2026, "obverse_thumbnail": "https://en.numista.com/photos/f-180.jpg"}
	]}`
	got := catalog.Search(context.Background(), NumistaTypeSearch{Issuer: "vatican", Lang: "pt"})
	if len(got.Types) != 1 || got.Types[0].ObverseThumbnail != photo || got.Types[0].ReverseThumbnail != "" || got.Types[0].PhotoSource != models.CoinPhotoSourceCFN {
		t.Fatalf("types = %+v", got.Types)
	}
	if found, _ := cfn.Match(context.Background(), MintPhotoQuery{Year: 2026, Value: 5, Topic: "St. Francis of Assisi"}); found != nil {
		t.Fatalf("a photo to add = %+v", found)
	}
}
