package services

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// readBankCoins reads a source's coins, as of December 2026, from pages.
func readBankCoins(t *testing.T, newService func(MintPageClient, *NumistaResponseCache) *BankPhotoService, pages map[string][]byte) (*BankPhotoService, *fakeRoyalMintClient) {
	t.Helper()
	client := &fakeRoyalMintClient{pages: pages}
	service := newService(client, newTestRoyalMintCache(t))
	service.now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	return service, client
}

func describeBankCoins(coins []mintShopCoin) string {
	got := []string{}
	for _, coin := range coins {
		got = append(got, fmt.Sprintf("%s|%d|%g|%s|%v|%s", coin.Title, coin.Year, coin.Value, coin.Metal, coin.Words, coin.Reverse))
	}
	return strings.Join(got, "\n")
}

// --- Latvia ---

// latviaTestCoin is a page of Latvijas Banka's coin archive: its name, its
// technical description and, unless a coin card's, the photo of its obverse.
func latviaTestCoin(name, kind, denomination, year, metal, obverse, inscription string) []byte {
	photo := ""
	if obverse != "" {
		photo = `<div class="side"><div class="image-wrapper"><img src="` + obverse + `" alt="Obverse"></div>
<div class="side-description"><div class="heading-container"><h3 class="h-2xl">Obverse</h3><span class="note">(front)</span></div></div></div>`
	}
	return []byte(`<div class="overview"><div class="head"><h1>` + name + `</h1><p>` + kind + `</p><span class="price">62.00 €</span></div></div>
<h2>Technical Description</h2><div class="content">
<div class="row"><span class="label">Denomination:</span><span class="value">` + denomination + ` euro</span></div>
<div class="row"><span class="label">Year:</span><span class="value">` + year + `</span></div></div>
<table><tbody><tr><td>Metal:</td><td>` + metal + `&nbsp;of .925 fineness</td></tr></tbody></table>` + photo + `
<div class="side"><div class="side-description"><h3 class="h-2xl">Reverse</h3><span class="note">(back)</span>
<p>The inscriptions "LATVIJA" and "` + inscription + `" are arranged in a semi-circle.</p></div></div>`)
}

var latviaTestPages = map[string][]byte{
	"/en/coin-art/coin-archive?page=1": []byte(`<a href="/en/coin-art/coin-archive/chestnut">Chestnut</a>
<a href="/en/e-shop/golden-seeds">Golden Seeds</a><a href="/en/e-shop/golden-seeds/order-checkout">Buy</a>
<a href="/en/coin-art/coin-archive/christmas-market">Christmas Market</a>`),
	"/en/coin-art/coin-archive?page=2": []byte(`<a href="/en/coin-art/coin-archive/chestnut">Chestnut</a>
<a href="/en/coin-art/coin-archive/flow">Flow</a>`),
	"/en/coin-art/coin-archive?page=3": []byte(`<a href="/en/coin-art/coin-archive/rye-bread">Rye Bread</a>`),
	"/en/coin-art/coin-archive/chestnut": latviaTestCoin("Chestnut", "Collector coin", "5.00", "2026", "silver",
		"/images/monetas/Kastanis_Aver_540x540px.png", "5 EURO"),
	"/en/e-shop/golden-seeds": latviaTestCoin("Golden Seeds", "Coin set", "15.00", "2026", "gold",
		"/images/monetas/Zalta_seklinas_group_Aver_540x540px.png", "3 EURO"),
	"/en/coin-art/coin-archive/christmas-market": latviaTestCoin("Christmas Market", "Coin card", "2.00", "2026", "copper-nickel", "", "2 EURO"),
	"/en/coin-art/coin-archive/flow": latviaTestCoin("Flow", "Collector coin", "5.00", "2025", "copper-nickel",
		"/images/monetas/Straume_Aver_420x420px.png", "5 EURO"),
	"/en/coin-art/coin-archive/rye-bread": latviaTestCoin("Rye Bread", "Collector coin", "5.00", "2024", "silver",
		"/images/monetas/Rudzu_maize_Aver.png", "5 EURO"),
}

// A coin's value is the one written on it ("3 EURO" on each of a set's five
// coins, worth 15), its photo the obverse's; a coin card's page, without
// it, gives none.
func TestParseLatviaCoin(t *testing.T) {
	got := []mintShopCoin{
		ParseLatviaCoin(latviaTestPages["/en/e-shop/golden-seeds"], "/en/e-shop/golden-seeds"),
		ParseLatviaCoin(latviaTestPages["/en/coin-art/coin-archive/flow"], "/en/coin-art/coin-archive/flow"),
	}
	want := "Golden Seeds|2026|3|gold|[golden seeds]|https://cdn.emonetas.lv/images/monetas/Zalta_seklinas_group_Aver_540x540px.png\n" +
		"Flow|2025|5|base|[flow]|https://cdn.emonetas.lv/images/monetas/Straume_Aver_420x420px.png"
	if describeBankCoins(got) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(got))
	}
	if coin := ParseLatviaCoin(latviaTestPages["/en/coin-art/coin-archive/christmas-market"], ""); coin.Reverse != "" {
		t.Errorf("a coin card gave %+v", coin)
	}
}

