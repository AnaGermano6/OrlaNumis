package services

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// mnbVariants is the MNB's page of commemorative versions, a row a coin:
// the photo of each side and the sentence that says it.
func mnbVariants(rows ...[3]string) []byte {
	page := `<table><tbody><tr><td><strong>Hátlap</strong></td><td><strong>Előlap</strong></td><td><strong>Leírás</strong></td></tr>`
	for _, row := range rows {
		page += fmt.Sprintf(`<tr><td><img style="display: block;" src="/i/%s.png" alt="" width="300px" /></td><td><img style="display: block;" src="/i/%s.png" alt="" width="300px" /></td><td><a href="https://www.mnb.hu/x">%s</a></td></tr>`, row[0], row[1], row[2])
	}
	return []byte(page + `</tbody></table>`)
}

var mnbRows = [][3]string{
	{"ii-rakoczi-ferenc-50-ft-nevertekes-oldal", "ii-rakoczi-ferenc-50-ft-tematikus-oldal", "II. R&#225;k&#243;czi Ferenc sz&#252;let&#233;s&#233;nek 350. &#233;vfordul&#243;ja alkalm&#225;b&#243;l a Magyar Nemzeti Bank 50 Ft-os forgalmi&#233;rme-eml&#233;kv&#225;ltozatot bocs&#225;tott ki 2026. m&#225;rcius 27-&#233;n 1 milli&#243; p&#233;ld&#225;nyban."},
	{"nagy-laszlo-100-nevertekes-oldal", "nagy-laszlo-100-tematikai-oldal", "Nagy L&#225;szl&#243; sz&#252;let&#233;s&#233;nek 100. &#233;vfordul&#243;ja alkalm&#225;b&#243;l a Magyar Nemzeti Bank a 100 forintos forgalmi&#233;rme eml&#233;kv&#225;ltozat&#225;t bocs&#225;totta ki 2025. j&#250;lius 17-&#233;n 1 milli&#243; p&#233;ld&#225;nyban."},
	// The reverse first, the design second, without saying which.
	{"mnb-100-ft-rv", "mnb-100-ft-av", "A Magyar Nemzeti Bank, alap&#237;t&#225;s&#225;nak 100. &#233;vfordul&#243;ja alkalm&#225;b&#243;l 100 forintos forgalmi&#233;rme-eml&#233;kv&#225;ltozatot bocs&#225;tott ki 2024. m&#225;jus 16-&#225;n 2 milli&#243; p&#233;ld&#225;nyban."},
	// Six coins of one year and value.
	{"5-ft-1-rv", "5-ft-1-av", "A forint bevezet&#233;s&#233;nek 75. &#233;vfordul&#243;ja alkalm&#225;b&#243;l az 5 forintos forgalmi &#233;rme hatf&#233;le eml&#233;kv&#225;ltozat&#225;t bocs&#225;totta ki 2021. augusztus 2-&#225;n."},
	{"5-ft-2-rv", "5-ft-2-av", "Az 5 forintos forgalmi &#233;rme m&#225;sodik eml&#233;kv&#225;ltozata, 2021. augusztus 2-&#225;n."},
}

// The MNB's page gives each coin's design, face value and year of issue.
func TestParseMNBVariants(t *testing.T) {
	coins := ParseMNBVariants(mnbVariants(mnbRows...))
	got := []string{}
	for _, coin := range coins {
		got = append(got, fmt.Sprintf("%d %g %s", coin.Year, coin.Value, coin.Reverse))
	}
	want := []string{
		"2026 50 https://www.mnb.hu/i/ii-rakoczi-ferenc-50-ft-tematikus-oldal.inbox400x400.png",
		"2025 100 https://www.mnb.hu/i/nagy-laszlo-100-tematikai-oldal.inbox400x400.png",
		"2024 100 https://www.mnb.hu/i/mnb-100-ft-av.inbox400x400.png",
		"2021 5 https://www.mnb.hu/i/5-ft-1-av.inbox400x400.png",
		"2021 5 https://www.mnb.hu/i/5-ft-2-av.inbox400x400.png",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
}

// Hungary's releases get the photo of the only coin of their year and
// value; none where there are several, nor for another country's.
func TestWithMNBPhotos(t *testing.T) {
	coins := ParseMNBVariants(mnbVariants(mnbRows...))
	releases := withMNBPhotos([]CoinRelease{
		{Country: "HU", Title: "Ferenc Rákóczi II", FaceValue: 50, From: "2026-01", ImageURL: "numista"},
		{Country: "HU", Title: "László Nagy", FaceValue: 100, From: "2025-01", ImageURL: "numista"},
		{Country: "HU", Title: "75 Years of the Forint", FaceValue: 5, From: "2021-01", ImageURL: "numista"},
		{Country: "HU", Title: "Hungarian Academy of Sciences", FaceValue: 200, From: "2025-01", ImageURL: "numista"},
		{Country: "RO", Title: "Brâncuși", FaceValue: 50, From: "2026-01", ImageURL: "numista"},
	}, coins)
	want := []string{
		"https://www.mnb.hu/i/ii-rakoczi-ferenc-50-ft-tematikus-oldal.inbox400x400.png",
		"https://www.mnb.hu/i/nagy-laszlo-100-tematikai-oldal.inbox400x400.png",
		"numista", "numista", "numista",
	}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s: photo %q, want %q", release.Title, release.ImageURL, want[i])
		}
	}
}

