package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type fakeMOEShopClient struct {
	pages map[string][]byte
	calls int
}

func (f *fakeMOEShopClient) Page(_ context.Context, path string) ([]byte, error) {
	f.calls++
	if page, ok := f.pages[path]; ok {
		return page, nil
	}
	return nil, errors.New("no such page")
}

func newTestMoeService(t *testing.T) (*MoeCoinPhotoService, *fakeMOEShopClient) {
	t.Helper()
	client := &fakeMOEShopClient{pages: map[string][]byte{}}
	// The sitemap ends in .xml.txt: Unraid's Community Applications reads
	// every .xml file of the repository as an app template.
	for path, file := range map[string]string{
		moeSitemapPath:                                       "moe_sitemap.xml.txt",
		fmt.Sprintf(moeCataloguePath, "5"):                   "moe_catalogue_5.html",
		fmt.Sprintf(moeCataloguePath, "10"):                  "moe_catalogue_10.html",
		"/produkte/5-euro-kupfermuenze-spring-ins-glueck-np": "moe_product.html",
	} {
		body, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		client.pages[path] = body
	}
	for _, value := range moeCatalogueValues {
		if _, ok := client.pages[fmt.Sprintf(moeCataloguePath, value)]; !ok {
			client.pages[fmt.Sprintf(moeCataloguePath, value)] = []byte("<html></html>")
		}
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.NumistaCacheEntry{}); err != nil {
		t.Fatal(err)
	}
	return NewMoeCoinPhotoService(client, NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)), client
}

func TestParseMoeCatalogue(t *testing.T) {
	service, _ := newTestMoeService(t)
	coins, err := service.Coins(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]mintCoin{}
	for _, coin := range coins {
		pages[coin.PageURL] = coin
	}
	// Each version the shop sells, found by the entry's name ("‘s Glück is a
	// Vogerl" has no link of its own) or its link.
	// Only a recent coin whose shop page can be read has a photo (the fake
	// shop has Spring ins Glück's copper page).
	for page, want := range map[string]struct {
		title, metal string
		year         int
		value        float64
		photo        bool
	}{
		moeShopURL + "/produkte/5-euro-kupfermuenze-spring-ins-glueck-np":    {"Spring ins Glück", "copper", 2026, 5, true},
		moeShopURL + "/produkte/5-euro-silbermuenze-spring-ins-glueck-hgh":   {"Spring ins Glück", "silver", 2026, 5, false},
		moeShopURL + "/produkte/5-euro-kupfermuenze-weltmeister-np":          {"Weltmeister", "copper", 2024, 5, false},
		moeShopURL + "/produkte/5-euro-kupfermuenze-s-glueck-is-a-vogerl-np": {"‘s Glück is a Vogerl", "copper", 2022, 5, false},
		moeShopURL + "/produkte/5-euro-kupfermuenze-osterkueken-np":          {"Osterküken", "copper", 2021, 5, false},
		moeShopURL + "/produkte/10-euro-kupfermuenze-aufdirndln-leinen-np":   {"Aufdirndln - Leinen", "copper", 2025, 10, false},
	} {
		coin, ok := pages[page]
		if !ok || coin.Title != want.title || coin.Metal != want.metal || coin.Year != want.year || coin.Value != want.value || (coin.Obverse != "") != want.photo {
			t.Errorf("%s: coin = %+v (found %v)", page, coin, ok)
		}
	}
	// The month of issue, and each version's finish and mintage.
	for page, want := range map[string]struct {
		released, variant string
		volume            int64
	}{
		moeShopURL + "/produkte/5-euro-kupfermuenze-spring-ins-glueck-np":   {"2025-12", "", 200000},
		moeShopURL + "/produkte/5-euro-silbermuenze-spring-ins-glueck-hgh":  {"2025-12", "Prata BNC", 50000},
		moeShopURL + "/produkte/10-euro-kupfermuenze-aufdirndln-leinen-np":  {"2025-04", "", 130000},
		moeShopURL + "/produkte/10-euro-silbermuenze-aufdirndln-leinen-hgh": {"2025-04", "Prata BNC", 30000},
		moeShopURL + "/produkte/10-euro-silbermuenze-aufdirndln-leinen-pp":  {"2025-04", "Prata Proof", 30000},
	} {
		if coin := pages[page]; coin.Released != want.released || coin.Variant != want.variant || coin.Volume != want.volume {
			t.Errorf("%s: released %q, variant %q, volume %d; want %+v", page, coin.Released, coin.Variant, coin.Volume, want)
		}
	}
	// A coin no longer sold has no photo: the catalogue's picture shows both
	// sides in two metals at once.
	salzburg, ok := pages[moeShopURL+fmt.Sprintf(moeCataloguePath, "10")]
	if !ok || salzburg.Title != "Salzburg" || salzburg.Year != 2014 || salzburg.Series != "Bundesländer-Serie" || salzburg.Obverse != "" {
		t.Errorf("salzburg = %+v", salzburg)
	}
	if len(coins) != 10 {
		t.Errorf("got %d coins, want 10 (sets are not coins)", len(coins))
	}
}