// The archive's first three pages are read, each coin's page once; the
// coins of this year and the last are kept.
func TestLatviaPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewLatviaPhotoService, latviaTestPages)
	coins, _ := service.Coins()
	got := []string{}
	for _, coin := range coins {
		got = append(got, coin.Title)
	}
	if strings.Join(got, ",") != "Chestnut,Golden Seeds,Flow" {
		t.Errorf("coins = %v", got)
	}
	if len(client.asked) != 8 || slices.Contains(client.asked, "/en/e-shop/golden-seeds/order-checkout") {
		t.Errorf("asked %v", client.asked)
	}
	releases := service.WithPhotos([]CoinRelease{
		{Country: "LV", Title: "Golden Seeds", FaceValue: 3, From: "2026-04", ImageURL: "numista"},
		{Country: "LV", Title: "Christmas Market", FaceValue: 2, From: "2026-11", ImageURL: "numista"},
		{Country: "EE", Title: "Chestnut", FaceValue: 5, From: "2026-05", ImageURL: "numista"},
	}, nil)
	want := []string{"https://cdn.emonetas.lv/images/monetas/Zalta_seklinas_group_Aver_540x540px.png", "numista", "numista"}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s: photo %q, want %q", release.Title, release.ImageURL, want[i])
		}
	}
}

// --- Luxembourg ---

// luxembourgTestProduct is a product page of the BCL's shop: its name, year,
// face value, gallery and subject.
func luxembourgTestProduct(name, year, value, photo, subject string) []byte {
	return []byte(`<div class="pdp-hero__info"><h1 class="pdp-hero__title">
<span>` + name + `</span>
</h1><div class="pdp-hero__meta-item"><span class="pdp-hero__meta-label">Year</span></div>
<span class="pdp-hero__meta-value">` + year + `</span>
<div class="pdp-hero__meta-item"><span class="pdp-hero__meta-label">Face value</span></div>
<span class="pdp-hero__meta-value">` + value + ` euro</span></div>
<div class="pdp-gallery__item" data-url="/sites/default/files/2026-10/` + photo + `">
<img loading="lazy" src="/sites/default/files/styles/product_gallery/public/2026-10/` + photo + `.avif?itok=_dF-e_u_" width="340" height="340" alt="a" /></div>
<div class="pdp-gallery__item"><img loading="lazy" src="/sites/default/files/styles/product_gallery/public/2026-10/portrait.webp.avif?itok=x" alt="b" /></div>
<table><tbody><tr><th>Subject</th><td>` + subject + `</td></tr><tr><th>Mintage</th><td>2 000</td></tr></tbody></table>`)
}

var luxembourgTestPages = map[string][]byte{
	"/en/new-arrivals": []byte(`<a href="/en/products/piece-ag-et-or-nord-500-eur-ecureuil-2026">a</a>
<a href="/en/products/accession-throne-grand-duke-guillaume">b</a>
<a href="/en/products/5-sets-9-coins-accession-throne-grand-duke-guillaume-and-his-45th-birthday-2026">c</a>
<a href="/en/products/eur2-commemorative-coin-capsule-10th-wedding-anniversary-hereditary-grand-ducal-couple-2022">d</a>`),
	"/en/products/piece-ag-et-or-nord-500-eur-ecureuil-2026": luxembourgTestProduct(
		`5-euro coin in silver and Nordic gold &quot;The red squirrel&quot; - 2026`, "2026", "5", "ecureuil%20a%20v2.d.webp", "Red squirrel"),
	"/en/products/accession-throne-grand-duke-guillaume": luxembourgTestProduct(
		`€25 silver coin "Accession to the throne of Grand Duke Guillaume" 2026`, "2026", "25", "Trounwiessel%2025%E2%82%AC%20b1%20d.webp",
		"Accession to the throne of Grand Duke Guillaume"),
	"/en/products/5-sets-9-coins-accession-throne-grand-duke-guillaume-and-his-45th-birthday-2026": luxembourgTestProduct(
		"5 sets of 9 coins “Accession to the throne of Grand Duke Guillaume” - 2026", "2026", "3.88", "set.webp", "Accession to the throne"),
	"/en/products/eur2-commemorative-coin-capsule-10th-wedding-anniversary-hereditary-grand-ducal-couple-2022": luxembourgTestProduct(
		"€2 commemorative coin in capsule “10th wedding anniversary” - 2022", "2022", "2", "capsule.webp", "Wedding anniversary"),
}