// banxicoFIFA is Banxico's page of the World Cup's 20 pesos: the common
// obverse, then a section for each host city with its reverse.
var banxicoFIFA = []byte(`<h1>Copa Mundial de la FIFA 2026&trade;, organizada por M&eacute;xico-Estados Unidos-Canad&aacute;</h1>
<h2>Elementos comunes</h2><p>En circulaci&oacute;n a partir del: 13 de mayo de 2026.</p>
<p><img src="/multimedia/mon20C1_FIFA_anvComun.png" /></p>
<h2>Sede Ciudad de M&eacute;xico</h2><h3>Reverso</h3><p>El &Aacute;ngel de la Independencia.</p>
<p><img tag="{src}[/multimedia/mon20C1_FIFA-CDMX_rev.PNG].bm:linkurl" src="/multimedia/mon20C1_FIFA-CDMX_rev.PNG" /></p><h3>Cr&eacute;ditos</h3>
<h2>Sede Guadalajara</h2><h3>Reverso</h3><p><img src="/multimedia/mon20C1_FIFA-GDL_rev.PNG" /></p>
<h2>Sede Monterrey</h2><h3>Reverso</h3><p><img src="/multimedia/mon20C1_FIFA-MTY_rev.PNG" /></p>
<h2>M&eacute;xico</h2><h3>Reverso</h3><p><img src="/multimedia/mon20C1_FIFA-MX_rev.PNG" /></p>`)

// A page of one coin, in Latin-1 as Banxico writes them.
var banxicoColima = []byte("<title>Moneda de 20 pesos</title><h1>500 a\xf1os de la fundaci\xf3n de la primera Villa de Colima</h1>" +
	"<h2>Anverso</h2><p><img src=\"/multimedia/mon20_Colima_anv.png\" /></p><h2>Reverso</h2><p>En circulaci&oacute;n a partir del: 2 de febrero de 2023.</p>" +
	"<p><img src=\"/multimedia/mon20_Colima_rev.png\" /></p>")

const (
	banxicoFIFAPath   = "/billetes-y-monedas/moneda-20-pesos-c-reciente-00001.html"
	banxicoColimaPath = "/billetes-y-monedas/moneda-20-pesos-colima.html"
)

