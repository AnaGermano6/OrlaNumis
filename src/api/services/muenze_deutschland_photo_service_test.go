package services

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// muenzeDeutschlandList is a page of the shop: a tile a product, with the
// photo of its design, its name and page.
func muenzeDeutschlandList(products ...[2]string) []byte {
	page := `<div class="row">`
	for _, product := range products {
		page += fmt.Sprintf(`<div class="card h-100"><div class="card-body"><div class="picture two-images"> <img src="https://muenze-deutschland.de/out/pictures/generated/product/1/1200_1200_85/%s_bs_1300x1272.png" alt="%s " class="img-fluid img-front" width="260" height="200"> <picture><img class="img-fluid img-back" src="data:image/gif;base64,R0lGOD" alt="x"></picture></div><div class="listDetails"><h3 class="h3"> <a class="linked" href="https://muenze-deutschland.de/Muenzen/Alle-Muenzen/%s.html" tabindex="-1">x</a></h3></div></div></div>`,
			product[0], product[1], product[0])
	}
	return []byte(page + `</div>`)
}

var muenzeDeutschlandProducts = [][2]string{
	{"35-wuppertal", `35-Euro-Silbermünze 2026 &quot;125 Jahre Wuppertaler Schwebebahn&quot;`},
	{"35-friedlaender", `35-Euro-Silbermünze 2026 &quot;Margot Friedländer&quot;`},
	{"35-schwarzhaupt", `35-Euro-Silbermünze 2026 &quot;Elisabeth Schwarzhaupt&quot;`},
	{"50-stille-nacht", `50-Euro-Silbermünze 2026 &quot;Stille Nacht, heilige Nacht&quot;`},
	{"50-gestaltung", `50-Euro-Goldmünze 2026 &quot;Gestaltung&quot;`},
	{"20-wisent", `20-Euro-Goldmünze 2026 &quot;Wisent&quot;`},
	{"10-rettungsdienste", `10-Euro-Polymerring-Sammlermünze 2026 &quot;Rettungsdienste&quot;`},
	{"5-ariane", `5-Euro-Farbdruckmünze 2026 &quot;Ariane 6&quot;`},
	// Sets are no coin of their own.
	{"2-adenauer", `2-Euro-Sonderset 2026 &quot;Konrad Adenauer&quot;`},
	{"35-set", `35-Euro-Silbermünzenset 2026 Spiegelglanz`},
	{"kms", `Kursmünzenserie Sammlermünzen-Satz 2026`},
}

func muenzeDeutschlandPhoto(name string) string {
	return "https://muenze-deutschland.de/out/pictures/generated/product/1/1200_1200_85/" + name + "_bs_1300x1272.png"
}