// Each coin of the new arrivals gets its subject's words and its first
// photo, as the shop keeps it; sets and €2 coins in capsules are left out.
func TestLuxembourgPhotoService_Reads(t *testing.T) {
	service, _ := readBankCoins(t, NewLuxembourgPhotoService, luxembourgTestPages)
	coins, _ := service.Coins()
	want := `5-euro coin in silver and Nordic gold "The red squirrel" - 2026|2026|5||[red squirrel]|https://eshop.bcl.lu/sites/default/files/2026-10/ecureuil%20a%20v2.d.webp` + "\n" +
		`€25 silver coin "Accession to the throne of Grand Duke Guillaume" 2026|2026|25||[accession throne grand duke guillaume]|https://eshop.bcl.lu/sites/default/files/2026-10/Trounwiessel%2025%E2%82%AC%20b1%20d.webp`
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	releases := service.WithPhotos([]CoinRelease{
		{Country: "LU", Title: "Red squirrel", FaceValue: 5, From: "2026-10", ImageURL: "numista"},
		{Country: "LU", Title: "Accession to the Throne", FaceValue: 25, From: "2026-07", ImageURL: "numista"},
		{Country: "LU", Title: "Accession to the Throne", FaceValue: 50, From: "2026-07", ImageURL: "numista"},
	}, nil)
	for i, photo := range []string{"https://eshop.bcl.lu/sites/default/files/2026-10/ecureuil%20a%20v2.d.webp",
		"https://eshop.bcl.lu/sites/default/files/2026-10/Trounwiessel%2025%E2%82%AC%20b1%20d.webp", "numista"} {
		if releases[i].ImageURL != photo {
			t.Errorf("%s %g: photo %q, want %q", releases[i].Title, releases[i].FaceValue, releases[i].ImageURL, photo)
		}
	}
}

// --- Cyprus ---

func cyprusTestEntry(heading, slug string) string {
	return `<article><br /><h2> ` + heading + `
</h2><div class="text-center">
<a href="/en/banknotes-and-coins/collector-coins/pictures-and-desc-of-euro-collector-coins/` + slug + `" target="_self" class="btn"><strong>Learn More</strong></a></div></article>`
}

func cyprusTestCoin(heading, reverse, obverse, described string) []byte {
	return []byte(`<meta property="og:image" contnt="www.centralbank.cy/assets/image/imageoriginal/">
<div class="generic_page-intro"><h1 class="text-center">` + heading + `</h1></div>
<p><img alt="" src="/assets/image/imageoriginal/` + reverse + `" style="width: 300px;" /></p>
<p><img alt="" src="/images/media/redirectfile/_middle/Currency Management/` + obverse + `" /></p>
<p><strong>` + described + `</strong></p>`)
}

const cyprusTestList = "/en/banknotes-and-coins/collector-coins/pictures-and-desc-of-euro-collector-coins"

var cyprusTestPages = map[string][]byte{
	cyprusTestList: []byte(cyprusTestEntry("Rigaina's castles (silver) - 2026 - €5", "rigaina-s-castles-silver-2026-€5") +
		cyprusTestEntry("70th Anniversary of the start of the Liberation Struggle EOKA (silver) - 2025", "eoka-2025") +
		cyprusTestEntry("Cyprus Presidency of the Council of the EU (gold) - 2024 - €100", "presidency-2024")),
	cyprusTestList + "/rigaina-s-castles-silver-2026-€5": cyprusTestCoin("Rigaina's castles (silver) - 2026 - €5", "11_L04A9639.jpg", "obverse.jpg",
		"The coin&rsquo;s nominal value of &euro;5 is also depicted."),
	cyprusTestList + "/eoka-2025": cyprusTestCoin("70th Anniversary of the start of the Liberation Struggle EOKA (silver) - 2025", "L04A8074 final.jpg", "obverse.jpg",
		"The coin&rsquo;s nominal value of &euro;5 is also depicted."),
	cyprusTestList + "/presidency-2024": cyprusTestCoin("Cyprus Presidency of the Council of the EU (gold) - 2024 - €100", "presidency.jpg", "obverse.jpg", ""),
}

// The pages of this year's and last year's coins are read: each coin's
// value is its heading's, else its description's, its photo the first.
func TestCyprusPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewCyprusPhotoService, cyprusTestPages)
	coins, _ := service.Coins()
	want := "Rigaina's castles|2026|5|silver|[rigaina castles]|https://www.centralbank.cy/assets/image/imageoriginal/11_L04A9639.jpg\n" +
		"70th Anniversary of the start of the Liberation Struggle EOKA|2025|5|silver|[anniversary start liberation struggle eoka]|https://www.centralbank.cy/assets/image/imageoriginal/L04A8074%20final.jpg"
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	if slices.Contains(client.asked, cyprusTestList+"/presidency-2024") {
		t.Errorf("asked %v", client.asked)
	}
	releases := service.WithPhotos([]CoinRelease{{Country: "CY", Title: "Rigaina’s castles", FaceValue: 5, From: "2026-03", ImageURL: "numista"}}, nil)
	if releases[0].ImageURL != "https://www.centralbank.cy/assets/image/imageoriginal/11_L04A9639.jpg" {
		t.Errorf("photo %q", releases[0].ImageURL)
	}
}

