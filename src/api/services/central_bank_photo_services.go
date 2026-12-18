package services

import (
	"context"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The photos the central banks of Hungary and Mexico give of their
// commemoratives struck for circulation, for the new releases.

// The Magyar Nemzeti Bank (MNB) lists every commemorative version of the
// forint coins on one page: a row each, with the photo of each side and a
// sentence that says the face value and the day it was issued ("… 50 Ft-os
// forgalmiérme-emlékváltozatot bocsátott ki 2026. március 27-én …").
const (
	mnbURL           = "https://www.mnb.hu"
	mnbVariantsPath  = "/bankjegy-es-erme/ermeink/forintermek-emlek-valtozatai"
	mnbCoinsCacheKey = "mnb:coins:v1"
	// mnbThumbnail is the MNB's own smaller version of a photo, 400 pixels
	// square ("/i/name.inbox400x400.png"); the photos themselves weigh megabytes.
	mnbThumbnail = ".inbox400x400"
)

// MNBImageHost and MNBImagePath locate the MNB's photos.
const (
	MNBImageHost = "www.mnb.hu"
	MNBImagePath = "/i/"
)

// NewHTTPMNBClient reads the MNB's site; a nil client gets a default one.
func NewHTTPMNBClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(mnbURL, client)
}

// MNBPhotoService finds the photos of Hungary's new releases at the MNB,
// reading its page in the background.
type MNBPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewMNBPhotoService creates the service; the coins are kept in the shared
// response cache for a week.
func NewMNBPhotoService(client MintPageClient, cache *NumistaResponseCache) *MNBPhotoService {
	s := &MNBPhotoService{client: client}
	s.setUp("the Magyar Nemzeti Bank", mnbCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *MNBPhotoService) WithLogger(logger *Logger) *MNBPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *MNBPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *MNBPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Hungary's releases the photos of their coins.
func (s *MNBPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withMNBPhotos(releases, coins)
}

func (s *MNBPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	body, err := s.client.Page(ctx, mnbVariantsPath)
	if err != nil {
		return nil, err
	}
	return ParseMNBVariants(body), nil
}

var (
	mnbRow         = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	mnbCell        = regexp.MustCompile(`(?is)<td[^>]*>(.*?)</td>`)
	mnbPhoto       = regexp.MustCompile(`(?i)src="(/i/[a-z0-9_-]+)\.(png|jpe?g)"`)
	mnbValue       = regexp.MustCompile(`(?i)(\d+)\s*(?:ft\b|ft-|forint)`)
	mnbIssued      = regexp.MustCompile(`((?:19|20)\d{2})\.\s*\p{L}+\s+\d{1,2}`)
	centralBankTag = regexp.MustCompile(`<[^>]+>`)
)

// ParseMNBVariants returns the coins of the MNB's page of commemorative
// versions: of each row, the photo of the side with the design (the
// "tematikus" one, else the second), the face value and the year it was
// issued, as its sentence says them.
func ParseMNBVariants(page []byte) []mintShopCoin {
	coins := []mintShopCoin{}
	for _, row := range mnbRow.FindAllSubmatch(page, -1) {
		cells := mnbCell.FindAllSubmatch(row[1], -1)
		photos := mnbPhoto.FindAllSubmatch(row[1], -1)
		if len(cells) < 3 || len(photos) < 2 {
			continue
		}
		photo := photos[1]
		for _, candidate := range photos {
			if strings.Contains(strings.ToLower(string(candidate[1])), "tematik") {
				photo = candidate
				break
			}
		}
		text := centralBankText(cells[len(cells)-1][1])
		coin := mintShopCoin{Title: text, Reverse: mnbURL + string(photo[1]) + mnbThumbnail + "." + strings.ToLower(string(photo[2]))}
		if value := mnbValue.FindStringSubmatch(text); value != nil {
			coin.Value, _ = strconv.ParseFloat(value[1], 64)
		}
		if issued := mnbIssued.FindAllStringSubmatch(text, -1); issued != nil {
			coin.Year, _ = strconv.Atoi(issued[len(issued)-1][1])
		}
		if coin.Value > 0 && coin.Year > 0 {
			coins = append(coins, coin)
		}
	}
	return coins
}

// withMNBPhotos gives Hungary's releases the photo of the MNB's only coin
// of their year and face value; none where it has several (the six 5 forint
// coins of 2021): no photo rather than another coin's. The MNB's list is
// the whole of Hungary's commemoratives struck for circulation.
func withMNBPhotos(releases []CoinRelease, coins []mintShopCoin) []CoinRelease {
	for i, release := range releases {
		year, ok := issuedYear(release)
		if release.Country != "HU" || !ok {
			continue
		}
		found := []string{}
		for _, coin := range coins {
			if coin.Year == year && coin.Value == release.FaceValue {
				found = append(found, coin.Reverse)
			}
		}
		if len(found) == 1 {
			releases[i].ImageURL = found[0]
		}
	}
	return releases
}

// issuedYear is the year a release was issued in.
func issuedYear(release CoinRelease) (int, bool) {
	if len(release.From) < 4 {
		return 0, false
	}
	year, err := strconv.Atoi(release.From[:4])
	return year, err == nil
}

// centralBankText is the text of a piece of a page, its entities read and
// its spaces made one. A page in Latin-1 (Banxico's) is read as such.
func centralBankText(fragment []byte) string {
	text := string(fragment)
	if !utf8.Valid(fragment) {
		runes := make([]rune, len(fragment))
		for i, b := range fragment {
			runes[i] = rune(b)
		}
		text = string(runes)
	}
	return strings.Join(strings.Fields(html.UnescapeString(centralBankTag.ReplaceAllString(text, " "))), " ")
}

// Banco de México (Banxico) gives each of its commemoratives of 20 pesos a
// page, which its page for the public on banknotes and coins links; a page
// of several coins (the World Cup's host cities) gives each its section
// ("Sede Guadalajara"), with the photo of its reverse.
const (
	banxicoURL           = "https://www.banxico.org.mx"
	banxicoListPath      = "/portales-de-usuarios/usuarios-billetes-monedas-ban.html"
	banxicoCoinsCacheKey = "banxico:coins:v1"
	banxicoPageCacheKey  = "banxico:page:v1:"
)

// BanxicoImageHost and BanxicoImagePath locate Banxico's photos.
const (
	BanxicoImageHost = "www.banxico.org.mx"
	BanxicoImagePath = "/multimedia/"
)

// NewHTTPBanxicoClient reads Banxico's site; a nil client gets a default one.
func NewHTTPBanxicoClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(banxicoURL, client)
}

