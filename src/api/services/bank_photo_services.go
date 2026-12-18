package services

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// BankPhotoService finds the photos of one country's new coins on the pages
// of its central bank, or of the shop it sells them in, reading them in the
// background with its list: a coin goes to the release named alike
// (withCoinsNamedAlike). The ECB's photos of the €2 coins stay.
type BankPhotoService struct {
	mintShopReader
	client  MintPageClient
	country string
	list    func(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error)
}

// newBankPhotoService creates a source; its coins are kept in the shared
// response cache for a week.
func newBankPhotoService(name, cacheKey, country string, client MintPageClient, cache *NumistaResponseCache,
	list func(context.Context, MintPageClient, *NumistaResponseCache, int) ([]mintShopCoin, error)) *BankPhotoService {
	s := &BankPhotoService{client: client, country: country, list: list}
	s.setUp(name, cacheKey, cache, func(ctx context.Context) ([]mintShopCoin, error) {
		return s.list(ctx, s.client, s.cache, s.now().Year())
	})
	return s
}

// WithLogger notes the readings that failed.
func (s *BankPhotoService) WithLogger(logger *Logger) *BankPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *BankPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *BankPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives the country's releases the photos of their coins, but
// for those with the ECB's photo (of the national side alone, as of every
// country's €2 coins), which stays.
func (s *BankPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	if len(coins) == 0 {
		return releases
	}
	ecb := map[int]string{}
	for i, release := range releases {
		if strings.HasPrefix(release.ImageURL, ecbBaseURL+"/") {
			ecb[i] = release.ImageURL
		}
	}
	releases = withCoinsNamedAlike(releases, s.country, coins)
	for i, photo := range ecb {
		releases[i].ImageURL = photo
	}
	return releases
}

// bankCoinPages reads the pages of a list's coins, each kept in the cache
// for two months, and returns those of this year and the last.
func bankCoinPages(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, key string, paths []string, year int,
	parse func(page []byte, path string) mintShopCoin) []mintShopCoin {
	coins := []mintShopCoin{}
	for _, path := range paths {
		coin, ok := keptMintPage(ctx, cache, key+path, func(ctx context.Context) ([]byte, error) {
			return client.Page(ctx, path)
		}, func(page []byte) mintShopCoin {
			return parse(page, path)
		})
		if ok && coin.Reverse != "" && coin.Year >= year-1 {
			coins = append(coins, coin)
		}
	}
	return coins
}

// bankLinks returns the distinct paths a page links to that match link's
// first group.
func bankLinks(page []byte, link *regexp.Regexp) []string {
	paths := []string{}
	seen := map[string]bool{}
	for _, match := range link.FindAllSubmatch(page, -1) {
		if path := html.UnescapeString(string(match[1])); !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	return paths
}

// --- Croatia: the HNB's page of commemorative €2 coins -----------------------

// Croatia's central bank (Hrvatska narodna banka) lists its commemorative €2
// coins on one page, each with the date it was issued and a picture of its
// two sides.
const (
	hnbURL           = "https://www.hnb.hr"
	hnbTwoEuroPath   = "/en/currency/euro-coins/commemorative-euro-coins"
	hnbCoinsCacheKey = "hnb:coins:v1"
)

// HNBImagePath locates the HNB's pictures (the picture is in the query).
const HNBImagePath = "/c/document_library/get_file"

// NewHTTPHNBClient reads the HNB's site; a nil client gets a default one.
func NewHTTPHNBClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(hnbURL, client)
}

// NewHNBPhotoService finds the pictures of Croatia's commemorative €2 coins.
func NewHNBPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the HNB", hnbCoinsCacheKey, "HR", client, cache,
		func(ctx context.Context, client MintPageClient, _ *NumistaResponseCache, _ int) ([]mintShopCoin, error) {
			page, err := client.Page(ctx, hnbTwoEuroPath)
			if err != nil {
				return nil, err
			}
			return ParseHNBTwoEuroCoins(page), nil
		})
}

var (
	hnbEntry   = regexp.MustCompile(`(?s)<div class="entry-container">.*?</h5>`)
	hnbPicture = regexp.MustCompile(`src="` + regexp.QuoteMeta(HNBImagePath) + `\?uuid=([0-9a-f-]{36})&(?:amp;)?groupId=(\d+)`)
	hnbName    = regexp.MustCompile(`(?s)<h4[^>]*>(.*?)</h4>`)
	hnbIssued  = regexp.MustCompile(`\b\d{1,2}/\d{1,2}/((?:19|20)\d{2})\b`)
	// What every name says: "Commemorative 2-euro coin “…”".
	hnbKind = regexp.MustCompile(`(?i)^\s*commemorative\s+2-euro\s+coin\s*(?:the\s+)?`)
)