// --- Slovenia ---

func sloveniaTestCoin(name, picture, alt string, values ...string) []byte {
	page := `<meta property="og:image" content="https://www.bsi.si/img/og/` + picture + `?w=1200">
<img class="absolute" src="https://www.bsi.si/images/component_hero.jpg" alt="" role="presentation">
<h1 class="scroll-mt-24 text-3xl" data-name="title">` + name + `</h1>
<p data-name="text">Available | June 17, 2026</p>
<img class="-mx-4 w-screen" src="https://www.bsi.si/img/` + picture + `?fm=jpg&amp;q=80&amp;fit=max&amp;crop=401%2C200%2C0%2C0" alt="` + alt + `">`
	for _, value := range values {
		page += `<td class="whitespace-nowrap "><span>Nominal value: ` + value + `</span><br><span>Produced (pieces): 600</span></td>`
	}
	return []byte(page)
}

const sloveniaTestCoins = "/en/cash/numismatics/"

var sloveniaTestPages = map[string][]byte{
	"/en/cash/numismatics": []byte(`<a href="https://www.bsi.si/en/cash/numismatics/the-year-of-the-poet-srecko-kosovel-2026">a</a>
<a href="https://www.bsi.si/en/cash/numismatics/150th-anniversary-of-ivan-cankar-s-birth-2026">b</a>
<a href="https://www.bsi.si/en/cash/numismatics/european-capital-of-culture-2025-nova-gorica-gorizia">c</a>
<a href="https://www.bsi.si/en/cash/numismatics/set-of-2026-euro-coins">d</a>
<a href="https://www.bsi.si/en/cash/numismatics/medals-on-the-20th-and-on-the-30th-anniversary-of-banka-slovenije-2021">e</a>
<a href="https://www.bsi.si/en/cash/numismatics/gold-medal-on-the-30th-anniversary-of-banka-slovenije">f</a>
<a href="https://www.bsi.si/en/cash/numismatics/140th-anniversary-of-the-birth-of-rudolf-maister-2014">g</a>`),
	sloveniaTestCoins + "the-year-of-the-poet-srecko-kosovel-2026": sloveniaTestCoin("The Year of the Poet Srečko Kosovel (2026)", "c4d5/kosovel-2026.png",
		"evrski kovanec za tri evre izdan ob letu pesnika Srečka Kosovela (2026) iz obeh strani", "100", "30", "3", "3"),
	sloveniaTestCoins + "150th-anniversary-of-ivan-cankar-s-birth-2026": sloveniaTestCoin("150th anniversary of Ivan Cankar&#039;s birth (2026)", "1c8c/cankar.png",
		"Kovanec Ivan Cankar", "2", "2"),
	sloveniaTestCoins + "european-capital-of-culture-2025-nova-gorica-gorizia": sloveniaTestCoin("European Capital of Culture 2025 Nova Gorica – Gorizia (2025)", "e3f1/epk.png",
		"Kovanci", "50", "3"),
}

// A page's picture goes to its only face value, or to the one its
// description names; a picture that cannot be told apart goes to none. Sets,
// medals and older coins are not read.
func TestSloveniaPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewSloveniaPhotoService, sloveniaTestPages)
	coins, _ := service.Coins()
	want := "The Year of the Poet Srečko Kosovel|2026|3||[year poet srecko kosovel]|https://www.bsi.si/img/c4d5/kosovel-2026.png?fm=jpg&q=80&fit=max&crop=401%2C200%2C0%2C0\n" +
		"150th anniversary of Ivan Cankar's birth|2026|2||[anniversary ivan cankar birth]|https://www.bsi.si/img/1c8c/cankar.png?fm=jpg&q=80&fit=max&crop=401%2C200%2C0%2C0"
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	if len(client.asked) != 4 {
		t.Errorf("asked %v", client.asked)
	}
	releases := service.WithPhotos([]CoinRelease{
		{Country: "SI", Title: "Srečko Kosovel", FaceValue: 3, From: "2026-06", ImageURL: "numista"},
		{Country: "SI", Title: "Srečko Kosovel", FaceValue: 30, From: "2026-06", ImageURL: "numista"},
		{Country: "SI", Title: "150th Anniversary of the Birth of Ivan Cankar", FaceValue: 2, From: "2026-06",
			ImageURL: "https://www.ecb.europa.eu/euro/coins/comm/shared/img/2026/si_cankar.jpg"},
	}, nil)
	want2 := []string{"https://www.bsi.si/img/c4d5/kosovel-2026.png?fm=jpg&q=80&fit=max&crop=401%2C200%2C0%2C0", "numista",
		"https://www.ecb.europa.eu/euro/coins/comm/shared/img/2026/si_cankar.jpg"}
	for i, release := range releases {
		if release.ImageURL != want2[i] {
			t.Errorf("%s %g: photo %q, want %q", release.Title, release.FaceValue, release.ImageURL, want2[i])
		}
	}
}