// A page of the shop gives each coin's name, value, metal, year and photo.
func TestParseMuenzeDeutschlandList(t *testing.T) {
	got := []string{}
	for _, coin := range ParseMuenzeDeutschlandList(muenzeDeutschlandList(muenzeDeutschlandProducts...)) {
		got = append(got, fmt.Sprintf("%s %d %g %s %s", coin.Path, coin.Year, coin.Value, coin.Metal, coin.Title))
	}
	want := []string{
		`/Muenzen/Alle-Muenzen/35-wuppertal.html 2026 35 silver 35-Euro-Silbermünze 2026 "125 Jahre Wuppertaler Schwebebahn"`,
		`/Muenzen/Alle-Muenzen/35-friedlaender.html 2026 35 silver 35-Euro-Silbermünze 2026 "Margot Friedländer"`,
		`/Muenzen/Alle-Muenzen/35-schwarzhaupt.html 2026 35 silver 35-Euro-Silbermünze 2026 "Elisabeth Schwarzhaupt"`,
		`/Muenzen/Alle-Muenzen/50-stille-nacht.html 2026 50 silver 50-Euro-Silbermünze 2026 "Stille Nacht, heilige Nacht"`,
		`/Muenzen/Alle-Muenzen/50-gestaltung.html 2026 50 gold 50-Euro-Goldmünze 2026 "Gestaltung"`,
		`/Muenzen/Alle-Muenzen/20-wisent.html 2026 20 gold 20-Euro-Goldmünze 2026 "Wisent"`,
		`/Muenzen/Alle-Muenzen/10-rettungsdienste.html 2026 10 base 10-Euro-Polymerring-Sammlermünze 2026 "Rettungsdienste"`,
		`/Muenzen/Alle-Muenzen/5-ariane.html 2026 5 base 5-Euro-Farbdruckmünze 2026 "Ariane 6"`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
}

// Germany's releases get the photo of the coin their name names, both of a
// design's versions in silver of two finenesses; else of the only coin of
// their year, value and metal that no other release names; else none.
func TestWithMuenzeDeutschlandPhotos(t *testing.T) {
	coins := ParseMuenzeDeutschlandList(muenzeDeutschlandList(muenzeDeutschlandProducts...))
	release := func(title string, value float64) CoinRelease {
		return CoinRelease{Country: "DE", Title: title, FaceValue: value, From: "2026-01", ImageURL: "numista"}
	}
	releases := withMuenzeDeutschlandPhotos([]CoinRelease{
		release("Wuppertaler Schwebebahn, silver 925‰", 35),
		release("Wuppertaler Schwebebahn, silver 500‰", 35),
		release("Margot Friedländer, silver 925‰", 35),
		release("Gestaltung", 50),
		release("Silent Night, silver 625‰", 50),
		release("Silent Night, silver 999‰", 50),
		release("European bison", 20),
		release("Emergency Medical Services", 10),
		release("Ariane 6", 5),
		// Another coin of 5 euros: Ariane 6 is named by its own.
		release("Tropical climate zone", 5),
		// Of several coins of 35 euros in silver, none named.
		release("Hildegard of Bingen, silver 925‰", 35),
		// Of 100 euros: the shop has none.
		release("The Jew's Beech", 100),
		// Another country's.
		{Country: "AT", Title: "Ariane 6", FaceValue: 5, From: "2026-01", ImageURL: "numista"},
	}, coins, nil)
	want := []string{
		muenzeDeutschlandPhoto("35-wuppertal"), muenzeDeutschlandPhoto("35-wuppertal"),
		muenzeDeutschlandPhoto("35-friedlaender"), muenzeDeutschlandPhoto("50-gestaltung"),
		muenzeDeutschlandPhoto("50-stille-nacht"), muenzeDeutschlandPhoto("50-stille-nacht"),
		muenzeDeutschlandPhoto("20-wisent"), muenzeDeutschlandPhoto("10-rettungsdienste"),
		muenzeDeutschlandPhoto("5-ariane"),
		"numista", "numista", "numista", "numista",
	}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s: photo %q, want %q", release.Title, release.ImageURL, want[i])
		}
	}
	// Two releases of different names would take the only coin: neither does.
	twice := withMuenzeDeutschlandPhotos([]CoinRelease{release("European bison", 20), release("Wild cat", 20)}, coins, nil)
	if twice[0].ImageURL != "numista" || twice[1].ImageURL != "numista" {
		t.Fatalf("two would take one coin = %+v", twice)
	}
	// The metal Numista's details give, where the title says none.
	facts := func(id int) (NumistaTypeFacts, bool) { return NumistaTypeFacts{Composition: "Silver (.925)"}, id == 7 }
	golden := release("European bison", 20)
	golden.Keys = []string{numistaReleaseKey(7)}
	if got := withMuenzeDeutschlandPhotos([]CoinRelease{golden}, coins, facts); got[0].ImageURL != "numista" {
		t.Fatalf("a silver coin took the gold one's photo: %+v", got[0])
	}
}

// The shop is read page after page until one shows nothing new.
func TestMuenzeDeutschlandPhotoService_ReadsInTheBackground(t *testing.T) {
	client := &fakeRoyalMintClient{pages: map[string][]byte{
		muenzeDeutschlandListPath:             muenzeDeutschlandList(muenzeDeutschlandProducts[:4]...),
		muenzeDeutschlandListPath + "?pgNr=1": muenzeDeutschlandList(muenzeDeutschlandProducts[4:8]...),
		// The shop shows its first page again past its last.
		muenzeDeutschlandListPath + "?pgNr=2": muenzeDeutschlandList(muenzeDeutschlandProducts[:4]...),
	}}
	service := NewMuenzeDeutschlandPhotoService(client, newTestRoyalMintCache(t))
	service.now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	if coins, version := service.Coins(); len(coins) != 8 || version != 1 || len(client.asked) != 3 {
		t.Fatalf("coins = %d, version %d, asked %v", len(coins), version, client.asked)
	}
}
