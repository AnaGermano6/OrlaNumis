package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

type fakeCommonsClient struct {
	responses map[string]string
	err       error
	queries   []string
}

func (f *fakeCommonsClient) SearchFiles(_ context.Context, query string, _ int) ([]byte, error) {
	f.queries = append(f.queries, query)
	if f.err != nil {
		return nil, f.err
	}
	if body, ok := f.responses[query]; ok {
		return []byte(body), nil
	}
	return []byte(`{"batchcomplete": true}`), nil
}

// Shaped like a real formatversion=2 response; values are made up.
const testCommonsResponse = `{"query": {"pages": [
	{"title": "File:Catalogue of coins.pdf", "index": 1, "imageinfo": [{"mime": "application/pdf", "url": "https://upload.wikimedia.org/wikipedia/commons/a/aa/Catalogue.pdf"}]},
	{"title": "File:50 Escudos 1968 reverse.jpg", "index": 3, "imageinfo": [{"mime": "image/jpeg",
		"url": "https://upload.wikimedia.org/wikipedia/commons/b/bb/Rev.jpg", "thumburl": "https://upload.wikimedia.org/wikipedia/commons/thumb/b/bb/Rev.jpg/400px-Rev.jpg",
		"descriptionurl": "https://commons.wikimedia.org/wiki/File:Rev.jpg",
		"extmetadata": {"Artist": {"value": "<a href=\"//commons.wikimedia.org/wiki/User:Jane\" title=\"User:Jane\">Jane &amp; Co</a>"}, "LicenseShortName": {"value": "CC BY-SA 4.0"}}}]},
	{"title": "File:50 Escudos 1968 obverse.png", "index": 2, "imageinfo": [{"mime": "image/png",
		"url": "https://upload.wikimedia.org/wikipedia/commons/c/cc/Obv.png",
		"descriptionurl": "//commons.wikimedia.org/wiki/File:Obv.png",
		"extmetadata": {"LicenseShortName": {"value": "CC0"}}}]}
]}}`

func newPhotoSearchFixture() (*CoinPhotoSearchService, *fakeCommonsClient, *fakeNumistaCatalogClient) {
	catalog, _, numista, store := newCatalogFixture()
	_, _, _, clock := newMarketValueFixture()
	commons := &fakeCommonsClient{responses: map[string]string{"50 Escudos 1968 filetype:bitmap": testCommonsResponse}}
	return NewCoinPhotoSearchService(catalog, commons, NewNumistaResponseCache(store, clock, nil)), commons, numista
}

func TestCoinPhotoSearch_CombinesNumistaAndCommonsWithCredit(t *testing.T) {
	svc, commons, _ := newPhotoSearchFixture()

	got := svc.Search(context.Background(), "  50 Escudos   1968 ", 2933, "pt")

	if got.Status != models.NumistaDataStatusOK || got.Query != "50 Escudos 1968" || len(got.Photos) != 3 {
		t.Fatalf("got %+v", got)
	}
	numista := got.Photos[0]
	if numista.Source != models.CoinPhotoSourceNumista || numista.Side != "obverse" || numista.ImageURL != "https://en.numista.com/photos/a-original.jpg" || numista.Author != "Ana Example" {
		t.Fatalf("numista photo = %+v", numista)
	}
	obverse, reverse := got.Photos[1], got.Photos[2]
	if obverse.Title != "50 Escudos 1968 obverse" || obverse.License != "CC0" || obverse.Thumbnail != obverse.ImageURL || obverse.PageURL != "https://commons.wikimedia.org/wiki/File:Obv.png" {
		t.Fatalf("commons photos are not in search order or lack fields: %+v", obverse)
	}
	if reverse.Author != "Jane & Co" || reverse.License != "CC BY-SA 4.0" || !strings.HasSuffix(reverse.Thumbnail, "400px-Rev.jpg") {
		t.Fatalf("credit not cleaned: %+v", reverse)
	}

	svc.Search(context.Background(), "50 escudos 1968", 0, "pt")
	if len(commons.queries) != 1 {
		t.Fatalf("repeated search must be cached, got %v", commons.queries)
	}
}