// A picture whose description names a value the page does not give goes to none.
func TestParseSloveniaCoin_NamedValueMustBeGiven(t *testing.T) {
	page := sloveniaTestCoin("Coin (2026)", "x/coin.png", "kovanec za pet evrov", "30", "3")
	if coin := ParseSloveniaCoin(page, ""); coin.Reverse != "" {
		t.Errorf("coin = %+v", coin)
	}
}

// --- Ireland ---

// irelandTestProduct is a product page of the Central Bank of Ireland's
// shop: its name, gallery (escaped, as its script gives it) and denomination.
func irelandTestProduct(name, denomination string, photos ...string) []byte {
	gallery := []string{}
	for _, photo := range photos {
		url := `https:\/\/www.collectorcoins.ie\/media\/catalog\/product\/` + photo
		gallery = append(gallery, `{"thumb":"`+url+`?optimize=medium&height=64&width=64","img":"`+url+`?optimize=medium&fit=bounds&height=664&width=664&canvas=664:664&format=jpeg","full":"`+url+`?optimize=medium"}`)
	}
	return []byte(`<h1 class="page-title" data-ui-id="page-title-wrapper">
            ` + name + `         </h1>
<script type="text/x-magento-init">{"data": [` + strings.Join(gallery, ",") + `]}</script>
<tr><th class="col label" scope="row">Denomination</th>
<td class="col data" data-th="Denomination">` + denomination + `</td></tr>`)
}

func irelandTestPhoto(photo string) string {
	return "https://www.collectorcoins.ie/media/catalog/product/" + photo + "?optimize=medium&fit=bounds&height=664&width=664&canvas=664:664&format=jpeg"
}

var irelandTestPages = map[string][]byte{
	"/all-coins?p=1": []byte(`<a href="https://www.collectorcoins.ie/silver-coins">Silver</a>
<a class="product-item-link" href="https://www.collectorcoins.ie/15-silver-proof-coin-2026-maeve-binchy">a</a>
<a class="product-item-link" href="https://www.collectorcoins.ie/2-euro-proof-coin-u2-50th-anniversary-2026">b</a>
<a class="product-item-link" href="https://www.collectorcoins.ie/2-euro-coin-u2-50th-anniversary-2026-bu-quality-in-coincard">c</a>
<a class="product-item-link" href="https://www.collectorcoins.ie/proof-set-2026">d</a>`),
	"/all-coins?p=2": []byte(`<a class="product-item-link" href="https://www.collectorcoins.ie/15-silver-proof-coin-2024-st-brigid">e</a>
<a class="product-item-link" href="https://www.collectorcoins.ie/ireland-womens-football-team-15-silver-proof-coin">f</a>`),
	"/all-coins?p=3": []byte(`<a class="product-item-link" href="https://www.collectorcoins.ie/15-silver-proof-coin-2024-st-brigid">e</a>`),
	"/15-silver-proof-coin-2026-maeve-binchy": irelandTestProduct("€15 Silver Proof Coin 2026 - Maeve Binchy", "€15",
		"k/z/kz_ierland_-_maeve_binchy_-_2026.png", "v/z/vz_ierland_-_maeve_binchy_-_2026.png", "c/a/cassette_ierland_-_maeve_binchy_-_2026.png"),
	"/2-euro-proof-coin-u2-50th-anniversary-2026": irelandTestProduct("2 euro proof coin ‘U2 50th Anniversary 2026’", "€2,-",
		"u/2/u2_-_boekje_dicht_met_munten.png", "u/2/u2_-_2_euro_-_proof_-_vz.png"),
	"/2-euro-coin-u2-50th-anniversary-2026-bu-quality-in-coincard": irelandTestProduct("2 euro coin ’U2 50th Anniversary 2026&#039; BU quality in coincard", "€2,-",
		"c/c/cc_vz_-_u2.png", "c/c/cc_kz_-_u2.png", "u/2/u2_-_2_euro_-_vz.png"),
	"/15-silver-proof-coin-2024-st-brigid": irelandTestProduct("€15 Silver Proof Coin 2024 - St Brigid", "€15", "v/z/vz_brigid.png"),
}

