package services

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The Royal Mint's photos of the United Kingdom's new 50 pence and 2 pounds
// of base metal, for the new releases. Its sitemap lists the shop's pages by
// their path, in alphabetical order, in batches; the coins are the pages of
// this year's and last year's coins sold brilliant uncirculated (in the
// shop's commemorative and limited editions, or already in its archive of
// the year's coins), and each page's photos are of its coin, the reverse
// among them.
const (
	royalMintURL           = "https://www.royalmint.com"
	royalMintSitemapPath   = "/sitemap.xml?bundle=commerce&batch=%d"
	royalMintSitemapMax    = 400
	royalMintCoinsCacheKey = "royalmint:coins:v2"
	royalMintPageCacheKey  = "royalmint:page:v2:"
	// royalMintThumbnail asks for a copy that is still sharp on a card.
	royalMintThumbnail = "?width=400"
)

// RoyalMintImageHost and RoyalMintImagePath locate the Royal Mint's photos.
const (
	RoyalMintImageHost = "www.royalmint.com"
	RoyalMintImagePath = "/globalassets/"
)

// NewHTTPRoyalMintClient reads the Royal Mint's site; a nil client gets a default one.
func NewHTTPRoyalMintClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(royalMintURL, client)
}

// RoyalMintPhotoService finds the photos of the United Kingdom's new
// releases at the Royal Mint, reading its shop in the background.
type RoyalMintPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewRoyalMintPhotoService creates the service; the coins are kept in the
// shared response cache for a week, each page's photo for two months.
func NewRoyalMintPhotoService(client MintPageClient, cache *NumistaResponseCache) *RoyalMintPhotoService {
	s := &RoyalMintPhotoService{client: client}
	s.setUp("the Royal Mint", royalMintCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *RoyalMintPhotoService) WithLogger(logger *Logger) *RoyalMintPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version (which changes when a
// reading ends), and starts reading them in the background when due.
func (s *RoyalMintPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// Version is the version of the coins read.
func (s *RoyalMintPhotoService) Version() int {
	if s == nil {
		return 0
	}
	return s.currentVersion()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *RoyalMintPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives the United Kingdom's releases the photos of their coins.
func (s *RoyalMintPhotoService) WithPhotos(releases []CoinRelease, _ func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withMintShopPhotos(releases, "GB", coins, royalMintThumbnail)
}

// read lists the shop's coins of this year and the last from its sitemap,
// with the photo of each one's reverse from its page.
func (s *RoyalMintPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	since := s.now().Year() - 1
	coins := []mintShopCoin{}
	seen := map[string]bool{}
	for batch := 0; batch < royalMintSitemapMax; batch++ {
		body, err := s.client.Page(ctx, fmt.Sprintf(royalMintSitemapPath, batch))
		if err != nil {
			return nil, err
		}
		paths := ParseRoyalMintSitemap(body)
		// The batches after the shop's (its sovereigns, its experience) or past the last.
		if len(paths) == 0 || royalMintSection(paths[0]) > "shop" {
			break
		}
		for _, page := range paths {
			coin, ok := royalMintCoinOf(page)
			if !ok || seen[page] || coin.Year < since {
				continue
			}
			seen[page] = true
			coin.Reverse = s.reverse(ctx, page, coin.Colour)
			if coin.Reverse != "" {
				coins = append(coins, coin)
			}
		}
	}
	return coins, nil
}

// reverse is the photo of the reverse on a coin's page ("" when it has
// none), each page's kept for two months.
func (s *RoyalMintPhotoService) reverse(ctx context.Context, page string, colour bool) string {
	photo, _ := keptMintPage(ctx, s.cache, royalMintPageCacheKey+page, func(ctx context.Context) ([]byte, error) {
		return s.client.Page(ctx, page)
	}, func(body []byte) map[string]string {
		return map[string]string{"reverse": ParseRoyalMintReverse(body, colour)}
	})
	return photo["reverse"]
}

var mintSitemapLoc = regexp.MustCompile(`<loc>\s*([^<\s]+)\s*</loc>`)

// ParseRoyalMintSitemap returns the paths a batch of the sitemap lists, in
// its order, each once.
func ParseRoyalMintSitemap(body []byte) []string {
	return parseMintSitemap(body, royalMintURL)
}

// parseMintSitemap returns the paths of the pages of the site at baseURL a
// sitemap lists, in its order, each once.
func parseMintSitemap(body []byte, baseURL string) []string {
	paths := []string{}
	seen := map[string]bool{}
	for _, match := range mintSitemapLoc.FindAllSubmatch(body, -1) {
		loc := html.UnescapeString(string(match[1]))
		page, found := strings.CutPrefix(loc, baseURL)
		if !found || !strings.HasPrefix(page, "/") || seen[page] {
			continue
		}
		seen[page] = true
		paths = append(paths, page)
	}
	return paths
}

// royalMintSection is the first part of a path, in lower case ("shop").
func royalMintSection(page string) string {
	section, _, _ := strings.Cut(strings.TrimPrefix(strings.ToLower(page), "/"), "/")
	return section
}

// The shop's pages of single coins and those of the year's coins in its archive.
var royalMintCoinSection = regexp.MustCompile(`^/(?:shop/(?:commemorative|limited-editions)|collect/archive/\d{4}-uk-coins)/`)

// royalMintOtherThanTheCoin are the words of a page that is not the coin of
// base metal sold on its own: a precious or proof version, a set, a cover,
// a signed or framed edition, a print.
var royalMintOtherThanTheCoin = map[string]bool{
	"gold": true, "silver": true, "platinum": true, "proof": true, "piedfort": true, "oz": true, "kilo": true,
	"set": true, "sets": true, "collection": true, "cover": true, "covers": true, "signed": true, "bundle": true,
	"print": true, "framed": true, "calendar": true, "medal": true, "medals": true, "card": true,
}

// royalMintPounds are the face values a page's name writes in words ("two-pound").
var royalMintPounds = map[string]float64{"one": 1, "two": 2, "five": 5}

// royalMintCoinOf describes the page of a coin sold brilliant uncirculated
// (its name's "brilliant-uncirculated"), from its path.
func royalMintCoinOf(page string) (mintShopCoin, bool) {
	lower := strings.ToLower(page)
	if !royalMintCoinSection.MatchString(lower) {
		return mintShopCoin{}, false
	}
	name := path.Base(strings.TrimSuffix(lower, "/"))
	if !strings.Contains(name, "brilliant-uncirculated") {
		return mintShopCoin{}, false
	}
	nameWords := mintShopWord.FindAllString(name, -1)
	coin := mintShopCoin{Path: page}
	for i, word := range nameWords {
		switch {
		case royalMintOtherThanTheCoin[word]:
			return mintShopCoin{}, false
		case word == "colour" || word == "color":
			coin.Colour = true
		case coin.Year == 0 && mintShopYear.MatchString(word):
			coin.Year, _ = strconv.Atoi(word)
		case word == "50p" || word == "fifty":
			coin.Value = 0.5
		case word == "gbp2":
			coin.Value = 2
		case (word == "pound" || word == "pounds") && i > 0:
			if value, ok := royalMintPounds[nameWords[i-1]]; ok {
				coin.Value = value
			} else if value, err := strconv.ParseFloat(nameWords[i-1], 64); err == nil {
				coin.Value = value
			}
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
	royalMintOGImage        = regexp.MustCompile(`<meta\s+property="og:image"\s+content="([^"]+)"`)
	royalMintImage          = regexp.MustCompile(`/globalassets/[^"'\s?&<>()]+\.(?:jpe?g|png|webp)`)
	royalMintDefaultPicture = regexp.MustCompile(`"productDefaultPicture"\s*:\s*"([^"]*)"`)
	royalMintPictures       = regexp.MustCompile(`"productPictures"\s*:\s*\[([^\]]*)\]`)
	royalMintQuoted         = regexp.MustCompile(`"([^"]+)"`)
)

// royalMintSide tells a photo of one side of the coin alone by its name:
// its reverse or its obverse (not both, nor its pack, nor another version
// in gold or silver).
func royalMintSide(photo string) (reverse, side bool) {
	words := map[string]bool{}
	for _, word := range mintShopWord.FindAllString(strings.ToLower(path.Base(photo)), -1) {
		words[word] = true
	}
	if words["reverse"] == words["obverse"] || words["pack"] || words["case"] || words["card"] || words["cover"] || words["box"] ||
		words["gold"] || words["silver"] || words["proof"] || words["piedfort"] {
		return false, false
	}
	return words["reverse"], true
}

// ParseRoyalMintReverse returns the photo of the reverse on a coin's page.
// The shop shows the coin's own photos (its main one, then its gallery) its
// design first: the first of one side is the reverse, whatever its name says
// (a name can be wrong: "200 years of ZSL"'s reverse is named obverse). A
// page without them: among the photos in the folder of its main one (often
// its pack), the one named the reverse (not of both sides, nor of the pack,
// nor of another version: its coloured one, or one in gold or silver).
func ParseRoyalMintReverse(page []byte, colour bool) string {
	text := html.UnescapeString(string(page))
	gallery := []string{}
	if picture := royalMintDefaultPicture.FindStringSubmatch(text); picture != nil {
		gallery = append(gallery, picture[1])
	}
	if pictures := royalMintPictures.FindStringSubmatch(text); pictures != nil {
		for _, picture := range royalMintQuoted.FindAllStringSubmatch(pictures[1], -1) {
			gallery = append(gallery, picture[1])
		}
	}
	for _, photo := range gallery {
		photo = "/" + strings.TrimLeft(strings.TrimPrefix(photo, royalMintURL), "/")
		if _, side := royalMintSide(photo); side && strings.HasPrefix(photo, RoyalMintImagePath) && royalMintImage.MatchString(photo) {
			return royalMintURL + photo
		}
	}
	og := royalMintOGImage.FindSubmatch(page)
	if og == nil {
		return ""
	}
	main := html.UnescapeString(string(og[1]))
	main = strings.TrimPrefix(main, royalMintURL)
	main = "/" + strings.TrimLeft(main, "/")
	if !strings.HasPrefix(main, RoyalMintImagePath) {
		return ""
	}
	folder := path.Dir(main) + "/"
	photos := []string{}
	seen := map[string]bool{}
	for _, match := range royalMintImage.FindAll(page, -1) {
		photo := string(match)
		if !strings.HasPrefix(photo, folder) || strings.Contains(strings.TrimPrefix(photo, folder), "/") || seen[photo] {
			continue
		}
		seen[photo] = true
		words := map[string]bool{}
		for _, word := range mintShopWord.FindAllString(strings.ToLower(path.Base(photo)), -1) {
			words[word] = true
		}
		if reverse, side := royalMintSide(photo); !reverse || !side || (words["colour"] || words["color"]) != colour {
			continue
		}
		photos = append(photos, photo)
	}
	if len(photos) == 0 {
		return ""
	}
	// The shortest name: the photo of the coin, before its variants ("-with-shadow").
	sort.SliceStable(photos, func(i, j int) bool { return len(photos[i]) < len(photos[j]) })
	return royalMintURL + photos[0]
}