func TestMoeCoinPhotoService_MatchAndConfirm(t *testing.T) {
	service, client := newTestMoeService(t)
	ctx := context.Background()
	year := func(y int) *int { return &y }
	five, ten := 5.0, 10.0
	for _, c := range []struct {
		detail models.NumistaCatalogType
		want   string
	}{
		// By the lettering of the design: Numista names the coin in English.
		{models.NumistaCatalogType{Title: "5 Euros (Jump for Joy Coin, copper)", MinYear: year(2025), FaceValue: &five, Currency: "Euro", Composition: "Cobre",
			Reverse: models.NumistaCatalogSide{Lettering: "SPRING\r\nINS\r\nGLÜCK\r\n2026"}}, "5-euro-kupfermuenze-spring-ins-glueck-np"},
		{models.NumistaCatalogType{Title: "5 Euro (Alpine World Ski Championships, copper)", MinYear: year(2024), FaceValue: &five, Currency: "Euro", Composition: "Cobre",
			Reverse: models.NumistaCatalogSide{Lettering: "1\r\nWELTMEISTER"}}, "5-euro-kupfermuenze-weltmeister-np"},
		{models.NumistaCatalogType{Title: "5 Euros (New Year)", MinYear: year(2022), FaceValue: &five, Currency: "Euro", Composition: "Cobre",
			Reverse: models.NumistaCatalogSide{Lettering: "2022\r\n'S GLÜCK\r\nIS A \r\nVOGERL"}}, "s-glueck-is-a-vogerl"},
		// By the title's subject ("Linen" is "Leinen").
		{models.NumistaCatalogType{Title: "10 Euros (Aufdirndln – Linen, copper)", MinYear: year(2025), FaceValue: &ten, Currency: "Euro", Composition: "Cobre"}, "10-euro-kupfermuenze-aufdirndln-leinen-np"},
		{models.NumistaCatalogType{Title: "10 Euros (Salzburg)", MinYear: year(2014), FaceValue: &ten, Currency: "Euro", Reverse: models.NumistaCatalogSide{Lettering: "SALZBURG"}}, "muenzkatalog/10-euro-muenzen"},
	} {
		query, _ := mintQueryForType(&c.detail)
		photo, err := service.Match(ctx, query)
		if err != nil || photo == nil || !strings.Contains(photo.PageURL, c.want) {
			t.Errorf("%s: photo = %+v, err = %v", c.detail.Title, photo, err)
		}
	}
	// Easter's lettering is only its year: nothing names the chick.
	easter := models.NumistaCatalogType{Title: "5 Euros (Easter coin 2021)", MinYear: year(2021), FaceValue: &five, Currency: "Euro", Reverse: models.NumistaCatalogSide{Lettering: "2021"}}
	query, _ := mintQueryForType(&easter)
	if photo, _ := service.Match(ctx, query); photo != nil {
		t.Errorf("easter: expected no photo, got %+v", photo)
	}

	// The shop's page has a photo of each side: VS is the value side.
	photo, _ := service.Match(ctx, MintPhotoQuery{Year: 2026, Value: 5, Topic: "Spring ins Glück", Metal: "copper"})
	confirmed := service.Confirm(ctx, photo)
	if !strings.HasSuffix(confirmed.Obverse, "Spring_ins_Glueck_Cu_NP_VS_2D.png.webp") || !strings.HasSuffix(confirmed.Reverse, "Spring_ins_Glueck_Cu_NP_RS_2D.png.webp") {
		t.Fatalf("confirmed = %+v", confirmed)
	}
	calls := client.calls
	service.Confirm(ctx, photo)
	if client.calls != calls {
		t.Fatal("a product page is read once")
	}
	// Without the shop's page there is no photo.
	weltmeister, _ := service.Match(ctx, MintPhotoQuery{Year: 2024, Value: 5, Topic: "Weltmeister", Metal: "copper"})
	if kept := service.Confirm(ctx, weltmeister); kept == nil || kept.Obverse != "" || kept.Reverse != "" {
		t.Fatalf("kept = %+v", kept)
	}
	obverse, reverse := mintCandidates(service, weltmeister)
	if obverse != nil || reverse != nil {
		t.Fatalf("no photo, no candidates: %+v %+v", obverse, reverse)
	}
	if service.Country() != "Austria" || service.Source() != models.CoinPhotoSourceMOE ||
		service.Thumbnail(confirmed.Obverse) != strings.Replace(confirmed.Obverse, "/product_full/", "/product_preview/", 1) {
		t.Fatal("unexpected source description")
	}
}