// ParseHNBTwoEuroCoins returns the €2 coins the bank's page lists: each with
// its name, the year it was issued, the words of its name and its picture,
// in full (the page's thumbnail is the same picture, 1920 pixels wide).
func ParseHNBTwoEuroCoins(page []byte) []mintShopCoin {
	coins := []mintShopCoin{}
	for _, entry := range hnbEntry.FindAll(page, -1) {
		picture := hnbPicture.FindSubmatch(entry)
		name := hnbName.FindSubmatch(entry)
		issued := hnbIssued.FindSubmatch(entry)
		if picture == nil || name == nil || issued == nil {
			continue
		}
		coin := mintShopCoin{Title: centralBankText(name[1]), Value: 2}
		coin.Year, _ = strconv.Atoi(string(issued[1]))
		coin.Words = coinNameWords(hnbKind.ReplaceAllString(coin.Title, ""))
		coin.Reverse = hnbURL + HNBImagePath + "?uuid=" + string(picture[1]) + "&groupId=" + string(picture[2])
		coins = append(coins, coin)
	}
	return coins
}

// --- Latvia: Latvijas Banka's coin archive (e-monetas.lv) --------------------

// Latvijas Banka shows each of its coins in its shop's archive, newest first,
// nine a page: with its year, face value and the photo of its obverse, the
// side of the design ("Obverse (front)").
const (
	latviaURL           = "https://www.e-monetas.lv"
	latviaArchivePath   = "/en/coin-art/coin-archive?page=%d"
	latviaPhotoHost     = "https://cdn.emonetas.lv"
	latviaCoinsCacheKey = "lv:coins:v1"
	latviaPageCacheKey  = "lv:page:v1:"
	// latviaPages bounds the archive's pages read: a year's coins and sets
	// fill two or three.
	latviaPages = 3
)

// LatviaPhotoPath serves Latvijas Banka's photos.
const LatviaPhotoPath = "/images/"

// NewHTTPLatviaClient reads Latvijas Banka's shop; a nil client gets a default one.
func NewHTTPLatviaClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(latviaURL, client)
}

// NewLatviaPhotoService finds the photos of Latvia's new collector coins.
func NewLatviaPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("Latvijas Banka", latviaCoinsCacheKey, "LV", client, cache, readLatvia)
}

var latviaListed = regexp.MustCompile(`href="(/en/(?:coin-art/coin-archive|e-shop)/[a-z0-9-]+)"`)

func readLatvia(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	paths := []string{}
	seen := map[string]bool{}
	for page := 1; page <= latviaPages; page++ {
		body, err := client.Page(ctx, fmt.Sprintf(latviaArchivePath, page))
		if err != nil {
			return nil, err
		}
		// A coin added since the last page was read moves the next ones on.
		for _, path := range bankLinks(body, latviaListed) {
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	return bankCoinPages(ctx, client, cache, latviaPageCacheKey, paths, year, ParseLatviaCoin), nil
}

// bankTitle is a page's first heading, the coin's name.
var bankTitle = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)

var (
	latviaYear      = regexp.MustCompile(`Year:\s*((?:19|20)\d{2})`)
	latviaDenom     = regexp.MustCompile(`Denomination:\s*(\d+(?:\.\d+)?)\s*euro`)
	latviaInscribed = regexp.MustCompile(`["“](\d+(?:[.,]\d+)?)\s*EURO["”]`)
	latviaObverse   = regexp.MustCompile(`<img src="(/images/[^"]+)" alt="Obverse"`)
	latviaMetal     = regexp.MustCompile(`Metal:\s*(gold|silver)`)
)

// ParseLatviaCoin describes the coin an archive page shows: its name, year,
// face value (the one written on it, "3 EURO" on each coin of a set of five
// whose denomination is 15), metal, words and the photo of its obverse. A
// page without that photo (a set, a coin card) gives none.
func ParseLatviaCoin(page []byte, path string) mintShopCoin {
	title := bankTitle.FindSubmatch(page)
	obverse := latviaObverse.FindSubmatch(page)
	if title == nil || obverse == nil {
		return mintShopCoin{}
	}
	text := centralBankText(page)
	coin := mintShopCoin{Path: path, Title: centralBankText(title[1]), Metal: ReleaseMetalBase}
	if year := latviaYear.FindStringSubmatch(text); year != nil {
		coin.Year, _ = strconv.Atoi(year[1])
	}
	if value := latviaInscribed.FindStringSubmatch(text); value != nil {
		coin.Value, _ = strconv.ParseFloat(strings.ReplaceAll(value[1], ",", "."), 64)
	} else if value := latviaDenom.FindStringSubmatch(text); value != nil {
		coin.Value, _ = strconv.ParseFloat(value[1], 64)
	}
	if metal := latviaMetal.FindStringSubmatch(text); metal != nil {
		coin.Metal = metal[1]
	}
	if coin.Year == 0 || coin.Value == 0 {
		return mintShopCoin{}
	}
	coin.Reverse = latviaPhotoHost + html.UnescapeString(string(obverse[1]))
	coin.Words = coinNameWords(coin.Title)
	return coin
}

// --- Luxembourg: the BCL's shop (eshop.bcl.lu) --------------------------------

// The Banque centrale du Luxembourg sells its coins in its shop, whose new
// arrivals list this year's: each product page says its year, face value
// and subject, and shows first the side of the design.
const (
	luxembourgURL           = "https://eshop.bcl.lu"
	luxembourgListPath      = "/en/new-arrivals"
	luxembourgCoinsCacheKey = "lu:coins:v1"
	luxembourgPageCacheKey  = "lu:page:v1:"
)

// LuxembourgPhotoPath serves the BCL shop's photos.
const LuxembourgPhotoPath = "/sites/default/files/"

// NewHTTPLuxembourgClient reads the BCL's shop; a nil client gets a default one.
func NewHTTPLuxembourgClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(luxembourgURL, client)
}