func TestCoinPhotoSearch_RetriesWithoutPunctuationAndReportsFailures(t *testing.T) {
	svc, commons, _ := newPhotoSearchFixture()
	commons.responses["Semis Augustus Gaius Caesar filetype:bitmap"] = testCommonsResponse

	got := svc.Search(context.Background(), "Semis - Augustus (Gaius Caesar)", 0, "en")
	if len(got.Photos) != 2 || strings.Join(commons.queries, "|") != "Semis - Augustus (Gaius Caesar) filetype:bitmap|Semis Augustus Gaius Caesar filetype:bitmap" {
		t.Fatalf("photos = %d, queries = %v", len(got.Photos), commons.queries)
	}

	failing, failingCommons, _ := newPhotoSearchFixture()
	failingCommons.err = errors.New("offline")
	if result := failing.Search(context.Background(), "denarius", 0, "en"); result.Status != models.NumistaDataStatusUnavailable || len(result.Photos) != 0 {
		t.Fatalf("offline without Numista photos: %+v", result)
	}
	if result := failing.Search(context.Background(), "denarius", 2933, "en"); result.Status != models.NumistaDataStatusOK || len(result.Photos) != 1 {
		t.Fatalf("offline with Numista photos keeps them: %+v", result)
	}
}

func TestPlainText(t *testing.T) {
	if got := plainText(`<span>Foto: <b>José</b>&nbsp;Silva</span>`, 200); got != "Foto: José Silva" {
		t.Fatalf("plainText = %q", got)
	}
	if got := plainText(strings.Repeat("a", 10), 5); got != "aaaa…" {
		t.Fatalf("plainText truncation = %q", got)
	}
}

// A €2 commemorative's ECB image comes first; a regular €2 coin, a coin of
// another denomination or one without a year gets none.
func TestCoinPhotoSearch_AddsTheECBImageOfACommemorative(t *testing.T) {
	svc, _, _ := newPhotoSearchFixture()
	ecb := newTestEcbService(t, &fakeECBCoinsClient{page: ecb2022Page(t)})
	svc.WithECB(ecb)
	ctx := context.Background()

	got := svc.SearchCoin(ctx, CoinPhotoQuery{Year: 2022, Country: "Alemanha", Denomination: "2 euro", Subject: "Bundesländer – Thuringia", Lang: "pt"})
	if len(got.Photos) != 1 || got.Photos[0].Source != models.CoinPhotoSourceECB || got.Photos[0].Match != models.CoinPhotoMatchExact {
		t.Fatalf("commemorative = %+v", got.Photos)
	}
	for _, query := range []CoinPhotoQuery{
		{Year: 2022, Country: "Alemanha", Denomination: "2 euro"},
		{Year: 2022, Country: "Alemanha", Denomination: "5 euro", Subject: "Turíngia"},
		{Year: 2022, Country: "Alemanha", Denomination: "2 cêntimos de euro", Subject: "Turíngia"},
		{Country: "Alemanha", Denomination: "2 euro", Subject: "Turíngia"},
	} {
		if got := svc.SearchCoin(ctx, query); len(got.Photos) != 0 {
			t.Fatalf("%+v = %+v", query, got.Photos)
		}
	}
}

// Commons is searched in English first, as it names coin photos, with the
// year and then without it, then for the text typed; images only.
func TestCommonsPhotoQueries(t *testing.T) {
	coin := CoinPhotoQuery{Query: "200 liras 1995 – San Marino", Year: 1995, Country: "San Marino", Denomination: "200 liras"}
	want := []string{
		`deepcat:"Coins of San Marino" 200 lire 1995 filetype:bitmap`,
		`deepcat:"Coins of San Marino" 200 lire filetype:bitmap`,
		"200 lire San Marino 1995 coin filetype:bitmap",
		"200 lire San Marino coin filetype:bitmap",
		"200 liras 1995 – San Marino filetype:bitmap",
		"200 liras 1995 San Marino filetype:bitmap",
	}
	if got := commonsPhotoQueries(coin); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("queries = %q", got)
	}
	banknote := CoinPhotoQuery{Query: "20 escudos", Country: "Angola", Denomination: "20 escudos", Banknote: true}
	if got := commonsPhotoQueries(banknote); strings.Join(got, "|") != `deepcat:"Banknotes of Angola" 20 escudos filetype:bitmap|20 escudos Angola banknote filetype:bitmap|20 escudos filetype:bitmap` {
		t.Fatalf("banknote without a year = %q", got)
	}
	if got := commonsPhotoQueries(CoinPhotoQuery{Query: "Angola 1969 coin"}); strings.Join(got, "|") != "Angola 1969 coin filetype:bitmap" {
		t.Fatalf("text only = %q", got)
	}
	// Commons names some countries' categories with "the".
	uk := commonsPhotoQueries(CoinPhotoQuery{Country: "United Kingdom", Denomination: "20 pence"})
	if uk[0] != `deepcat:"Coins of the United Kingdom" 20 pence filetype:bitmap` {
		t.Fatalf("United Kingdom = %q", uk)
	}
}