// The list's coins of this year and the last are read, sets left out: each
// gets the photo of its front, of the coin alone, and a coin sold in a coin
// card and in proof keeps the coin card's.
func TestIrelandPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewIrelandPhotoService, irelandTestPages)
	coins, _ := service.Coins()
	want := "€15 Silver Proof Coin 2026 - Maeve Binchy|2026|15|silver|[maeve binchy]|" + irelandTestPhoto("v/z/vz_ierland_-_maeve_binchy_-_2026.png") + "\n" +
		"2 euro coin ’U2 50th Anniversary 2026' BU quality in coincard|2026|2|base|[u2 anniversary]|" + irelandTestPhoto("u/2/u2_-_2_euro_-_vz.png")
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	for _, path := range client.asked {
		if strings.Contains(path, "proof-set") || strings.Contains(path, "st-brigid") || strings.Contains(path, "football") {
			t.Errorf("asked %s", path)
		}
	}
	releases := service.WithPhotos([]CoinRelease{
		{Country: "IE", Title: "Maeve Binchy", FaceValue: 15, From: "2026-10", ImageURL: "numista"},
		{Country: "IE", Title: "50 Years of U2", FaceValue: 2, From: "2026-10", ImageURL: ""},
		{Country: "IE", Title: "Irish Presidency of the Council of the EU", FaceValue: 2, From: "2026-07",
			ImageURL: "https://www.ecb.europa.eu/euro/coins/comm/shared/img/2026/ie.jpg"},
	}, nil)
	for i, photo := range []string{irelandTestPhoto("v/z/vz_ierland_-_maeve_binchy_-_2026.png"), irelandTestPhoto("u/2/u2_-_2_euro_-_vz.png"),
		"https://www.ecb.europa.eu/euro/coins/comm/shared/img/2026/ie.jpg"} {
		if releases[i].ImageURL != photo {
			t.Errorf("%s: photo %q, want %q", releases[i].Title, releases[i].ImageURL, photo)
		}
	}
}

// --- Australia ---

func australiaTestCard(picture, alt, name, subtitle string) string {
	return `<div class="field__item"><div class="outer-card h-100">
  <div class="card h-100 paragraph paragraph--type--card paragraph--view-mode--default">
    <div class="field field--name-field-hero-image field__item">  <img loading="lazy" src="/sites/default/files/styles/news_hero_image_landing_page/public/` + picture + `?itok=vyvOhSOp" width="400" height="300" alt="` + alt + `" class="image-style-news-hero-image-landing-page" />
</div>
    <div class="card-body">
      <h2 class="card-title">` + name + `</h2>
      <p class="card-subtitle">` + subtitle + `</p>
    </div>
    <div class="card-footer card-body-detached"><div class="button-link"><a href="/about-us/whats-new/x" role="button" class="btn">Find Out More</a></div></div>
  </div>
</div></div>`
}

var australiaTestPages = map[string][]byte{
	"/collect/check-your-change": []byte(`<main><p>Be on the lookout for some of this year's releases below.</p>
<div class="field__item"><hr class="purple"><h1>2026 Coins</h1></div>` +
		australiaTestCard("2026-02/blog-2026-02-27-mob-of-six-circ-announcement.jpg", "Check Your Change: Special $1 Coin with 6 Kangaroos Now Available", "$1 Coin: Mob of Six Roos", "Circulating Coin") +
		australiaTestCard("2026-04/blog-2026-dawn-service-circ-release.jpg", "2026 $2 Circulating Coin Dawn Service", "$2 Coin: Dawn Service", "Circulating Coin") +
		australiaTestCard("2026-05/blog-2026-05-03-bluey-2-till-coins.jpg", "Bluey and Bingo $2 till coins", "$2 Coins: Bingo and Bluey", "Australia Post Till Coin") +
		australiaTestCard("2026-10/Aussie%20Inventions_Till%20Coin.jpg", "$2 newsXpress exclusive till coin celebrating the Bright Ideas coin collection. ", "$2 Coin: Bright Ideas", "newsXpress Till Coin") +
		australiaTestCard("2026-11/OAOC_Till%20Coin.jpg", "2026 $2 Our Animals, Our Country Australia Post till coin.", "$2 Coin: Our Animals, Our Country", "Australia Post Till Coin") +
		australiaTestCard("2026-10/Last%20Post_Till%20Coin.jpg", "2026 $2 Circulating The Last Post coin.", "$2 Coin: The Last Post", "Circulating Coin") +
		`<div class="field__item"><hr class="purple"><h1>2025 Coins</h1></div>` +
		australiaTestCard("2026-10/Poppy%20Wreath_Till%20Coin.jpg", "2025 $2 coloured circulating coin commemorating 80 Years On: Remembering the Second World War.", "$2 Coin: 80 Years On - Remembering the Second World War", "Circulating Coin") +
		australiaTestCard("2026-10/Aus%20Open_Till%20Coins_Combined.jpg", "2025 $2 Australian Open Till coins Men and Women till coins.", "$2 Coins: Australian Open Men&#039;s and Women&#039;s", "Australia Post Till Coin") +
		australiaTestCard("2026-10/Torres%20Islands_Till%20Coin.jpg", "2025 $2 coloured 30th Anniversary of Torres Strait Islander Flag circulating coin.", "$2 Coin: 30th Anniversary of Torres Strait Islander Flag", "Circulating Coin") +
		australiaTestCard("2026-10/Wattle_Till%20Coin.jpg", "2024 $1 Wattle circulating coin.", "$1 Coin: Wattle", "Circulating Coin") +
		australiaTestCard("2026-10/Unity_Till%20Coin.jpg", "Unity 50c circulating coin.", "50c Coin: Unity", "Circulating Coin") +
		`<div class="field__item"><hr class="purple"><h1>2024 Coins</h1></div>` +
		australiaTestCard("2024-10/Olympics_Till%20Coin.jpg", "2024 $2 Olympics till coin.", "$2 Coin: Olympics", "Circulating Coin") +
		`<h2>More Circulating Currency</h2><p>1966-2024 Explore our past circulating coins</p></main>`),
}

func TestAustraliaPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewAustraliaPhotoService, australiaTestPages)
	coins, _ := service.Coins()
	const photos = "https://www.ramint.gov.au/sites/default/files/"
	want := "Bright Ideas|2026|2|base|[bright ideas]|" + photos + "2026-10/Aussie%20Inventions_Till%20Coin.jpg\n" +
		"Our Animals, Our Country|2026|2|base|[our animals country]|" + photos + "2026-11/OAOC_Till%20Coin.jpg\n" +
		"The Last Post|2026|2|base|[last post]|" + photos + "2026-10/Last%20Post_Till%20Coin.jpg\n" +
		"80 Years On - Remembering the Second World War|2025|2|base|[years remembering second world war wwii]|" + photos + "2026-10/Poppy%20Wreath_Till%20Coin.jpg\n" +
		"30th Anniversary of Torres Strait Islander Flag|2025|2|base|[anniversary torres strait islander flag]|" + photos + "2026-10/Torres%20Islands_Till%20Coin.jpg\n" +
		"Unity|2025|0.5|base|[unity]|" + photos + "2026-10/Unity_Till%20Coin.jpg"
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	if len(client.asked) != 1 {
		t.Errorf("asked %v", client.asked)
	}
	releases := service.WithPhotos([]CoinRelease{
		{Country: "AU", Title: "Remembrance Day - The Last Post", FaceValue: 2, From: "2026-10", ImageURL: "numista"},
		{Country: "AU", Title: "Remembrance Day - 80 Years WWII", FaceValue: 2, From: "2025-11", ImageURL: "numista"},
		{Country: "AU", Title: "Our Animals, Our Country - Jurrgubadi", FaceValue: 2, From: "2026-11"},
		{Country: "AU", Title: "Bright Ideas; Australian Inventions", FaceValue: 2, From: "2026-10"},
		{Country: "AU", Title: "30 Yrs of the Torres Strait Islander Flag", FaceValue: 2, From: "2025-08", ImageURL: "numista"},
		// Pictured with a background, two at once, or not at all.
		{Country: "AU", Title: "Lest We Forget - Dawn Service", FaceValue: 2, From: "2026-04", ImageURL: "numista"},
		{Country: "AU", Title: "Bluey; Bingo Hooray - Coloured", FaceValue: 2, From: "2026-05", ImageURL: "numista"},
		{Country: "AU", Title: "2025 Australian Open Women's Tennis; Blue", FaceValue: 2, From: "2025-01", ImageURL: "numista"},
		{Country: "AU", Title: "Hickory Dickory Watch", FaceValue: 2, From: "2025-09", ImageURL: "numista"},
		// Another year's, another face value's, another country's.
		{Country: "AU", Title: "The Last Post", FaceValue: 2, From: "2025-10", ImageURL: "numista"},
		{Country: "AU", Title: "The Last Post", FaceValue: 1, From: "2026-10", ImageURL: "numista"},
		{Country: "NZ", Title: "The Last Post", FaceValue: 2, From: "2026-10", ImageURL: "numista"},
	}, nil)
	got := []string{}
	for _, release := range releases {
		got = append(got, strings.TrimPrefix(release.ImageURL, photos))
	}
	if want := "2026-10/Last%20Post_Till%20Coin.jpg 2026-10/Poppy%20Wreath_Till%20Coin.jpg 2026-11/OAOC_Till%20Coin.jpg " +
		"2026-10/Aussie%20Inventions_Till%20Coin.jpg 2026-10/Torres%20Islands_Till%20Coin.jpg " +
		"numista numista numista numista numista numista numista"; strings.Join(got, " ") != want {
		t.Errorf("photos %v", got)
	}
}

// --- Belgium ---

func belgiumTestRow(month, value, theme, quality string) string {
	return `<tr><td height="19">` + month + `</td><td>` + value + `</td><td>` + theme + `</td><td>` + quality + `</td><td>Bi-colour</td><td>4.000</td></tr>`
}

func belgiumTestYear(year string, rows ...string) string {
	return `<li><h3 data-aria-accordion-heading
      >
    ` + year + `
  </h3>
  <div data-aria-accordion-panel>
    <table cellpadding="0" cellspacing="0" width="1027"><thead><tr><th height="22" scope="col">Issue date</th><th scope="col">Denomination</th><th scope="col">Theme</th></tr></thead><tbody>` +
		strings.Join(rows, "") + `</tbody></table>
  </div>
</li>`
}

func belgiumTestNews(heading, picture string) string {
	item := `<h3>` + heading + `</h3><p>The Royal Mint of Belgium presented its new coin.</p>`
	if picture != "" {
		item += `<div class="media media--type-image media--view-mode-embed-entity"><img loading="lazy" src="/sites/default/files/styles/embedded_image_large/public/media/images/` + picture + `" width="960" height="523" alt class="image-style--embedded-image-large"></div>`
	}
	return item
}