// NewLuxembourgPhotoService finds the photos of Luxembourg's new collector coins.
func NewLuxembourgPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the BCL", luxembourgCoinsCacheKey, "LU", client, cache, readLuxembourg)
}

var luxembourgListed = regexp.MustCompile(`href="(/en/products/[a-z0-9-]+)"`)

func readLuxembourg(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	body, err := client.Page(ctx, luxembourgListPath)
	if err != nil {
		return nil, err
	}
	return bankCoinPages(ctx, client, cache, luxembourgPageCacheKey, bankLinks(body, luxembourgListed), year, ParseLuxembourgCoin), nil
}

var (
	luxembourgYear    = regexp.MustCompile(`\bYear\s+((?:19|20)\d{2})\b`)
	luxembourgValue   = regexp.MustCompile(`Face value\s+(\d+(?:[.,]\d+)?)\s*euro`)
	luxembourgSubject = regexp.MustCompile(`\bSubject\s+(.+?)\s+(?:Mintage|Series|Face value|Diameter|Metal|Quality|Year|Mint|Word)\b`)
	// The gallery's photos, made smaller (and AVIF) from the shop's own:
	// "styles/product_gallery/public/<photo>.avif?itok=…".
	luxembourgPhoto = regexp.MustCompile(`src="` + regexp.QuoteMeta(LuxembourgPhotoPath) + `styles/product_gallery/public/([^"?]+?)(?:\.avif)?(?:\?[^"]*)?"`)
	// A set of coins, a coin in a card or a capsule (the €2 coins, whose
	// photos are the ECB's).
	luxembourgSet = regexp.MustCompile(`(?i)\bsets?\b|euroset|coin[- ]card|capsule`)
)

// ParseLuxembourgCoin describes the coin a product page shows: its name,
// year, face value, the words of its subject ("Red squirrel") and its first
// photo, as the shop keeps it (1440 pixels wide). A set, or a product
// without them, gives none.
func ParseLuxembourgCoin(page []byte, path string) mintShopCoin {
	title := bankTitle.FindSubmatch(page)
	photo := luxembourgPhoto.FindSubmatch(page)
	if title == nil || photo == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Title: centralBankText(title[1])}
	if luxembourgSet.MatchString(coin.Title) {
		return mintShopCoin{}
	}
	text := centralBankText(page)
	if year := luxembourgYear.FindStringSubmatch(text); year != nil {
		coin.Year, _ = strconv.Atoi(year[1])
	}
	if value := luxembourgValue.FindStringSubmatch(text); value != nil {
		coin.Value, _ = strconv.ParseFloat(strings.ReplaceAll(value[1], ",", "."), 64)
	}
	if coin.Year == 0 || coin.Value == 0 {
		return mintShopCoin{}
	}
	name := coin.Title
	if subject := luxembourgSubject.FindStringSubmatch(text); subject != nil {
		name = subject[1]
	}
	coin.Words = coinNameWords(name)
	coin.Reverse = luxembourgURL + LuxembourgPhotoPath + html.UnescapeString(string(photo[1]))
	return coin
}

// --- Cyprus: the Central Bank of Cyprus's pages of collector coins -----------

// The Central Bank of Cyprus describes each of its euro collector coins on a
// page of its own, listed under a heading of its name, metal, year and face
// value ("Rigaina's castles (silver) - 2026 - €5"); its first photo, in full,
// is of the reverse, the side of the design.
const (
	cyprusURL           = "https://www.centralbank.cy"
	cyprusListPath      = "/en/banknotes-and-coins/collector-coins/pictures-and-desc-of-euro-collector-coins"
	cyprusCoinsCacheKey = "cy:coins:v1"
	cyprusPageCacheKey  = "cy:page:v1:"
)

// CyprusPhotoPath serves the Central Bank of Cyprus's photos.
const CyprusPhotoPath = "/assets/image/imageoriginal/"

// NewHTTPCyprusClient reads the Central Bank of Cyprus's site; a nil client gets a default one.
func NewHTTPCyprusClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(cyprusURL, client)
}

// NewCyprusPhotoService finds the photos of Cyprus's new collector coins.
func NewCyprusPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the Central Bank of Cyprus", cyprusCoinsCacheKey, "CY", client, cache, readCyprus)
}