// A Commons photo is kept only when it shows a coin of the coin's country,
// of its denomination or year; never one that shows a coin for scale.
func TestCommonsRelevance(t *testing.T) {
	southAfrica := CoinPhotoQuery{Query: "5 cêntimos 1984 – África do Sul", Year: 1984, Country: "South Africa", Denomination: "5 cêntimos"}
	austria := CoinPhotoQuery{Query: "5 euro 2021 – Pequeno milagre", Year: 2021, Country: "Austria", Denomination: "5 euro"}
	photo := func(title, categories string) models.CoinPhotoCandidate {
		return models.CoinPhotoCandidate{Title: title, Categories: categories}
	}
	for _, c := range []struct {
		coin  CoinPhotoQuery
		photo models.CoinPhotoCandidate
		keep  bool
		score int
	}{
		{southAfrica, photo("Colosseum in Rome", "Colosseum|Ancient Roman amphitheatres"), false, 0},
		{southAfrica, photo("South Africa 5 cents 1984 reverse", "Coins of South Africa"), true, 6},
		{southAfrica, photo("1962 South African 10 Cent Coin", "Coins of South Africa"), false, 0},
		{austria, photo("Drahtreifen-23-622", "Images with coins to indicate scale|Bicycle tires"), false, 0},
		{austria, photo("5-Euro Karajan", "Commemorative coins of Austria|Silver coins"), true, 4},
		{austria, photo("5€ Österreich 2021 Küken", "Euro coins of Austria"), true, 6},
		{austria, photo("Neujahrsmünze 2018", "Commemorative Euro coins of Austria"), false, 0},
		{CoinPhotoQuery{Query: "bicycle"}, photo("Drahtreifen", "Images with coins to indicate scale"), false, 0},
		{CoinPhotoQuery{Query: "denarius"}, photo("Colosseum", "Colosseum"), true, 0},
	} {
		keep, score := commonsRelevance(c.coin, c.photo)
		if keep != c.keep || score != c.score {
			t.Errorf("%q: keep %v score %d, want %v %d", c.photo.Title, keep, score, c.keep, c.score)
		}
	}
	if !denominationPattern("2.5 escudos").MatchString(foldASCII("Portugal 2,5 escudos 1969")) {
		t.Error("2,5 escudos is 2.5 escudos")
	}
}

func TestEnglishDenomination(t *testing.T) {
	for denomination, want := range map[string]string{
		"200 liras":           "200 lire",
		"2,5 escudos":         "2.5 escudos",
		"7½ euro":             "7.5 euro",
		"½ rúpia":             "0.5 rupee",
		"10.000 reis":         "10000 reis",
		"10 cêntimos de euro": "10 euro cent",
		"1 penny novo":        "1 new penny",
		"5 Xelins":            "5 shillings",
		"1 Dólar":             "1 dollar",
		"5 kopiyok":           "5 kopiyok",
		"Two pounds":          "Two pounds",
		"":                    "",
	} {
		if got := englishDenomination(denomination); got != want {
			t.Errorf("englishDenomination(%q) = %q, want %q", denomination, got, want)
		}
	}
}

// The Commons photos of every search are kept in their order, once each; the
// search is unavailable only when Commons failed and nothing was found.
func TestCoinPhotoSearch_SearchesCommonsInEnglishFirst(t *testing.T) {
	svc, commons, _ := newPhotoSearchFixture()
	commons.responses[`deepcat:"Coins of Ukraine" 5 kopiyok 1992 filetype:bitmap`] = ukraineCommonsResponse
	commons.responses["5 kopiyok Ukraine coin filetype:bitmap"] = ukraineCommonsResponse

	got := svc.SearchCoin(context.Background(), CoinPhotoQuery{Query: "5 kopiyok 1992 – Ucrânia", Year: 1992, Country: "Ukraine", Denomination: "5 kopiyok"})
	// The photo for scale is left out; the 5 kopiyok of 1992 comes before
	// the 5 kopiyok of another year, and before the 25 kopiyok of 1992.
	titles := []string{}
	for _, photo := range got.Photos {
		titles = append(titles, photo.Title)
	}
	if got.Status != models.NumistaDataStatusOK || strings.Join(titles, "|") != "Ukraine 5 kopiyok 1992|5-kopiyok-Ukraine|Ukraine-25-kopiyok-1992" {
		t.Fatalf("photos = %q", titles)
	}
	if len(commons.queries) != 6 || commons.queries[0] != `deepcat:"Coins of Ukraine" 5 kopiyok 1992 filetype:bitmap` {
		t.Fatalf("queries = %q", commons.queries)
	}
}