// Banxico's list links each page of coins once; a page of several coins
// gives each its section's name, one of a coin its title; both with the
// value their address says and the year they began to circulate.
func TestParseBanxico(t *testing.T) {
	list := []byte(`<a href="` + banxicoFIFAPath + `">Copa Mundial</a><a href="` + banxicoFIFAPath + `">Colima</a>` +
		`<a href="` + banxicoColimaPath + `">Colima</a><a href="/billetes-y-monedas/billete-20-pesos-conmemorat.html">Billete</a>`)
	if paths := ParseBanxicoList(list); strings.Join(paths, " ") != banxicoFIFAPath+" "+banxicoColimaPath {
		t.Fatalf("paths = %v", paths)
	}
	got := []string{}
	for _, coin := range append(ParseBanxicoCoin(banxicoFIFA, banxicoFIFAPath), ParseBanxicoCoin(banxicoColima, banxicoColimaPath)...) {
		got = append(got, fmt.Sprintf("%d %g %s %s", coin.Year, coin.Value, coin.Title, coin.Reverse))
	}
	want := []string{
		"2026 20 Ciudad de México https://www.banxico.org.mx/multimedia/mon20C1_FIFA-CDMX_rev.PNG",
		"2026 20 Guadalajara https://www.banxico.org.mx/multimedia/mon20C1_FIFA-GDL_rev.PNG",
		"2026 20 Monterrey https://www.banxico.org.mx/multimedia/mon20C1_FIFA-MTY_rev.PNG",
		"2026 20 México https://www.banxico.org.mx/multimedia/mon20C1_FIFA-MX_rev.PNG",
		"2023 20 500 años de la fundación de la primera Villa de Colima https://www.banxico.org.mx/multimedia/mon20_Colima_rev.png",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
	if coins := ParseBanxicoCoin([]byte(`<h1>Sin fecha</h1><img src="/multimedia/x_rev.png" />`), banxicoColimaPath); len(coins) != 0 {
		t.Fatalf("a page without its date = %+v", coins)
	}
}

// Mexico's releases get the photo of the coin of their year and value whose
// name their title says, the one with the most words of it; the only coin of
// their year and value whatever its name; none where two are named.
func TestWithBanxicoPhotos(t *testing.T) {
	coins := append(ParseBanxicoCoin(banxicoFIFA, banxicoFIFAPath), ParseBanxicoCoin(banxicoColima, banxicoColimaPath)...)
	coins = append(coins, mintShopCoin{Title: "Guadalajara", Year: 2027, Value: 20, Reverse: "gdl-2027"}, mintShopCoin{Title: "Sede Guadalajara", Year: 2027, Value: 20, Reverse: "gdl-again"})
	releases := withBanxicoPhotos([]CoinRelease{
		{Country: "MX", Title: "FIFA World Cup 2026 - Host Ciudad de Mexico", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
		{Country: "MX", Title: "Mexico", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
		{Country: "MX", Title: "Host Guadalajara", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
		{Country: "MX", Title: "FIFA World Cup 2026 - Host Monterrey", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
		{Country: "MX", Title: "500 Years of Colima", FaceValue: 20, From: "2023-01", ImageURL: "numista"},
		// Of another value, another country, or named by two coins.
		{Country: "MX", Title: "FIFA World Cup 2026 - Monterrey City", FaceValue: 10, From: "2026-01", ImageURL: "numista"},
		{Country: "HU", Title: "Monterrey", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
		{Country: "MX", Title: "Guadalajara", FaceValue: 20, From: "2027-01", ImageURL: "numista"},
		{Country: "MX", Title: "Tijuana", FaceValue: 20, From: "2026-01", ImageURL: "numista"},
	}, coins)
	want := []string{
		"https://www.banxico.org.mx/multimedia/mon20C1_FIFA-CDMX_rev.PNG",
		"https://www.banxico.org.mx/multimedia/mon20C1_FIFA-MX_rev.PNG",
		"https://www.banxico.org.mx/multimedia/mon20C1_FIFA-GDL_rev.PNG",
		"https://www.banxico.org.mx/multimedia/mon20C1_FIFA-MTY_rev.PNG",
		"https://www.banxico.org.mx/multimedia/mon20_Colima_rev.png",
		"numista", "numista", "numista", "numista",
	}
	for i, release := range releases {
		if release.ImageURL != want[i] {
			t.Errorf("%s %d: photo %q, want %q", release.Title, i, release.ImageURL, want[i])
		}
	}
}

// Both central banks are read in the background, then kept in the cache.
func TestCentralBankPhotoServices_ReadInTheBackground(t *testing.T) {
	cache := newTestRoyalMintCache(t)
	now := func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	mnb := NewMNBPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{mnbVariantsPath: mnbVariants(mnbRows[:2]...)}}, cache)
	mnb.now = now
	mnb.Coins()
	mnb.loads.Wait()
	if coins, version := mnb.Coins(); len(coins) != 2 || version != 1 {
		t.Fatalf("MNB coins = %+v, version %d", coins, version)
	}
	client := &fakeRoyalMintClient{pages: map[string][]byte{
		banxicoListPath:   []byte(`<a href="` + banxicoFIFAPath + `">a</a><a href="` + banxicoColimaPath + `">b</a>`),
		banxicoFIFAPath:   banxicoFIFA,
		banxicoColimaPath: banxicoColima,
	}}
	banxico := NewBanxicoPhotoService(client, cache)
	banxico.now = now
	banxico.Coins()
	banxico.loads.Wait()
	if coins, version := banxico.Coins(); len(coins) != 5 || version != 1 {
		t.Fatalf("Banxico coins = %+v, version %d", coins, version)
	}
	again := NewBanxicoPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{}}, cache)
	again.now = now
	again.Coins()
	again.loads.Wait()
	if coins, _ := again.Coins(); len(coins) != 5 {
		t.Fatalf("from the cache = %+v", coins)
	}
}