var (
	cyprusListed  = regexp.MustCompile(`(?s)<h2>\s*([^<]*?)\s*</h2>\s*<div class="text-center">\s*<a href="(/en/banknotes-and-coins/collector-coins/pictures-and-desc-of-euro-collector-coins/[^"]+)"`)
	cyprusHeading = regexp.MustCompile(`^(.*?)\s*\(([^)]*)\)\s*-\s*((?:19|20)\d{2})(?:\s*-\s*€?\s*(\d+(?:[.,]\d+)?))?`)
	cyprusPhoto   = regexp.MustCompile(`src="(` + regexp.QuoteMeta(CyprusPhotoPath) + `[^"]+)"`)
	cyprusValue   = regexp.MustCompile(`nominal value of €\s?(\d+(?:[.,]\d+)?)`)
)

func readCyprus(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	body, err := client.Page(ctx, cyprusListPath)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, entry := range cyprusListed.FindAllSubmatch(body, -1) {
		// Only the pages of this year's and last year's coins are read.
		if heading := cyprusHeading.FindStringSubmatch(centralBankText(entry[1])); heading != nil {
			if issued, _ := strconv.Atoi(heading[3]); issued >= year-1 {
				paths = append(paths, html.UnescapeString(string(entry[2])))
			}
		}
	}
	return bankCoinPages(ctx, client, cache, cyprusPageCacheKey, paths, year, ParseCyprusCoin), nil
}

// ParseCyprusCoin describes the coin a page shows: its name, metal, year
// and face value (from its heading, else from its description), the words
// of its name and its first photo.
func ParseCyprusCoin(page []byte, path string) mintShopCoin {
	title := bankTitle.FindSubmatch(page)
	photo := cyprusPhoto.FindSubmatch(page)
	if title == nil || photo == nil {
		return mintShopCoin{}
	}
	heading := cyprusHeading.FindStringSubmatch(centralBankText(title[1]))
	if heading == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Title: heading[1], Metal: ReleaseMetalBase}
	coin.Year, _ = strconv.Atoi(heading[3])
	value := heading[4]
	if value == "" {
		if described := cyprusValue.FindStringSubmatch(centralBankText(page)); described != nil {
			value = described[1]
		}
	}
	coin.Value, _ = strconv.ParseFloat(strings.ReplaceAll(value, ",", "."), 64)
	switch strings.ToLower(heading[2]) {
	case "gold":
		coin.Metal = ReleaseMetalGold
	case "silver":
		coin.Metal = ReleaseMetalSilver
	}
	if coin.Value == 0 {
		return mintShopCoin{}
	}
	coin.Words = coinNameWords(coin.Title)
	coin.Reverse = cyprusURL + strings.ReplaceAll(html.UnescapeString(string(photo[1])), " ", "%20")
	return coin
}

// --- Slovenia: Banka Slovenije's numismatics pages ----------------------------

// Banka Slovenije describes each of its coins on a page of its own, with the
// face values of the coins issued for it and one picture: of the only one,
// or of the one its description names ("evrski kovanec za tri evre", the
// €3 coin of a gold, silver and €3 issue).
const (
	sloveniaURL           = "https://www.bsi.si"
	sloveniaListPath      = "/en/cash/numismatics"
	sloveniaCoinsCacheKey = "si:coins:v1"
	sloveniaPageCacheKey  = "si:page:v1:"
)

// SloveniaPhotoPath serves Banka Slovenije's pictures.
const SloveniaPhotoPath = "/img/"

// NewHTTPSloveniaClient reads Banka Slovenije's site; a nil client gets a default one.
func NewHTTPSloveniaClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(sloveniaURL, client)
}

// NewSloveniaPhotoService finds the pictures of Slovenia's new coins.
func NewSloveniaPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("Banka Slovenije", sloveniaCoinsCacheKey, "SI", client, cache, readSlovenia)
}

var (
	sloveniaListed = regexp.MustCompile(`href="(?:` + regexp.QuoteMeta(sloveniaURL) + `)?(/en/cash/numismatics/[a-z0-9-]+)"`)
	sloveniaYear   = regexp.MustCompile(`-((?:19|20)\d{2})(?:-|$)`)
	// Sets of coins and medals, which are not coins.
	sloveniaNotCoin = regexp.MustCompile(`(?:^|-)(?:set|medals?)(?:-|$)`)
)

func readSlovenia(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	body, err := client.Page(ctx, sloveniaListPath)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	for _, path := range bankLinks(body, sloveniaListed) {
		slug := path[strings.LastIndex(path, "/")+1:]
		issued := sloveniaYear.FindStringSubmatch(slug)
		if issued == nil || sloveniaNotCoin.MatchString(slug) {
			continue
		}
		if y, _ := strconv.Atoi(issued[1]); y >= year-1 {
			paths = append(paths, path)
		}
	}
	return bankCoinPages(ctx, client, cache, sloveniaPageCacheKey, paths, year, ParseSloveniaCoin), nil
}