// Shaped like a real formatversion=2 response with categories; made up.
const ukraineCommonsResponse = `{"query": {"pages": [
	{"title": "File:Coin on a ruler.jpg", "index": 1, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/a/a1/Ruler.jpg",
		"extmetadata": {"Categories": {"value": "Images with coins to indicate scale|Rulers"}}}]},
	{"title": "File:5-kopiyok-Ukraine.jpg", "index": 2, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/b/b1/K5.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Ukraine"}}}]},
	{"title": "File:Ukraine-25-kopiyok-1992.jpg", "index": 3, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/c/c1/K25.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Ukraine"}}}]},
	{"title": "File:Ukraine 5 kopiyok 1992.jpg", "index": 4, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/d/d1/K5-1992.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Ukraine|1992 coins"}}}]}
]}}`

// fakeMintSource is a mint whose whole catalogue the photo search reads.
type fakeMintSource struct {
	fakeMint
	credit string
}

func (m fakeMintSource) Credit() string { return m.credit }
func (m fakeMintSource) Match(_ context.Context, query MintPhotoQuery) (*MintPhoto, error) {
	coin := matchMintCoin(m.coins, query)
	if coin == nil {
		return nil, nil
	}
	return &MintPhoto{Title: coin.Title, Obverse: coin.Obverse, Reverse: coin.Reverse, PageURL: coin.PageURL}, nil
}
func (m fakeMintSource) Confirm(_ context.Context, photo *MintPhoto) *MintPhoto { return photo }

// The Monnaie de Paris's €10 coins of 2025: six of Superman, others besides.
var dcComicsCoins = []mintCoin{
	{Title: "DC COMICS", DesignKey: "dc comics superman", OtherTitles: []string{"dc comics superman"}, Value: 10, Metal: "silver", Variant: "Prata", Year: 2025, PageURL: "https://mdp/superman", Obverse: "https://mdp/superman.jpg"},
	{Title: "DC COMICS", DesignKey: "dc comics superman logo", OtherTitles: []string{"dc comics superman logo"}, Value: 10, Metal: "silver", Variant: "Prata", Year: 2025, PageURL: "https://mdp/superman-logo", Obverse: "https://mdp/superman-logo.jpg"},
	{Title: "DC COMICS", DesignKey: "dc comics batman logo", OtherTitles: []string{"dc comics batman logo"}, Value: 10, Metal: "silver", Variant: "Prata", Year: 2025, PageURL: "https://mdp/batman-logo", Obverse: "https://mdp/batman-logo.jpg"},
	{Title: "DC COMICS", DesignKey: "dc comics superman man steel", OtherTitles: []string{"dc comics superman man steel"}, Value: 10, Metal: "silver", Variant: "Prata", Year: 2025, PageURL: "https://mdp/man-of-steel", Obverse: "https://mdp/man-of-steel.jpg"},
	{Title: "Disney animation classics", DesignKey: "disney animation classics pinocchio", Value: 10, Metal: "silver", Variant: "Prata", Year: 2025, PageURL: "https://mdp/pinocchio", Obverse: "https://mdp/pinocchio.jpg"},
	{Title: "DC COMICS", DesignKey: "dc comics superman honor", Value: 500, Metal: "gold", Variant: "Ouro", Year: 2025, PageURL: "https://mdp/honor", Obverse: "https://mdp/honor.jpg"},
}