// BanxicoPhotoService finds the photos of Mexico's new releases at Banxico,
// reading its pages in the background.
type BanxicoPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewBanxicoPhotoService creates the service; the coins are kept in the
// shared response cache for a week, each coin's page for two months.
func NewBanxicoPhotoService(client MintPageClient, cache *NumistaResponseCache) *BanxicoPhotoService {
	s := &BanxicoPhotoService{client: client}
	s.setUp("Banco de México", banxicoCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *BanxicoPhotoService) WithLogger(logger *Logger) *BanxicoPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *BanxicoPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *BanxicoPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Mexico's releases the photos of their coins.
func (s *BanxicoPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withBanxicoPhotos(releases, coins)
}

func (s *BanxicoPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	body, err := s.client.Page(ctx, banxicoListPath)
	if err != nil {
		return nil, err
	}
	coins := []mintShopCoin{}
	for _, path := range ParseBanxicoList(body) {
		found, ok := keptMintPage(ctx, s.cache, banxicoPageCacheKey+path, func(ctx context.Context) ([]byte, error) {
			return s.client.Page(ctx, path)
		}, func(page []byte) []mintShopCoin {
			return ParseBanxicoCoin(page, path)
		})
		if ok {
			coins = append(coins, found...)
		}
	}
	return coins, nil
}

var banxicoCoinPage = regexp.MustCompile(`href="(/billetes-y-monedas/moneda-(\d+)-pesos-[a-z0-9-]+\.html)"`)

// ParseBanxicoList returns the pages of coins Banxico's page links, each once.
func ParseBanxicoList(body []byte) []string {
	paths := []string{}
	seen := map[string]bool{}
	for _, match := range banxicoCoinPage.FindAllSubmatch(body, -1) {
		if path := string(match[1]); !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	return paths
}

var (
	banxicoSection = regexp.MustCompile(`(?is)<h2[^>]*>(.*?)</h2>`)
	banxicoHeading = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	banxicoTitle   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	banxicoReverse = regexp.MustCompile(`(?i)src="(/multimedia/[^"]+_rev\.(?:png|jpe?g))"`)
	banxicoIssued  = regexp.MustCompile(`(?i)circulaci[oó]n a partir del:?\s*\d{1,2}\s+de\s+\p{L}+\s+de\s+((?:19|20)\d{2})`)
)

// ParseBanxicoCoin returns the coins a page of Banxico shows, with the face
// value its address says ("moneda-20-pesos-…") and the year they began to
// circulate: the page's coin when it has one photo of a reverse, else each
// section's ("Sede Monterrey"), by the section's name.
func ParseBanxicoCoin(page []byte, path string) []mintShopCoin {
	value := 0.0
	if match := banxicoCoinPage.FindStringSubmatch(`href="` + path + `"`); match != nil {
		value, _ = strconv.ParseFloat(match[2], 64)
	}
	year := 0
	if issued := banxicoIssued.FindStringSubmatch(centralBankText(page)); issued != nil {
		year, _ = strconv.Atoi(issued[1])
	}
	if value == 0 || year == 0 {
		return nil
	}
	reverses := banxicoReverse.FindAllSubmatch(page, -1)
	if len(reverses) == 1 {
		title := ""
		for _, heading := range []*regexp.Regexp{banxicoHeading, banxicoTitle} {
			if match := heading.FindSubmatch(page); match != nil && title == "" {
				title = centralBankText(match[1])
			}
		}
		return []mintShopCoin{{Path: path, Title: title, Year: year, Value: value, Reverse: banxicoURL + string(reverses[0][1])}}
	}
	coins := []mintShopCoin{}
	sections := banxicoSection.FindAllSubmatchIndex(page, -1)
	for i, section := range sections {
		end := len(page)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		reverse := banxicoReverse.FindSubmatch(page[section[1]:end])
		if reverse == nil {
			continue
		}
		name := centralBankText(page[section[2]:section[3]])
		name = strings.TrimSpace(strings.TrimPrefix(name, "Sede "))
		coins = append(coins, mintShopCoin{Path: path, Title: name, Year: year, Value: value, Reverse: banxicoURL + string(reverse[1])})
	}
	return coins
}

var banxicoStopWords = map[string]bool{"de": true, "del": true, "la": true, "las": true, "el": true, "los": true, "y": true, "sede": true, "host": true}

// banxicoWords are the words of a name, in lower case and without accents,
// but for those that say nothing ("de", "sede", "host").
func banxicoWords(text string) []string {
	words := []string{}
	for _, word := range mintShopWord.FindAllString(foldASCII(text), -1) {
		if !banxicoStopWords[word] {
			words = append(words, word)
		}
	}
	return words
}

// withBanxicoPhotos gives Mexico's releases the photo of Banxico's coin of
// their year and face value: the only one, or, of several (the World Cup's
// host cities), the one whose name their title says, every word of it, with
// the most words ("Ciudad de México" rather than "México"). Two such give
// none: no photo rather than another coin's.
func withBanxicoPhotos(releases []CoinRelease, coins []mintShopCoin) []CoinRelease {
	for i, release := range releases {
		year, ok := issuedYear(release)
		if release.Country != "MX" || !ok {
			continue
		}
		candidates := []mintShopCoin{}
		for _, coin := range coins {
			if coin.Year == year && coin.Value == release.FaceValue {
				candidates = append(candidates, coin)
			}
		}
		if len(candidates) == 1 {
			releases[i].ImageURL = candidates[0].Reverse
			continue
		}
		says := map[string]bool{}
		for _, word := range banxicoWords(release.Title) {
			says[word] = true
		}
		best, photo, tied := 0, "", false
		for _, coin := range candidates {
			words := banxicoWords(coin.Title)
			named := len(words) > 0
			for _, word := range words {
				named = named && says[word]
			}
			switch {
			case !named || len(words) < best:
			case len(words) == best:
				tied = true
			default:
				best, photo, tied = len(words), coin.Reverse, false
			}
		}
		if photo != "" && !tied {
			releases[i].ImageURL = photo
		}
	}
	return releases
}