var (
	sloveniaTitle   = regexp.MustCompile(`^(.*?)\s*\(((?:19|20)\d{2})\)\s*$`)
	sloveniaPicture = regexp.MustCompile(`<img[^>]*\ssrc="(` + regexp.QuoteMeta(sloveniaURL+SloveniaPhotoPath) + `[^"]+)"[^>]*\salt="([^"]*)"`)
	sloveniaValue   = regexp.MustCompile(`Nominal value:\s*(\d+(?:[.,]\d+)?)`)
	// The face value a picture's description names, in Slovene: "kovanec za
	// tri evre", "za dva evra", "za trideset evrov".
	sloveniaNamedValue = regexp.MustCompile(`(?i)\bza\s+(dva|dve|tri|štiri|stiri|pet|deset|dvajset|trideset|petdeset|sto)\s+evr`)
	sloveniaNumbers    = map[string]float64{"dva": 2, "dve": 2, "tri": 3, "štiri": 4, "stiri": 4, "pet": 5, "deset": 10,
		"dvajset": 20, "trideset": 30, "petdeset": 50, "sto": 100}
)

// ParseSloveniaCoin describes the coin a page pictures: its name and year
// (from its heading, "The Year of the Poet Srečko Kosovel (2026)"), its face
// value (the only one the page gives, else the one the picture's
// description names), its words and its picture. A page whose picture
// cannot be told apart gives none.
func ParseSloveniaCoin(page []byte, path string) mintShopCoin {
	title := bankTitle.FindSubmatch(page)
	picture := sloveniaPicture.FindSubmatch(page)
	if title == nil || picture == nil {
		return mintShopCoin{}
	}
	heading := sloveniaTitle.FindStringSubmatch(centralBankText(title[1]))
	if heading == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Title: heading[1]}
	coin.Year, _ = strconv.Atoi(heading[2])
	values := map[float64]bool{}
	for _, match := range sloveniaValue.FindAllStringSubmatch(centralBankText(page), -1) {
		value, _ := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", "."), 64)
		values[value] = true
	}
	if named := sloveniaNamedValue.FindStringSubmatch(html.UnescapeString(string(picture[2]))); named != nil {
		coin.Value = sloveniaNumbers[strings.ToLower(named[1])]
		if !values[coin.Value] {
			return mintShopCoin{}
		}
	} else if len(values) == 1 {
		for value := range values {
			coin.Value = value
		}
	}
	if coin.Value == 0 {
		return mintShopCoin{}
	}
	coin.Words = coinNameWords(coin.Title)
	coin.Reverse = html.UnescapeString(string(picture[1]))
	return coin
}

// --- Ireland: the Central Bank of Ireland's shop (collectorcoins.ie) ----------

// The Central Bank of Ireland sells its coins in its shop, whose list of all
// coins (two pages) links each product: its page names the coin and its
// year, gives its denomination and shows its sides, the design first, in
// photos named "vz" (the front; "kz" the back, the harp).
const (
	irelandURL           = "https://www.collectorcoins.ie"
	irelandListPath      = "/all-coins?p=%d"
	irelandCoinsCacheKey = "ie:coins:v1"
	irelandPageCacheKey  = "ie:page:v1:"
	// irelandPages bounds the list's pages read.
	irelandPages = 4
)

// IrelandPhotoPath serves the shop's photos.
const IrelandPhotoPath = "/media/catalog/product/"

// NewHTTPIrelandClient reads the Central Bank of Ireland's shop; a nil client gets a default one.
func NewHTTPIrelandClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(irelandURL, client)
}

// NewIrelandPhotoService finds the photos of Ireland's new coins.
func NewIrelandPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the Central Bank of Ireland", irelandCoinsCacheKey, "IE", client, cache, readIreland)
}

var (
	irelandListed = regexp.MustCompile(`href="` + regexp.QuoteMeta(irelandURL) + `(/[a-z0-9-]+)"`)
	irelandYear   = regexp.MustCompile(`(?:^|[-\s])((?:19|20)\d{2})(?:[-\s'’]|$)`)
	// Sets of coins (a proof set, a baby set, a two-coin set).
	irelandSet = regexp.MustCompile(`(?i)(?:^|[-\s])sets?(?:[-\s]|$)`)
)

func readIreland(ctx context.Context, client MintPageClient, cache *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	paths := []string{}
	seen := map[string]bool{}
	for page := 1; page <= irelandPages; page++ {
		body, err := client.Page(ctx, fmt.Sprintf(irelandListPath, page))
		if err != nil {
			if page > 1 {
				break
			}
			return nil, err
		}
		added := false
		for _, path := range bankLinks(body, irelandListed) {
			slug := path[1:]
			issued := irelandYear.FindStringSubmatch(slug)
			if seen[path] || issued == nil || irelandSet.MatchString(slug) {
				continue
			}
			seen[path] = true
			added = true
			if y, _ := strconv.Atoi(issued[1]); y >= year-1 {
				paths = append(paths, path)
			}
		}
		if !added {
			break
		}
	}
	return irelandOnePerCoin(bankCoinPages(ctx, client, cache, irelandPageCacheKey, paths, year, ParseIrelandCoin)), nil
}