// "Superman" and "logo" are each on several designs, both on one alone: that is the coin.
func TestMatchMintCoin_WordsThatNameOneDesignTogether(t *testing.T) {
	coin := matchMintCoin(dcComicsCoins, MintPhotoQuery{Year: 2025, Value: 10, Topic: "DC Comics, Superman logo"})
	if coin == nil || coin.PageURL != "https://mdp/superman-logo" {
		t.Fatalf("Superman logo = %+v", coin)
	}
	// Notre-Dame's coin of the year, not the one of the year before.
	notreDame := append([]mintCoin{
		{Title: "Notre-Dame de Paris", DesignKey: "notre dame paris", Value: 10, Year: 2025, PageURL: "https://mdp/nd-2025", Obverse: "https://mdp/nd-2025.jpg"},
		{Title: "French Excellence - Notre-Dame de Paris", DesignKey: "french excellence notre dame paris", Value: 10, Year: 2024, PageURL: "https://mdp/nd-2024", Obverse: "https://mdp/nd-2024.jpg"},
	}, dcComicsCoins...)
	if coin := matchMintCoin(notreDame, MintPhotoQuery{Year: 2025, Value: 10, Topic: "Notre-Dame de Paris"}); coin == nil || coin.PageURL != "https://mdp/nd-2025" {
		t.Fatalf("Notre-Dame = %+v", coin)
	}
	// "Superman" alone is on four designs: none is clearly the coin.
	if coin := matchMintCoin(dcComicsCoins, MintPhotoQuery{Year: 2025, Value: 10, Topic: "Superman"}); coin != nil {
		t.Fatalf("Superman = %+v", coin)
	}
}

// The mint's coins of the face value and year are offered to choose from,
// the closest first, one version each, named by their design.
func TestMintChoices(t *testing.T) {
	choices := mintChoices(dcComicsCoins, MintPhotoQuery{Year: 2025, Value: 10, Topic: "Superman"})
	var names []string
	for _, coin := range choices {
		names = append(names, mintDesignName(coin))
	}
	if strings.Join(names, " | ") != "DC COMICS – Superman | DC COMICS – Superman Logo | DC COMICS – Superman Man Steel | DC COMICS – Batman Logo | Disney animation classics – Pinocchio" {
		t.Fatalf("choices = %v", names)
	}
	if mintChoices(dcComicsCoins, MintPhotoQuery{Year: 2025}) != nil {
		t.Fatal("choices without a face value")
	}
}

// A euro coin's photos: the mint's coin clearly it, chosen already, then the
// mint's other coins of its face value and year; Commons' photos of other
// coins of the face value and country (Asterix's) are left out.
func TestCoinPhotoSearch_MintChoicesAndCommonsOfTheSubject(t *testing.T) {
	_, _, _, clock := newMarketValueFixture()
	catalog, _, _, store := newCatalogFixture()
	commons := &fakeCommonsClient{responses: map[string]string{}}
	asterix := `{"query": {"pages": [
		{"title": "File:France 10 euro coin 2025 Asterix.jpg", "index": 1, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/a/aa/Asterix.jpg", "descriptionurl": "https://commons.wikimedia.org/wiki/File:Asterix.jpg"}]},
		{"title": "File:France 10 euro coin 2025 Superman logo.jpg", "index": 2, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/b/bb/Superman.jpg", "descriptionurl": "https://commons.wikimedia.org/wiki/File:Superman.jpg"}]}
	]}}`
	coin := CoinPhotoQuery{Query: "10 Euros (DC Comics, Superman logo) 2025 – França", Year: 2025, Country: "France", Denomination: "10 euro", Lang: "en"}
	for _, query := range commonsPhotoQueries(coin) {
		commons.responses[query] = asterix
	}
	svc := NewCoinPhotoSearchService(catalog, commons, NewNumistaResponseCache(store, clock, nil)).
		WithMint(fakeMintSource{fakeMint: fakeMint{country: "France", source: models.CoinPhotoSourceMDP, coins: dcComicsCoins}, credit: "Monnaie de Paris"})

	got := svc.SearchCoin(context.Background(), coin)
	var urls []string
	for _, photo := range got.Photos {
		urls = append(urls, photo.ImageURL)
	}
	// Superman's and Batman's other designs share two of the coin's words, Pinocchio none.
	want := []string{"https://mdp/superman-logo.jpg", "https://mdp/superman.jpg", "https://mdp/batman-logo.jpg", "https://mdp/man-of-steel.jpg", "https://mdp/pinocchio.jpg", "https://upload.wikimedia.org/wikipedia/commons/b/bb/Superman.jpg"}
	if strings.Join(urls, "\n") != strings.Join(want, "\n") {
		t.Fatalf("photos:\n%s\nwant:\n%s", strings.Join(urls, "\n"), strings.Join(want, "\n"))
	}
	if exact := got.Photos[0]; exact.Match != models.CoinPhotoMatchExact || exact.Source != models.CoinPhotoSourceMDP {
		t.Fatalf("the coin = %+v", exact)
	}
	if choice := got.Photos[1]; choice.Match != "" || choice.Title != "DC COMICS – Superman (Prata)" || choice.Author != "Monnaie de Paris" || choice.Thumbnail != "https://mdp/superman.jpg?width=400" {
		t.Fatalf("a choice = %+v", choice)
	}
}

