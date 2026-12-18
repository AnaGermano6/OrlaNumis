package services

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// nbsPage is a coin's page on the NBS's site: its name, kind, the photos of
// both sides (each in several sizes) and its date of issue.
func nbsPage(title, kind, obverse, reverse, issued string) []byte {
	img := func(name string) string {
		base := "https://nbs.sk/wp-content/uploads/2026/03/" + name
		return fmt.Sprintf(`<img loading="lazy" width="1024" height="1024" src="%s-1024x1024.jpg" alt="" srcset="%s-1024x1024.jpg 1024w, %s-300x300.jpg 300w, %s-768x768.jpg 768w" sizes="auto">`, base, base, base, base)
	}
	return []byte(fmt.Sprintf(`<nav><a href="/en/">Collector coins</a></nav><h1 class="title">%s</h1><p>%s</p>%s%s
<h2>Coin details</h2><p><strong>Issuing date:</strong>&nbsp; %s</p>`, title, kind, img(obverse), img(reverse), issued))
}

const (
	nbsSiracka = "/en/banknotes-and-coins/euro-coins/collector-coins/100th-anniversary-of-the-birth-of-eva-siracka/"
	nbsMarmot  = "/en/banknotes-and-coins/euro-coins/collector-coins/fauna-and-flora-in-slovakia-the-alpine-marmot/"
	nbsMohacs  = "/en/banknotes-and-coins/euro-coins/collector-coins/500th-anniversary-of-the-battle-of-mohacs/"
	nbsOld     = "/en/banknotes-and-coins/euro-coins/collector-coins/150th-anniversary-of-the-birth-of-aurel-stodola/"
)

var nbsTestPages = map[string][]byte{
	nbsSiracka: nbsPage("100th anniversary of the birth of Eva Siracká", "€10 silver collector coin", "Siracka_A", "Siracka_R", "4 May 2026"),
	nbsMarmot:  nbsPage("Fauna and flora in Slovakia &#8211; the alpine marmot", "€5 base metal collector coin", "DSCF1260_A_svist_final", "DSCF1256_R_svist_final", "3 December 2026"),
	nbsMohacs:  nbsPage("500th anniversary of the Battle of Mohács", "€100 gold collector coin", "DSCF1132_A_Mohac", "DSCF1139_R_Mohac", "24 September 2026"),
	nbsOld:     nbsPage("150th anniversary of the birth of Aurel Stodola", "€10 silver collector coin", "SZM-10E-Aurel-Stodola-averz", "SZM-10E-Aurel-Stodola-reverz", "10 May 2009"),
}

func nbsPhoto(name string) string {
	return "https://nbs.sk/wp-content/uploads/2026/03/" + name + "-768x768.jpg"
}

// A sitemap's pages of collector coins in English that changed since then.
func TestParseNBSSitemaps(t *testing.T) {
	index := []byte(`<sitemapindex><sitemap><loc>https://nbs.sk/post-sitemap.xml</loc></sitemap>
<sitemap><loc>https://nbs.sk/page-sitemap.xml</loc></sitemap><sitemap><loc>https://nbs.sk/page-sitemap6.xml</loc></sitemap></sitemapindex>`)
	if sitemaps := ParseNBSSitemapIndex(index); strings.Join(sitemaps, " ") != "/page-sitemap.xml /page-sitemap6.xml" {
		t.Fatalf("sitemaps = %v", sitemaps)
	}
	sitemap := []byte(`<urlset>
<url><loc>https://nbs.sk` + nbsSiracka + `</loc><lastmod>2026-04-27T08:00:00+00:00</lastmod></url>
<url><loc>https://nbs.sk` + nbsOld + `</loc><lastmod>2022-11-14T08:00:00+00:00</lastmod></url>
<url><loc>https://nbs.sk/bankovky-a-mince/eurove-mince/zberatelske/100-vyrocie-narodenia-evy-sirackej/</loc><lastmod>2026-04-27</lastmod></url>
<url><loc>https://nbs.sk` + nbsMarmot + `</loc></url>
</urlset>`)
	if pages := ParseNBSCoinPages(sitemap, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)); strings.Join(pages, " ") != nbsSiracka+" "+nbsMarmot {
		t.Fatalf("pages = %v", pages)
	}
}