// irelandOnePerCoin keeps one product of each coin, the one in circulation
// quality over the proof (the €2 coin "U2 50th Anniversary" in a coin card
// and in proof): the photos of two would tie.
func irelandOnePerCoin(coins []mintShopCoin) []mintShopCoin {
	kept := []mintShopCoin{}
	at := map[string]int{}
	for _, coin := range coins {
		key := fmt.Sprintf("%d|%g|%s", coin.Year, coin.Value, strings.Join(coin.Words, " "))
		i, seen := at[key]
		switch {
		case !seen:
			at[key] = len(kept)
			kept = append(kept, coin)
		case irelandProof.MatchString(kept[i].Title) && !irelandProof.MatchString(coin.Title):
			kept[i] = coin
		}
	}
	return kept
}

var (
	irelandValue = regexp.MustCompile(`Denomination\s*€\s*(\d+(?:[.,]\d+)?)`)
	irelandPhoto = regexp.MustCompile(`"img":"(` + regexp.QuoteMeta(strings.ReplaceAll(irelandURL+IrelandPhotoPath, "/", `\/`)) + `[^"]+)"`)
	// The front's photo, of the coin alone: not of its coin card ("cc_vz")
	// nor of its case.
	irelandFront = regexp.MustCompile(`(?i)(?:^|[_-])vz[_.-]`)
	irelandWrap  = regexp.MustCompile(`(?i)^cc_|cassette|boekje`)
	irelandProof = regexp.MustCompile(`(?i)\bproof\b`)
	// The shop's words for every coin's kind and quality.
	irelandKind = map[string]bool{"silver": true, "gold": true, "proof": true, "coin": true, "bu": true,
		"quality": true, "coincard": true, "brilliant": true, "uncirculated": true}
)

// ParseIrelandCoin describes the coin a product page shows: its name, year,
// face value, metal, the words of its name and the photo of its front. A
// set, or a product without them, gives none.
func ParseIrelandCoin(page []byte, path string) mintShopCoin {
	title := bankTitle.FindSubmatch(page)
	if title == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Title: centralBankText(title[1]), Metal: ReleaseMetalBase}
	if irelandSet.MatchString(coin.Title) {
		return mintShopCoin{}
	}
	issued := irelandYear.FindStringSubmatch(coin.Title)
	if issued == nil {
		issued = irelandYear.FindStringSubmatch(strings.TrimPrefix(path, "/"))
	}
	value := irelandValue.FindStringSubmatch(centralBankText(page))
	if issued == nil || value == nil {
		return mintShopCoin{}
	}
	coin.Year, _ = strconv.Atoi(issued[1])
	coin.Value, _ = strconv.ParseFloat(strings.ReplaceAll(value[1], ",", "."), 64)
	for _, match := range irelandPhoto.FindAllSubmatch(page, -1) {
		photo := strings.ReplaceAll(string(match[1]), `\/`, "/")
		name := photo[strings.LastIndex(photo, "/")+1:]
		if end := strings.IndexByte(name, '?'); end >= 0 {
			name = name[:end]
		}
		if irelandFront.MatchString(name) && !irelandWrap.MatchString(name) {
			coin.Reverse = photo
			break
		}
	}
	if coin.Reverse == "" || coin.Value == 0 {
		return mintShopCoin{}
	}
	switch lower := strings.ToLower(coin.Title); {
	case strings.Contains(lower, "gold"):
		coin.Metal = ReleaseMetalGold
	case strings.Contains(lower, "silver"):
		coin.Metal = ReleaseMetalSilver
	}
	for _, word := range coinNameWords(coin.Title) {
		if !irelandKind[word] {
			coin.Words = append(coin.Words, word)
		}
	}
	return coin
}

// --- Australia: the Royal Australian Mint's "Check Your Change" page -------

// The Royal Australian Mint shows this year's and last year's circulating
// coins on one page, under a heading of their year ("2026 Coins"), each in a
// card with a picture and its face value and name ("$2 Coin: Bright
// Ideas"). Only the pictures of one coin alone on white are taken, those the
// mint names "…_Till Coin" ("Last Post_Till Coin.jpg"): the others show a
// set, both sides, or a coin on a coloured background with text.
const (
	australiaURL           = "https://www.ramint.gov.au"
	australiaListPath      = "/collect/check-your-change"
	australiaCoinsCacheKey = "au:coins:v1"
)

// AustraliaPhotoPath serves the Royal Australian Mint's pictures.
const AustraliaPhotoPath = "/sites/default/files/"

