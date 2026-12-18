package services

import (
	"context"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Slovakia's central bank (Národná banka Slovenska) gives each of its
// collector coins a page in English, with its face value, metal, date of
// issue and the photos of both sides; its sitemaps list the pages and when
// each last changed.
const (
	nbsURL           = "https://nbs.sk"
	nbsSitemapPath   = "/sitemap_index.xml"
	nbsCoinPath      = "/en/banknotes-and-coins/euro-coins/collector-coins/"
	nbsCoinsCacheKey = "nbs:coins:v1"
	nbsPageCacheKey  = "nbs:page:v1:"
)

// NBSImageHost and NBSImagePath locate the bank's photos.
const (
	NBSImageHost = "nbs.sk"
	NBSImagePath = "/wp-content/uploads/"
)

// NewHTTPNBSClient reads the NBS's site; a nil client gets a default one.
func NewHTTPNBSClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(nbsURL, client)
}

// NBSPhotoService finds the photos of Slovakia's new collector coins on the
// pages of its central bank, reading them in the background.
type NBSPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewNBSPhotoService creates the service; the coins are kept in the shared
// response cache for a week, each coin's page for two months.
func NewNBSPhotoService(client MintPageClient, cache *NumistaResponseCache) *NBSPhotoService {
	s := &NBSPhotoService{client: client}
	s.setUp("the NBS", nbsCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *NBSPhotoService) WithLogger(logger *Logger) *NBSPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *NBSPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *NBSPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Slovakia's releases the photos of their coins.
func (s *NBSPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	if len(coins) == 0 {
		return releases
	}
	return withCoinsNamedAlike(releases, "SK", coins)
}

// read lists the coins of this year and the last, each with what its page
// says: of the pages that changed since the start of last year.
func (s *NBSPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	index, err := s.client.Page(ctx, nbsSitemapPath)
	if err != nil {
		return nil, err
	}
	since := time.Date(s.now().Year()-1, time.January, 1, 0, 0, 0, 0, time.UTC)
	coins := []mintShopCoin{}
	for _, sitemap := range ParseNBSSitemapIndex(index) {
		body, err := s.client.Page(ctx, sitemap)
		if err != nil {
			return nil, err
		}
		for _, path := range ParseNBSCoinPages(body, since) {
			coin, ok := keptMintPage(ctx, s.cache, nbsPageCacheKey+path, func(ctx context.Context) ([]byte, error) {
				return s.client.Page(ctx, path)
			}, func(page []byte) mintShopCoin {
				return ParseNBSCoin(page, path)
			})
			if ok && coin.Reverse != "" && coin.Year >= since.Year() {
				coins = append(coins, coin)
			}
		}
	}
	return coins, nil
}

var (
	nbsSitemap = regexp.MustCompile(`<loc>\s*https://nbs\.sk(/page-sitemap\d*\.xml)\s*</loc>`)
	nbsEntry   = regexp.MustCompile(`(?s)<url>.*?</url>`)
	nbsLoc     = regexp.MustCompile(`<loc>\s*https://nbs\.sk(` + regexp.QuoteMeta(nbsCoinPath) + `[a-z0-9-]+/)\s*</loc>`)
	nbsChanged = regexp.MustCompile(`<lastmod>\s*(\d{4}-\d{2}-\d{2})`)
)

// ParseNBSSitemapIndex returns the sitemaps of the bank's pages.
func ParseNBSSitemapIndex(body []byte) []string {
	paths := []string{}
	for _, match := range nbsSitemap.FindAllSubmatch(body, -1) {
		paths = append(paths, string(match[1]))
	}
	return paths
}

// ParseNBSCoinPages returns the pages of collector coins, in English, that
// a sitemap says changed since then (or does not say when).
func ParseNBSCoinPages(body []byte, since time.Time) []string {
	paths := []string{}
	for _, entry := range nbsEntry.FindAll(body, -1) {
		loc := nbsLoc.FindSubmatch(entry)
		if loc == nil {
			continue
		}
		if changed := nbsChanged.FindSubmatch(entry); changed != nil {
			if day, err := time.Parse("2006-01-02", string(changed[1])); err == nil && day.Before(since) {
				continue
			}
		}
		paths = append(paths, string(loc[1]))
	}
	return paths
}

var (
	nbsTitle  = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	nbsKind   = regexp.MustCompile(`€\s?(\d+)\s+(silver|gold|base[- ]metal|bimetallic)?[^.]{0,20}?collector`)
	nbsIssued = regexp.MustCompile(`Issuing date:?\s*(?:\d{1,2}\.?\s*)?\p{L}*\s*((?:19|20)\d{2})\b`)
	nbsImage  = regexp.MustCompile(`<img\b[^>]*>`)
	nbsSrc    = regexp.MustCompile(`\ssrc="(https://nbs\.sk` + regexp.QuoteMeta(NBSImagePath) + `[^"]+)"`)
	nbsSrcset = regexp.MustCompile(`(https://nbs\.sk` + regexp.QuoteMeta(NBSImagePath) + `[^\s",]+)\s+768w`)
	// A photo of the reverse: "Siracka_R-1024x1024.jpg", "…-Poloniny-reverz-…".
	nbsReverse = regexp.MustCompile(`(?i)(?:[_-]R[_.-]|reverz|reverse)[^/]*$`)
)

// ParseNBSCoin describes the coin a page of the bank shows: its name, year
// of issue, face value, metal, the words of its name, and the photo of its
// reverse (the side with its design and name), 768 pixels square where the
// page has it. A page without them gives none.
func ParseNBSCoin(page []byte, path string) mintShopCoin {
	title := nbsTitle.FindSubmatch(page)
	if title == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Title: centralBankText(title[1])}
	text := centralBankText(page)
	kind := nbsKind.FindStringSubmatch(text)
	issued := nbsIssued.FindStringSubmatch(text)
	if kind == nil || issued == nil {
		return mintShopCoin{}
	}
	coin.Value, _ = strconv.ParseFloat(kind[1], 64)
	coin.Year, _ = strconv.Atoi(issued[1])
	switch {
	case kind[2] == "gold":
		coin.Metal = ReleaseMetalGold
	case kind[2] == "silver":
		coin.Metal = ReleaseMetalSilver
	default:
		coin.Metal = ReleaseMetalBase
	}
	for _, img := range nbsImage.FindAll(page, -1) {
		src := nbsSrc.FindSubmatch(img)
		if src == nil || !nbsReverse.MatchString(strings.TrimSuffix(string(src[1]), ".jpg")) {
			continue
		}
		coin.Reverse = html.UnescapeString(string(src[1]))
		if medium := nbsSrcset.FindSubmatch(img); medium != nil {
			coin.Reverse = html.UnescapeString(string(medium[1]))
		}
		break
	}
	if coin.Value == 0 || coin.Year == 0 || coin.Reverse == "" {
		return mintShopCoin{}
	}
	coin.Words = coinNameWords(coin.Title)
	return coin
}
