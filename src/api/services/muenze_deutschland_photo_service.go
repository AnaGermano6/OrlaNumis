package services

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Münze Deutschland (the federal office that sells Germany's collector
// coins) lists all of them in its shop, a page of 16 at a time: each with
// its name ("35-Euro-Silbermünze 2026 "Margot Friedländer""), which says its
// face value, metal and year, and the photo of its design ("Bildseite").
const (
	muenzeDeutschlandURL           = "https://muenze-deutschland.de"
	muenzeDeutschlandListPath      = "/Muenzen/Alle-Muenzen/"
	muenzeDeutschlandCoinsCacheKey = "md:coins:v1"
	// muenzeDeutschlandPages bounds the pages read (the shop has eight).
	muenzeDeutschlandPages = 20
)

// MuenzeDeutschlandImageHost and MuenzeDeutschlandImagePath locate its photos.
const (
	MuenzeDeutschlandImageHost = "muenze-deutschland.de"
	MuenzeDeutschlandImagePath = "/out/pictures/"
)

// NewHTTPMuenzeDeutschlandClient reads the shop; a nil client gets a default one.
func NewHTTPMuenzeDeutschlandClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(muenzeDeutschlandURL, client)
}

// MuenzeDeutschlandPhotoService finds the photos of Germany's new collector
// coins in Münze Deutschland's shop, reading it in the background.
type MuenzeDeutschlandPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewMuenzeDeutschlandPhotoService creates the service; the coins are kept
// in the shared response cache for a week.
func NewMuenzeDeutschlandPhotoService(client MintPageClient, cache *NumistaResponseCache) *MuenzeDeutschlandPhotoService {
	s := &MuenzeDeutschlandPhotoService{client: client}
	s.setUp("Münze Deutschland", muenzeDeutschlandCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *MuenzeDeutschlandPhotoService) WithLogger(logger *Logger) *MuenzeDeutschlandPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *MuenzeDeutschlandPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *MuenzeDeutschlandPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Germany's releases the photos of their coins.
func (s *MuenzeDeutschlandPhotoService) WithPhotos(releases []CoinRelease, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withMuenzeDeutschlandPhotos(releases, coins, facts)
}

// read lists the shop's coins, page after page until one shows none new.
func (s *MuenzeDeutschlandPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	coins := []mintShopCoin{}
	seen := map[string]bool{}
	for page := 0; page < muenzeDeutschlandPages; page++ {
		path := muenzeDeutschlandListPath
		if page > 0 {
			path += fmt.Sprintf("?pgNr=%d", page)
		}
		body, err := s.client.Page(ctx, path)
		if err != nil {
			return nil, err
		}
		added := false
		for _, coin := range ParseMuenzeDeutschlandList(body) {
			if !seen[coin.Path] {
				seen[coin.Path], added = true, true
				coins = append(coins, coin)
			}
		}
		if !added {
			break
		}
	}
	return coins, nil
}

var (
	muenzeDeutschlandTile  = regexp.MustCompile(`<img src="(https://muenze-deutschland\.de/out/pictures/[^"]+)" alt="([^"]*)" class="img-fluid img-front"[^>]*>(?s:.*?)<a class="linked" href="https://muenze-deutschland\.de(/[^"]+\.html)"`)
	muenzeDeutschlandValue = regexp.MustCompile(`^(\d+)-Euro-(\p{L}+)`)
	muenzeDeutschlandYear  = regexp.MustCompile(`\b(20\d\d)\b`)
	// Sets of several coins, and the circulation coins' series.
	muenzeDeutschlandSet = regexp.MustCompile(`(?i)set\b|satz\b|kursm`)
)

// ParseMuenzeDeutschlandList returns the coins a page of the shop shows: of
// each one coin (no set), its name, page, face value, metal, year, the
// words of its name and the photo of its design.
func ParseMuenzeDeutschlandList(page []byte) []mintShopCoin {
	coins := []mintShopCoin{}
	for _, tile := range muenzeDeutschlandTile.FindAllSubmatch(page, -1) {
		title := strings.Join(strings.Fields(html.UnescapeString(string(tile[2]))), " ")
		value := muenzeDeutschlandValue.FindStringSubmatch(title)
		year := muenzeDeutschlandYear.FindStringSubmatch(title)
		if value == nil || year == nil || muenzeDeutschlandSet.MatchString(title) {
			continue
		}
		coin := mintShopCoin{Path: string(tile[3]), Title: title, Reverse: html.UnescapeString(string(tile[1])), Metal: ReleaseMetalBase}
		coin.Value, _ = strconv.ParseFloat(value[1], 64)
		coin.Year, _ = strconv.Atoi(year[1])
		switch kind := strings.ToLower(value[2]); {
		case strings.HasPrefix(kind, "gold"):
			coin.Metal = ReleaseMetalGold
		case strings.HasPrefix(kind, "silber"):
			coin.Metal = ReleaseMetalSilver
		}
		coin.Words = mintShopWord.FindAllString(foldASCII(title), -1)
		coins = append(coins, coin)
	}
	return coins
}

// withMuenzeDeutschlandPhotos gives Germany's releases the shop's photo of
// their design: of the coin of their year and face value whose name names
// theirs (withMintShopPhotos); else, as Numista names some in English
// ("Silent Night" for "Stille Nacht, heilige Nacht"), of the shop's only
// coin of their kind (withOnlyCoinOfItsKind).
func withMuenzeDeutschlandPhotos(releases []CoinRelease, coins []mintShopCoin, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	if len(coins) == 0 {
		return releases
	}
	releases = withMintShopPhotos(releases, "DE", coins, "")
	return withOnlyCoinOfItsKind(releases, "DE", coins, facts, muenzeDeutschlandURL)
}
