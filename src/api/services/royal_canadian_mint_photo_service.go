package services

import (
	"context"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// The Royal Canadian Mint's photos of Canada's new commemoratives of
// circulation (its loonies and toonies), for the new releases. Its sitemap
// lists the shop's pages; each of this year's and last year's commemoratives
// is sold in a special wrap roll, with and without colour, whose page shows
// the coin's reverse alone ("254429_revcoin_1200.png").
const (
	royalCanadianMintURL           = "https://www.mint.ca"
	royalCanadianMintSitemapPath   = "/rcmsitemap.xml"
	royalCanadianMintCoinsCacheKey = "rcm:coins:v1"
	royalCanadianMintPageCacheKey  = "rcm:page:v1:"
	// royalCanadianMintThumbnail asks for a light copy that is still sharp on a card.
	royalCanadianMintThumbnail = "?width=400&format=webp"
)

// RoyalCanadianMintImageHost and RoyalCanadianMintImagePath locate the
// Royal Canadian Mint's photos of its products.
const (
	RoyalCanadianMintImageHost = "www.mint.ca"
	RoyalCanadianMintImagePath = "/globalassets/products/"
)

// NewHTTPRoyalCanadianMintClient reads the Royal Canadian Mint's site; a nil
// client gets a default one.
func NewHTTPRoyalCanadianMintClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(royalCanadianMintURL, client)
}

// RoyalCanadianMintPhotoService finds the photos of Canada's new releases at
// the Royal Canadian Mint, reading its shop in the background.
type RoyalCanadianMintPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewRoyalCanadianMintPhotoService creates the service; the coins are kept
// in the shared response cache for a week, each page's photo for two months.
func NewRoyalCanadianMintPhotoService(client MintPageClient, cache *NumistaResponseCache) *RoyalCanadianMintPhotoService {
	s := &RoyalCanadianMintPhotoService{client: client}
	s.setUp("the Royal Canadian Mint", royalCanadianMintCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *RoyalCanadianMintPhotoService) WithLogger(logger *Logger) *RoyalCanadianMintPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *RoyalCanadianMintPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *RoyalCanadianMintPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Canada's releases the photos of their coins.
func (s *RoyalCanadianMintPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withMintShopPhotos(releases, "CA", coins, royalCanadianMintThumbnail)
}

// read lists the shop's rolls of this year's and last year's coins from its
// sitemap, with the photo of each one's reverse from its page.
func (s *RoyalCanadianMintPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	body, err := s.client.Page(ctx, royalCanadianMintSitemapPath)
	if err != nil {
		return nil, err
	}
	since := s.now().Year() - 1
	coins := []mintShopCoin{}
	for _, page := range parseMintSitemap(body, royalCanadianMintURL) {
		coin, ok := royalCanadianMintCoinOf(page)
		if !ok || coin.Year < since {
			continue
		}
		photo, _ := keptMintPage(ctx, s.cache, royalCanadianMintPageCacheKey+page, func(ctx context.Context) ([]byte, error) {
			return s.client.Page(ctx, page)
		}, func(body []byte) map[string]string {
			return map[string]string{"reverse": ParseRoyalCanadianMintReverse(body)}
		})
		if coin.Reverse = photo["reverse"]; coin.Reverse != "" {
			coins = append(coins, coin)
		}
	}
	return coins, nil
}

// royalCanadianMintCoinSection is the shop's pages of a year's coins.
var royalCanadianMintCoinSection = regexp.MustCompile(`^/en/shop/coins/\d{4}/[^/]+$`)

// royalCanadianMintOtherThanTheRoll are the words of a page that is not a
// commemorative's roll: a box of the year's rolls, a set, a precious or
// proof coin, a roll of a coin not put into circulation.
var royalCanadianMintOtherThanTheRoll = map[string]bool{
	"box": true, "set": true, "sets": true, "pack": true, "collection": true, "circulation": true,
	"gold": true, "silver": true, "platinum": true, "proof": true, "oz": true, "keepsake": true, "card": true,
}

// royalCanadianMintDollars are the face values a page's name writes in words.
var royalCanadianMintDollars = map[string]float64{"loonie": 1, "toonie": 2}

// royalCanadianMintCoinOf describes the page of a commemorative's special
// wrap roll ("2026-2-…-non-colourized-special-wrap-roll"), from its path:
// its year, the face value after it, whether it is the coloured version.
func royalCanadianMintCoinOf(page string) (mintShopCoin, bool) {
	lower := strings.ToLower(page)
	if !royalCanadianMintCoinSection.MatchString(lower) {
		return mintShopCoin{}, false
	}
	name := path.Base(lower)
	if !strings.Contains(name, "special-wrap-roll") {
		return mintShopCoin{}, false
	}
	nameWords := mintShopWord.FindAllString(name, -1)
	coin := mintShopCoin{Path: page, Colour: mintShopColoured(nameWords)}
	for i, word := range nameWords {
		switch {
		case royalCanadianMintOtherThanTheRoll[word]:
			return mintShopCoin{}, false
		case coin.Year == 0 && mintShopYear.MatchString(word):
			coin.Year, _ = strconv.Atoi(word)
			if i+1 < len(nameWords) && (nameWords[i+1] == "1" || nameWords[i+1] == "2") {
				coin.Value, _ = strconv.ParseFloat(nameWords[i+1], 64)
			}
		case royalCanadianMintDollars[word] != 0:
			coin.Value = royalCanadianMintDollars[word]
		}
	}
	if coin.Year == 0 {
		return mintShopCoin{}, false
	}
	seen := map[string]bool{}
	for _, word := range mintShopWord.FindAllString(lower, -1) {
		if !seen[word] && !mintShopYear.MatchString(word) {
			seen[word] = true
			coin.Words = append(coin.Words, word)
		}
	}
	return coin, true
}

var (
	royalCanadianMintImage   = regexp.MustCompile(`/globalassets/products/[^"'\s?&<>()]+\.(?:jpe?g|png|webp)`)
	royalCanadianMintReverse = regexp.MustCompile(`^\d+_rev(?:-?coin)?_\d+\.(?:jpe?g|png|webp)$`)
)

// ParseRoyalCanadianMintReverse returns the photo of the coin's reverse on
// a roll's page: the first named by its number, "rev" (or "revcoin") and
// its size ("254408_rev_1200.png"), not a turned view ("rev-right"), a
// glowing one ("revglow") nor the artist's drawing ("rev_artist").
func ParseRoyalCanadianMintReverse(page []byte) string {
	for _, match := range royalCanadianMintImage.FindAll(page, -1) {
		photo := string(match)
		if royalCanadianMintReverse.MatchString(strings.ToLower(path.Base(photo))) {
			return royalCanadianMintURL + photo
		}
	}
	return ""
}