var belgiumTestPages = map[string][]byte{
	"/en/royal-mint-belgium": []byte(`<main><h1>Royal Mint of Belgium</h1><h2>Official coins of the Royal Mint of Belgium</h2><ul>` +
		belgiumTestYear("2026",
			belgiumTestRow("June", "2&nbsp;½ euro", "World Hockey Championship in Belgium and the Netherlands", "BU"),
			belgiumTestRow("June", "2 euro", "100 years of the National Railway Company of Belgium (NMBS/SNCB)", "BU"),
			belgiumTestRow("June", "2 euro", "100 years of the National Railway Company of Belgium (NMBS/SNCB)", "Proof"),
			belgiumTestRow("September", "2 euro", "50 years of the National Geographic Institute and 200 years of the Royal Observatory of Belgium", "BU"),
			belgiumTestRow("September", "2 euro", "50 years of the National Geographic Institute and 200 years of the Royal Observatory of Belgium", "Reverse-Proof"),
			belgiumTestRow("October", "12&nbsp;½ euro", "25th birthday of Crown Princess Elisabeth", "Proof")) +
		belgiumTestYear("2025",
			belgiumTestRow("January", "2 euro", "90 years of the National Lottery", "BU"),
			belgiumTestRow("June", "2 euro", "Circuit de Spa-Francorchamps", "BU")) +
		`</ul><h2>Discover our latest news</h2>` +
		belgiumTestNews("A gold coin for the 25th birthday of the princess Elisabeth - 29/10/26", "Pi%C3%A8ce%20princesse%20Elisabeth.png?itok=d1ZHkbmj") +
		belgiumTestNews("A new commemorative coin of 2 EUR for the IGN (National Geographic Institute) and the Royal Observatory", "pi%C3%A8ce%202%20euros%20ORB%20et%20IGN.png?itok=vBc6xxVB") +
		// Photos of the launches: JPEGs.
		belgiumTestNews("Celebrating the 100th anniversary of SNCB, the Belgian railways company, on a coin of 2 EUR", "Foto-11_0.jpg?itok=Xs8ng3E5") +
		belgiumTestNews("Spa-Francorchamps on a 2-Euro coin", "Photo%20pi%C3%A8ce%20spa.jpg?itok=-JHLaMH1") +
		belgiumTestNews("A new 2-euro coin in honour of the National Lottery", "") +
		`<h2>Need help?</h2><h3>Contact us !</h3></main>`),
}

func TestBelgiumPhotoService_Reads(t *testing.T) {
	service, client := readBankCoins(t, NewBelgiumPhotoService, belgiumTestPages)
	coins, _ := service.Coins()
	const photo = "https://fin.belgium.be/sites/default/files/styles/embedded_image_large/public/media/images/pi%C3%A8ce%202%20euros%20ORB%20et%20IGN.png?itok=vBc6xxVB"
	// Only the €2 coin pictured alone, with the year and theme of the table.
	want := "50 years of the National Geographic Institute and 200 years of the Royal Observatory of Belgium|2026|2|base|[years national geographic institute royal observatory belgium]|" + photo
	if describeBankCoins(coins) != want {
		t.Fatalf("coins =\n%s", describeBankCoins(coins))
	}
	if len(client.asked) != 1 {
		t.Errorf("asked %v", client.asked)
	}
	ecb := ecbBaseURL + "/euro/coins/comm/html/comm_2026/Belgium_resize540p.jpg"
	releases := service.WithPhotos([]CoinRelease{
		{Country: "BE", Title: "NGI & Royal Observatory", FaceValue: 2, From: "2026-01", To: "2026-12", ImageURL: "numista"},
		// The ECB's photo stays.
		{Country: "BE", Title: "The 100th anniversary of the National Railway Company of Belgium (NMBS/SNCB)", FaceValue: 2, From: "2026-06", ImageURL: ecb},
		// Pictured on an easel only.
		{Country: "BE", Title: "Circuit de Spa-Francorchamps", FaceValue: 2, From: "2025-06", ImageURL: "numista"},
		// Another year's, another face value's, another country's.
		{Country: "BE", Title: "NGI & Royal Observatory", FaceValue: 2, From: "2025-01", To: "2025-12", ImageURL: "numista"},
		{Country: "BE", Title: "NGI & Royal Observatory", FaceValue: 5, From: "2026-01", To: "2026-12", ImageURL: "numista"},
		{Country: "NL", Title: "NGI & Royal Observatory", FaceValue: 2, From: "2026-01", To: "2026-12", ImageURL: "numista"},
	}, nil)
	got := []string{}
	for _, release := range releases {
		got = append(got, release.ImageURL)
	}
	if want := []string{photo, ecb, "numista", "numista", "numista", "numista"}; !slices.Equal(got, want) {
		t.Errorf("photos %v", got)
	}
}