// NewHTTPAustraliaClient reads the Royal Australian Mint's site; a nil client gets a default one.
func NewHTTPAustraliaClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(australiaURL, client)
}

// NewAustraliaPhotoService finds the photos of Australia's new circulating coins.
func NewAustraliaPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the Royal Australian Mint", australiaCoinsCacheKey, "AU", client, cache, readAustralia)
}

var (
	australiaYears = regexp.MustCompile(`<h1>\s*((?:19|20)\d{2}) Coins\s*</h1>`)
	// A card's picture, in a smaller style or in full.
	australiaPicture = regexp.MustCompile(`<img[^>]*\ssrc="` + regexp.QuoteMeta(AustraliaPhotoPath) + `(?:styles/[^/"]+/public/)?([^"?]+)[^"]*"[^>]*>`)
	australiaAlt     = regexp.MustCompile(`\salt="([^"]*)"`)
	australiaName    = regexp.MustCompile(`(?s)<h2 class="card-title">(.*?)</h2>`)
	// "$2 Coin: Bright Ideas", "50c Coin: Unity"; never "$2 Coins: …", of two.
	australiaHeading  = regexp.MustCompile(`^(?:\$(\d+)|(\d+)c) Coin:\s*(.+)$`)
	australiaTillCoin = regexp.MustCompile(`(?i)_till coin\.(?:jpe?g|png|webp)$`)
	australiaYear     = regexp.MustCompile(`\b(?:19|20)\d{2}\b`)
)

// australiaWords are the words Numista uses for some of the mint's ("80
// Years WWII" for "80 Years On - Remembering the Second World War").
var australiaWords = map[string]string{"second world war": "wwii", "world war ii": "wwii"}

func readAustralia(ctx context.Context, client MintPageClient, _ *NumistaResponseCache, year int) ([]mintShopCoin, error) {
	body, err := client.Page(ctx, australiaListPath)
	if err != nil {
		return nil, err
	}
	coins := []mintShopCoin{}
	for _, coin := range ParseAustraliaCoins(body) {
		if coin.Year >= year-1 {
			coins = append(coins, coin)
		}
	}
	return coins, nil
}

// ParseAustraliaCoins returns the coins of the page's cards pictured alone:
// their year (of the heading they are under), face value, name and its
// words, and picture in full.
func ParseAustraliaCoins(page []byte) []mintShopCoin {
	coins := []mintShopCoin{}
	headings := australiaYears.FindAllSubmatchIndex(page, -1)
	for i, heading := range headings {
		year, _ := strconv.Atoi(string(page[heading[2]:heading[3]]))
		end := len(page)
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		for _, card := range bytes.Split(page[heading[1]:end], []byte("outer-card")) {
			if coin, ok := parseAustraliaCard(card, year); ok {
				coins = append(coins, coin)
			}
		}
	}
	return coins
}

func parseAustraliaCard(card []byte, year int) (mintShopCoin, bool) {
	picture := australiaPicture.FindSubmatch(card)
	name := australiaName.FindSubmatch(card)
	if picture == nil || name == nil {
		return mintShopCoin{}, false
	}
	file := html.UnescapeString(string(picture[1]))
	if unescaped, err := url.PathUnescape(file); err != nil || !australiaTillCoin.MatchString(unescaped) {
		return mintShopCoin{}, false
	}
	heading := australiaHeading.FindStringSubmatch(centralBankText(name[1]))
	if heading == nil {
		return mintShopCoin{}, false
	}
	// A picture its description says is of another year's coin is not taken.
	if alt := australiaAlt.FindSubmatch(picture[0]); alt != nil {
		for _, said := range australiaYear.FindAllString(centralBankText(alt[1]), -1) {
			if said != strconv.Itoa(year) {
				return mintShopCoin{}, false
			}
		}
	}
	coin := mintShopCoin{Path: australiaListPath, Title: strings.TrimSpace(heading[3]), Year: year, Metal: ReleaseMetalBase}
	if heading[1] != "" {
		coin.Value, _ = strconv.ParseFloat(heading[1], 64)
	} else {
		cents, _ := strconv.Atoi(heading[2])
		coin.Value = float64(cents) / 100
	}
	if coin.Value == 0 {
		return mintShopCoin{}, false
	}
	coin.Words = coinNameWords(coin.Title)
	lower := strings.ToLower(coin.Title)
	for phrase, word := range australiaWords {
		if strings.Contains(lower, phrase) && !slices.Contains(coin.Words, word) {
			coin.Words = append(coin.Words, word)
		}
	}
	coin.Reverse = australiaURL + AustraliaPhotoPath + strings.ReplaceAll(file, " ", "%20")
	return coin, true
}

// --- Belgium: the Royal Mint of Belgium's page (FPS Finance) ------------------