// A coin's page gives its name, year, value, metal, words and the photo of
// its reverse, 768 pixels square.
func TestParseNBSCoin(t *testing.T) {
	got := []string{}
	for _, path := range []string{nbsSiracka, nbsMarmot, nbsMohacs} {
		coin := ParseNBSCoin(nbsTestPages[path], path)
		got = append(got, fmt.Sprintf("%s|%d|%g|%s|%v|%s", coin.Title, coin.Year, coin.Value, coin.Metal, coin.Words, coin.Reverse))
	}
	want := []string{
		"100th anniversary of the birth of Eva Siracká|2026|10|silver|[anniversary birth eva siracka]|" + nbsPhoto("Siracka_R"),
		"Fauna and flora in Slovakia – the alpine marmot|2026|5|base|[fauna flora slovakia alpine marmot]|" + nbsPhoto("DSCF1256_R_svist_final"),
		"500th anniversary of the Battle of Mohács|2026|100|gold|[anniversary battle mohacs]|" + nbsPhoto("DSCF1139_R_Mohac"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("coins =\n%s", strings.Join(got, "\n"))
	}
	if coin := ParseNBSCoin([]byte(`<h1>Collector coins</h1><p>Upcoming issues</p>`), "/x/"); coin.Reverse != "" {
		t.Fatalf("a page of no coin = %+v", coin)
	}
}

// The pages are read from the sitemaps, each once; the coins of this year
// and the last are kept, in the cache too.
func TestNBSPhotoService_ReadsInTheBackground(t *testing.T) {
	entry := func(path, changed string) string {
		return `<url><loc>https://nbs.sk` + path + `</loc><lastmod>` + changed + `</lastmod></url>`
	}
	pages := map[string][]byte{
		nbsSitemapPath:       []byte(`<sitemap><loc>https://nbs.sk/page-sitemap5.xml</loc></sitemap><sitemap><loc>https://nbs.sk/page-sitemap6.xml</loc></sitemap>`),
		"/page-sitemap5.xml": []byte(entry(nbsSiracka, "2026-04-27") + entry(nbsOld, "2025-03-01")),
		"/page-sitemap6.xml": []byte(entry(nbsMarmot, "2026-11-25") + entry(nbsMohacs, "2024-01-01")),
	}
	for path, page := range nbsTestPages {
		pages[path] = page
	}
	client := &fakeRoyalMintClient{pages: pages}
	cache := newTestRoyalMintCache(t)
	service := NewNBSPhotoService(client, cache)
	service.now = func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }
	service.Coins()
	service.loads.Wait()
	// Stodola's page changed last year, but the coin is of 2009; Mohács's
	// page has not changed since 2024.
	if coins, version := service.Coins(); len(coins) != 2 || version != 1 || len(client.asked) != 6 {
		t.Fatalf("coins = %+v, version %d, asked %v", coins, version, client.asked)
	}
	release := func(title string, value float64) CoinRelease {
		return CoinRelease{Country: "SK", Title: title, FaceValue: value, From: "2026-01", ImageURL: "numista"}
	}
	releases := service.WithPhotos([]CoinRelease{release("Eva Siracká", 10), release("The Alpine Marmot", 5), release("Ivan Krasko", 10)}, nil)
	if releases[0].ImageURL != nbsPhoto("Siracka_R") || releases[1].ImageURL != nbsPhoto("DSCF1256_R_svist_final") || releases[2].ImageURL != "numista" {
		t.Fatalf("releases = %+v", releases)
	}
	again := NewNBSPhotoService(&fakeRoyalMintClient{pages: map[string][]byte{}}, cache)
	again.now = service.now
	again.Coins()
	again.loads.Wait()
	if coins, _ := again.Coins(); len(coins) != 2 {
		t.Fatalf("from the cache = %+v", coins)
	}
}