func TestMoeCoinPhotoService_RecentCoinsWithTheirShopPhotos(t *testing.T) {
	service, client := newTestMoeService(t)
	service.now = func() time.Time { return time.Date(2026, 11, 19, 9, 0, 0, 0, time.UTC) }

	coins, err := service.Coins(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byPage := map[string]mintCoin{}
	for _, coin := range coins {
		byPage[strings.TrimPrefix(coin.PageURL, moeShopURL)] = coin
	}
	// A coin of this year the shop sells: the photos of its page, the value side first.
	spring := byPage["/produkte/5-euro-kupfermuenze-spring-ins-glueck-np"]
	if !strings.HasSuffix(spring.Obverse, "Spring_ins_Glueck_Cu_NP_VS_2D.png.webp") || !strings.HasSuffix(spring.Reverse, "Spring_ins_Glueck_Cu_NP_RS_2D.png.webp") {
		t.Fatalf("spring = %+v", spring)
	}
	// Among the releases, by its design.
	if service.ReleasePicture(spring) != spring.Reverse || service.ReleasePicture(mintCoin{Obverse: "vs.png"}) != "vs.png" {
		t.Fatalf("release picture = %q", service.ReleasePicture(spring))
	}
	// Older ones are not read: no photo.
	if weltmeister := byPage["/produkte/5-euro-kupfermuenze-weltmeister-np"]; weltmeister.Year >= 2025 || weltmeister.Obverse != "" {
		t.Fatalf("weltmeister = %+v", weltmeister)
	}
	// Each page read once, kept for the next readings of the list.
	calls := client.calls
	service.coins = nil
	if _, err := service.Coins(context.Background()); err != nil || client.calls > calls+countUnreadable(client, coins, service) {
		t.Fatalf("read again: %d calls after %d", client.calls, calls)
	}
}

// countUnreadable counts the recent coins whose shop page the fake does not
// have: those are asked for again (a page that failed is not kept).
func countUnreadable(client *fakeMOEShopClient, coins []mintCoin, service *MoeCoinPhotoService) int {
	count := 0
	for _, coin := range coins {
		path := strings.TrimPrefix(coin.PageURL, moeShopURL)
		if coin.Year >= service.now().Year()-1 && strings.HasPrefix(path, "/produkte/") && client.pages[path] == nil {
			count++
		}
	}
	return count
}

func TestParseMoeProgramme(t *testing.T) {
	page, err := os.ReadFile("testdata/moe_programme.html")
	if err != nil {
		t.Fatal(err)
	}
	coins := ParseMoeProgramme(page)
	got := []string{}
	for _, coin := range coins {
		got = append(got, fmt.Sprintf("%v|%s|%s|%s|%s|%d", coin.Value, coin.Title, coin.Metal, coin.Variant, coin.Released, coin.Year))
	}
	// The sets left out; each coin's name without its value, metal and finish, and the month it is issued in.
	want := []string{
		"3|Der Basilisk|copper||2026-09|2026",
		// A New Year coin is issued in the December before: its year is its picture's.
		"5|Spring ins Glück|copper||2025-12|2026",
		"10|Anpirschen - Horn|silver|Prata BNC|2026-09|2026",
		"10|Anpirschen – Horn|copper||2026-09|2026",
		"20|Schütze|silver|Prata Proof|2026-10|2026",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("programme =\n%v\nwant\n%v", got, want)
	}
	// The photo of a design shown alone is kept; that of a box is not.
	if !strings.HasSuffix(coins[0].Reverse, "2026_3E_Basilisk_Bu_NP_RS_2D.png.webp") || coins[2].Reverse != "" ||
		coins[0].PageURL != moeShopURL+"/produkte/3-euro-muenze-der-basilisk" {
		t.Fatalf("basilisk = %+v, horn = %+v", coins[0], coins[2])
	}
	// Both versions of the Horn are one design.
	if coins[2].DesignKey != coins[3].DesignKey {
		t.Fatalf("design keys %q and %q", coins[2].DesignKey, coins[3].DesignKey)
	}
}

func TestMoeCoinPhotoService_ASitemapIndex(t *testing.T) {
	service, client := newTestMoeService(t)
	// The sitemap became an index of others: the products are in its HTML pages' one.
	client.pages["/sitemap-html.xml"] = client.pages[moeSitemapPath]
	client.pages[moeSitemapPath] = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <sitemap><loc>https://www.muenzeoesterreich.at/sitemap-html.xml</loc></sitemap>
  <sitemap><loc>https://www.muenzeoesterreich.at/sitemap-pdfs.xml</loc></sitemap>
  <sitemap><loc>https://example.com/sitemap-other.xml</loc></sitemap>
</sitemapindex>`)
	if paths := ParseMoeSitemapIndex(client.pages[moeSitemapPath]); fmt.Sprint(paths) != "[/sitemap-html.xml]" {
		t.Fatalf("paths = %v", paths)
	}

	coins, err := service.Coins(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Both versions of Spring ins Glück found by their name, as with the sitemap itself.
	found := 0
	for _, coin := range coins {
		if strings.Contains(coin.PageURL, "/produkte/5-euro-") && strings.Contains(coin.PageURL, "spring-ins-glueck") {
			found++
		}
	}
	if found != 2 || len(coins) != 10 {
		t.Fatalf("found %d versions of Spring ins Glück among %d coins", found, len(coins))
	}
}

func TestMoeCoinPhotoService_TheProgrammesCoinsTheCatalogueDoesNotListYet(t *testing.T) {
	service, client := newTestMoeService(t)
	service.now = func() time.Time { return time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC) }
	programme, err := os.ReadFile("testdata/moe_programme.html")
	if err != nil {
		t.Fatal(err)
	}
	client.pages[moeProgrammePath] = programme

	coins, err := service.Coins(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byPage := map[string]mintCoin{}
	for _, coin := range coins {
		byPage[strings.TrimPrefix(coin.PageURL, moeShopURL)] = coin
	}
	// The catalogue's coins once, as the catalogue has them.
	spring := byPage["/produkte/5-euro-kupfermuenze-spring-ins-glueck-np"]
	if spring.Title != "Spring ins Glück" || spring.Volume != 200000 || spring.Released != "2025-12" {
		t.Fatalf("spring = %+v", spring)
	}
	// The programme's others, with the photo of their design.
	basilisk, ok := byPage["/produkte/3-euro-muenze-der-basilisk"]
	if !ok || basilisk.Title != "Der Basilisk" || basilisk.Released != "2026-09" || !strings.HasSuffix(service.ReleasePicture(basilisk), "Basilisk_Bu_NP_RS_2D.png.webp") {
		t.Fatalf("basilisk = %+v (found %v)", basilisk, ok)
	}
	if _, ok := byPage["/produkte/20-euro-silbermuenze-schuetze-pp"]; !ok {
		t.Fatal("the Sagittarius is missing")
	}
	if _, ok := byPage["/produkte/10-euro-silbermuenzenset-gschneizt-kampelt-hgh"]; ok {
		t.Fatal("a set is not a coin")
	}

	// Among the releases: the year's coins, those to come too.
	releases := mintReleases(coins, service, service.now(), true)
	titles := map[string]bool{}
	for _, release := range releases {
		titles[release.Title] = true
	}
	for _, title := range []string{"Der Basilisk", "Schütze", "Spring ins Glück"} {
		if !titles[title] {
			t.Fatalf("releases = %v, without %s", titles, title)
		}
	}
	if !titles["Anpirschen - Horn"] && !titles["Anpirschen – Horn"] {
		t.Fatalf("releases = %v, without the Horn", titles)
	}
}

func TestMoeSlugAndProductPhotos(t *testing.T) {
	for name, want := range map[string]string{
		"‘s Glück is a Vogerl": "s-glueck-is-a-vogerl",
		"365 + 1 Tag Glück":    "365-1-tag-glueck",
		"Aufdirndln - Leinen":  "aufdirndln-leinen",
		"Osterküken":           "osterkueken",
	} {
		if got := moeSlug(name); got != want {
			t.Errorf("moeSlug(%q) = %q, want %q", name, got, want)
		}
	}
	page := []byte(`<img src="/var/storage/images/_aliases/product_full/1/a-2024_5E_X_Ag_HGH_Blister.png.webp">
		<img src="/var/storage/images/_aliases/product_full/2/b-2024_5E_X_VS_RS_2D.png.webp">
		<img src="/var/storage/images/_aliases/product_full/3/5e_2021_ostermuenze_cu_rs.png.webp">
		<img src="/var/storage/images/_aliases/product_full/4/5e_2021_ostermuenze_cu_vs.png.webp">`)
	obverse, reverse := ParseMoeProductPhotos(page)
	if obverse != moeShopURL+"/var/storage/images/_aliases/product_full/4/5e_2021_ostermuenze_cu_vs.png.webp" ||
		reverse != moeShopURL+"/var/storage/images/_aliases/product_full/3/5e_2021_ostermuenze_cu_rs.png.webp" {
		t.Fatalf("obverse = %q, reverse = %q", obverse, reverse)
	}
}

func TestMoeReleasedAndVolumes(t *testing.T) {
	for date, want := range map[string]string{"9. April 2025": "2025-04", "25. März 2026": "2026-03", "12. Jänner 2027": "2027-01", "": "", "bald": ""} {
		if got := moeReleased(date); got != want {
			t.Errorf("moeReleased(%q) = %q, want %q", date, got, want)
		}
	}
	byFinish, total := moeVolumes("30.000 Polierte Platte (Silber) 30.000 Handgehoben (Silber) 130.000 Normalprägung (Kupfer)")
	if byFinish["pp"] != 30000 || byFinish["hgh"] != 30000 || byFinish["np"] != 130000 || total != 190000 {
		t.Errorf("volumes = %v, %d", byFinish, total)
	}
	if byFinish, total := moeVolumes("50.000"); len(byFinish) != 0 || total != 50000 {
		t.Errorf("one mintage = %v, %d", byFinish, total)
	}
}