// The Royal Mint of Belgium, part of the FPS Finance, has one page: a table
// of its official coins of each year (month, face value, theme), and its
// news, each with a picture. Only a picture of a coin alone is taken (the
// €2 coin of the NGI and the Royal Observatory of 2026, its two sides on
// white): those are PNGs, while its photos of a launch (a giant cardboard
// coin on an easel, beside a race track) are JPEGs. A news item about a €2
// coin gets the year and theme of the table's €2 coin it names.
const (
	belgiumURL           = "https://fin.belgium.be"
	belgiumMintPath      = "/en/royal-mint-belgium"
	belgiumCoinsCacheKey = "be:coins:v1"
)

// BelgiumPhotoPath serves the FPS Finance's pictures.
const BelgiumPhotoPath = "/sites/default/files/"

// NewHTTPBelgiumClient reads the FPS Finance's site; a nil client gets a default one.
func NewHTTPBelgiumClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(belgiumURL, client)
}

// NewBelgiumPhotoService finds the pictures of Belgium's new €2 coins.
func NewBelgiumPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankPhotoService {
	return newBankPhotoService("the Royal Mint of Belgium", belgiumCoinsCacheKey, "BE", client, cache,
		func(ctx context.Context, client MintPageClient, _ *NumistaResponseCache, year int) ([]mintShopCoin, error) {
			page, err := client.Page(ctx, belgiumMintPath)
			if err != nil {
				return nil, err
			}
			coins := []mintShopCoin{}
			for _, coin := range ParseBelgiumCoins(page) {
				if coin.Year >= year-1 {
					coins = append(coins, coin)
				}
			}
			return coins, nil
		})
}

var (
	// A year's table of official coins.
	belgiumYearTable = regexp.MustCompile(`(?s)<h3[^>]*>\s*((?:19|20)\d{2})\s*</h3>\s*<div[^>]*>\s*(<table.*?</table>)`)
	belgiumRow       = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	belgiumCell      = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	// Where a heading (a news item, a year) or a section starts.
	belgiumSection = regexp.MustCompile(`<h[23][\s>]`)
	belgiumHeading = regexp.MustCompile(`(?s)^<h3[^>]*>(.*?)</h3>`)
	// A news item's picture of a coin alone: a PNG.
	belgiumPicture = regexp.MustCompile(`<img[^>]*\ssrc="` + regexp.QuoteMeta(BelgiumPhotoPath) + `(styles/[^/"]+/public/media/images/[^"?]+\.png\?itok=[\w-]+)"`)
	// "A new commemorative coin of 2 EUR for…", "on a 2-Euro coin"; never "12½ euro".
	belgiumTwoEuro = regexp.MustCompile(`(?i)\b2[\s-]*euros?\b|\b2[\s-]*eur\b`)
)

// belgiumTheme is a €2 coin of the table: its year and theme.
type belgiumTheme struct {
	year  int
	theme string
	words []string
}

// ParseBelgiumCoins returns the €2 coins the page's news pictures alone: the
// year and theme of the table's €2 coin a news item names most (half of
// its words at least, more than any other), the words of its theme and the
// news item's picture.
func ParseBelgiumCoins(page []byte) []mintShopCoin {
	themes := []belgiumTheme{}
	seen := map[string]bool{}
	for _, table := range belgiumYearTable.FindAllSubmatch(page, -1) {
		year, _ := strconv.Atoi(string(table[1]))
		for _, row := range belgiumRow.FindAllSubmatch(table[2], -1) {
			cells := belgiumCell.FindAllSubmatch(row[1], -1)
			if len(cells) < 3 || centralBankText(cells[1][1]) != "2 euro" {
				continue
			}
			theme := centralBankText(cells[2][1])
			// A coin's qualities (BU, Proof, Reverse-Proof) each have their row.
			if key := strconv.Itoa(year) + theme; !seen[key] {
				seen[key] = true
				themes = append(themes, belgiumTheme{year: year, theme: theme, words: coinNameWords(theme)})
			}
		}
	}
	coins := []mintShopCoin{}
	starts := belgiumSection.FindAllIndex(page, -1)
	for i, start := range starts {
		end := len(page)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		item := page[start[0]:end]
		heading := belgiumHeading.FindSubmatch(item)
		picture := belgiumPicture.FindSubmatch(item)
		if heading == nil || picture == nil {
			continue
		}
		title := centralBankText(heading[1])
		if !belgiumTwoEuro.MatchString(title) {
			continue
		}
		words := coinNameWords(title)
		top, second := 0.0, 0.0
		var best belgiumTheme
		for _, theme := range themes {
			score := max(nameShare(words, theme.words), nameShare(theme.words, words))
			switch {
			case score > top:
				top, second, best = score, top, theme
			case score > second:
				second = score
			}
		}
		if top < 0.5 || top == second {
			continue
		}
		coins = append(coins, mintShopCoin{
			Path:    belgiumMintPath,
			Title:   best.theme,
			Year:    best.year,
			Value:   2,
			Metal:   ReleaseMetalBase,
			Words:   best.words,
			Reverse: belgiumURL + BelgiumPhotoPath + html.UnescapeString(string(picture[1])),
		})
	}
	return coins
}