// Shaped like a real formatversion=2 response with categories; made up.
const pfennigCommonsResponse = `{"query": {"pages": [
	{"title": "File:East Germany 50 Pfennig 1950 A.jpg", "index": 1, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/a/a1/East.jpg",
		"extmetadata": {"Categories": {"value": "Pfennig coins of East Germany"}}}]},
	{"title": "File:50 Pfennig (1950) - Vorderseite.jpg", "index": 2, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/b/b1/Vs.jpg",
		"descriptionurl": "https://commons.wikimedia.org/wiki/File:Vs.jpg",
		"extmetadata": {"Categories": {"value": "Pfennig coins of West Germany"}, "Artist": {"value": "Jane"}, "LicenseShortName": {"value": "CC BY-SA 4.0"}}}]},
	{"title": "File:50 Pfennig (1972) - Rückseite.jpg", "index": 3, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/c/c1/Rs72.jpg",
		"extmetadata": {"Categories": {"value": "Pfennig coins of West Germany|1950 coins"}}}]},
	{"title": "File:50 Pfennig (1950) - Rückseite.jpg", "index": 4, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/d/d1/Rs.jpg",
		"extmetadata": {"Categories": {"value": "Pfennig coins of West Germany"}}}]},
	{"title": "File:Germany 50 Pfennig 1950 obverse and reverse.jpg", "index": 5, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/e/e1/Both.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Germany"}}}]},
	{"title": "File:1950-Germania-50-pfennig-r.jpg", "index": 6, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/f/f1/R.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Germany"}}}]},
	{"title": "File:Germany 50 Pfennig 1950 J.jpg", "index": 7, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/g/g1/J.jpg",
		"extmetadata": {"Categories": {"value": "Coins of Germany"}}}]}
]}}`

// For an item among many, only photos of its country, face value and year
// (in the title), not of East Germany's coins, at most four, each with the
// side its title names.
func TestCommonsPhotos_SureOnesForBulk(t *testing.T) {
	svc, commons, _ := newPhotoSearchFixture()
	commons.responses[`deepcat:"Coins of Germany" 50 pfennig 1950 filetype:bitmap`] = pfennigCommonsResponse

	got := svc.CommonsPhotos(context.Background(), CoinPhotoQuery{Query: "ignored", Year: 1950, Country: "Germany", Denomination: "50 Pfennig"})
	var titles []string
	for _, photo := range got {
		titles = append(titles, photo.Side+":"+photo.Title)
	}
	if strings.Join(titles, " | ") != "obverse:50 Pfennig (1950) - Vorderseite | reverse:50 Pfennig (1950) - Rückseite | :Germany 50 Pfennig 1950 obverse and reverse | reverse:1950-Germania-50-pfennig-r" {
		t.Fatalf("photos = %q", titles)
	}
	if got[0].Author != "Jane" || got[0].License != "CC BY-SA 4.0" || got[0].PageURL != "https://commons.wikimedia.org/wiki/File:Vs.jpg" {
		t.Fatalf("credit = %+v", got[0])
	}
	for _, query := range commons.queries {
		if strings.Contains(query, "ignored") {
			t.Fatalf("the typed text is not searched: %q", commons.queries)
		}
	}

	// Without a face value, nothing is searched.
	commons.queries = nil
	if got := svc.CommonsPhotos(context.Background(), CoinPhotoQuery{Query: "50 Pfennig 1950", Country: "Germany", Year: 1950}); len(got) != 0 || len(commons.queries) != 0 {
		t.Fatalf("without a face value: %+v %q", got, commons.queries)
	}
}

func TestCommonsPhotoSide(t *testing.T) {
	for title, want := range map[string]string{
		"50 Pfennig (1950) - Vorderseite":         "obverse",
		"Belgian coin of 5 francs 1975 - reverse": "reverse",
		"Diritto 1 peseta 1975":                   "obverse",
		"1975-Spagna--1-peseta-d":                 "obverse",
		"1975-Spagna--1-peseta-r":                 "reverse",
		"Germany 50 Pfennig 1950 D":               "",
		"Coin obverse and reverse 1950":           "",
		"10 centavos 2012":                        "",
	} {
		if got := commonsPhotoSide(title); got != want {
			t.Errorf("commonsPhotoSide(%q) = %q, want %q", title, got, want)
		}
	}
}
