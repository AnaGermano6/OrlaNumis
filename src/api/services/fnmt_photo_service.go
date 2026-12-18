package services

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The shop of Spain's mint (FNMT-RCM) lists its coins by the year they are
// issued in ("Año Emisión"), twenty a page; each coin's page says its face
// value in euros (its name gives the old units, "8 REALES" for €10), its
// metal, and shows the photos of its sides in the order it describes them.
const (
	fnmtURL           = "https://tienda.fnmt.es"
	fnmtListPath      = "/fnmttv/fnmt/es/Productos/Monedas/c/1000?q=%%3Arelevance%%3Afeature-anioEmision%%3A%d&page=%d"
	fnmtCoinsCacheKey = "fnmt:coins:v1"
	fnmtPageCacheKey  = "fnmt:page:v1:"
	// fnmtPages bounds the pages of a year read (a year has two or three).
	fnmtPages = 10
)

// FNMTImageHost and FNMTImagePath locate the shop's photos.
const (
	FNMTImageHost = "tienda.fnmt.es"
	FNMTImagePath = "/fnmttv/medias/"
)

// NewHTTPFNMTClient reads the FNMT's shop; a nil client gets a default one.
func NewHTTPFNMTClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(fnmtURL, client)
}

// FNMTPhotoService finds the photos of Spain's new collector coins in the
// FNMT's shop, reading it in the background.
type FNMTPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewFNMTPhotoService creates the service; the coins are kept in the shared
// response cache for a week, each coin's page for two months.
func NewFNMTPhotoService(client MintPageClient, cache *NumistaResponseCache) *FNMTPhotoService {
	s := &FNMTPhotoService{client: client}
	s.setUp("the FNMT", fnmtCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *FNMTPhotoService) WithLogger(logger *Logger) *FNMTPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *FNMTPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *FNMTPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Spain's releases the photos of their coins.
func (s *FNMTPhotoService) WithPhotos(releases []CoinRelease, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withFNMTPhotos(releases, coins, facts)
}

// read lists the shop's coins issued this year and the last, each with what
// its page says.
func (s *FNMTPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	coins := []mintShopCoin{}
	seen := map[string]bool{}
	for year := s.now().Year() - 1; year <= s.now().Year(); year++ {
		for page := 0; page < fnmtPages; page++ {
			body, err := s.client.Page(ctx, fmt.Sprintf(fnmtListPath, year, page))
			if err != nil {
				return nil, err
			}
			added := false
			for _, path := range ParseFNMTList(body) {
				if seen[path] {
					continue
				}
				seen[path], added = true, true
				coin, ok := keptMintPage(ctx, s.cache, fnmtPageCacheKey+path, func(ctx context.Context) ([]byte, error) {
					return s.client.Page(ctx, path)
				}, func(page []byte) mintShopCoin {
					return ParseFNMTCoin(page, path)
				})
				if ok && coin.Reverse != "" {
					coins = append(coins, coin)
				}
			}
			if !added {
				break
			}
		}
	}
	return coins, nil
}

var fnmtListed = regexp.MustCompile(`<a class="name" href="(/fnmttv/fnmt/es/Productos/[^"]+/p/\d+)"`)

// ParseFNMTList returns the pages of the coins a page of the shop lists, each once.
func ParseFNMTList(body []byte) []string {
	paths := []string{}
	seen := map[string]bool{}
	for _, match := range fnmtListed.FindAllSubmatch(body, -1) {
		if path := html.UnescapeString(string(match[1])); !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	return paths
}

var (
	fnmtTitle   = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	fnmtID      = regexp.MustCompile(`\s*ID\s*\d+\s*$`)
	fnmtProduct = regexp.MustCompile(`/p/(\d+)$`)
	fnmtYear    = regexp.MustCompile(`Año Emisión\s+(\d{4})`)
	fnmtValue   = regexp.MustCompile(`Valor Facial \(Euro\)\s+(\d+(?:[.,]\d+)?)`)
	fnmtMetal   = regexp.MustCompile(`Metal\s+(\S+)`)
	// A product of several coins, a coin in a folder of its own, or one to
	// exchange at its face value (which the shop does not describe).
	fnmtSet = regexp.MustCompile(`(?i)colecci[oó]n|euroset|carterita|canje|\bcol\.`)
	// The sides as the page describes them, and the King's portrait.
	fnmtSide = regexp.MustCompile(`(?i)\b(?:anverso|reverso)\b`)
	fnmtKing = regexp.MustCompile(`(?i)majestad|felipe vi\b|\bS\.\s?M\.`)
)

// fnmtDesignPhoto is which of a coin's photos shows its design: they come in
// the order its page describes its sides, so the second where the first
// side described is the King's portrait ("En el anverso se reproduce el
// retrato de Su Majestad el Rey Felipe VI"), else the first.
func fnmtDesignPhoto(text string) string {
	if side := fnmtSide.FindStringIndex(text); side != nil {
		end := min(side[1]+160, len(text))
		if next := fnmtSide.FindStringIndex(text[side[1]:end]); next != nil {
			end = side[1] + next[0]
		}
		if fnmtKing.MatchString(text[side[1]:end]) {
			return "02"
		}
	}
	return "01"
}

// ParseFNMTCoin describes the coin a page of the shop shows: its name, year
// of issue, face value in euros, metal (silver, gold, else base), the words
// of its name, and the photo of its design (fnmtDesignPhoto), 515 pixels
// square. A set of coins, or a coin without a face value, gives none.
func ParseFNMTCoin(page []byte, path string) mintShopCoin {
	title := fnmtTitle.FindSubmatch(page)
	product := fnmtProduct.FindStringSubmatch(path)
	if title == nil || product == nil {
		return mintShopCoin{}
	}
	coin := mintShopCoin{Path: path, Number: product[1], Title: fnmtID.ReplaceAllString(centralBankText(title[1]), "")}
	if fnmtSet.MatchString(coin.Title) {
		return mintShopCoin{}
	}
	text := centralBankText(page)
	if year := fnmtYear.FindStringSubmatch(text); year != nil {
		coin.Year, _ = strconv.Atoi(year[1])
	}
	if value := fnmtValue.FindStringSubmatch(text); value != nil {
		coin.Value, _ = strconv.ParseFloat(strings.ReplaceAll(value[1], ",", "."), 64)
	}
	coin.Metal = ReleaseMetalBase
	if metal := fnmtMetal.FindStringSubmatch(text); metal != nil {
		switch strings.ToLower(metal[1]) {
		case "plata":
			coin.Metal = ReleaseMetalSilver
		case "oro":
			coin.Metal = ReleaseMetalGold
		}
	}
	photo := regexp.MustCompile(`"(` + regexp.QuoteMeta(FNMTImagePath+fnmtDesignPhoto(text)+coin.Number) + `-515Wx515H\?context=[A-Za-z0-9_=-]+)"`).FindSubmatch(page)
	if coin.Year == 0 || coin.Value == 0 || photo == nil {
		return mintShopCoin{}
	}
	coin.Reverse = fnmtURL + string(photo[1])
	coin.Words = coinNameWords(coin.Title)
	return coin
}

// withFNMTPhotos gives Spain's releases the shop's photo of their coin: of
// the coin named alike, in Spanish or English (withCoinsNamedAlike: "B. DE
// GALVEZ 8 REALES" for "General Bernardo de Gálvez", "CONSEJO DE ESTADO"
// for "Council of State"), else of the shop's only coin of their kind
// (withOnlyCoinOfItsKind: the 4 Escudos for "Isabella I of Castile", €200),
// else none: no photo rather than another coin's.
func withFNMTPhotos(releases []CoinRelease, coins []mintShopCoin, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	if len(coins) == 0 {
		return releases
	}
	releases = withCoinsNamedAlike(releases, "ES", fnmtInEnglish(coins))
	return withOnlyCoinOfItsKind(releases, "ES", coins, facts, fnmtURL)
}

// fnmtEnglish are the English words of the shop's Spanish words that share
// no five letters with them, as Numista names the coins in English.
var fnmtEnglish = map[string][]string{
	"consejo": {"council"}, "estado": {"state"}, "campeon": {"champion"}, "campeones": {"champion"},
	"mundial": {"world", "cup"}, "catedral": {"cathedral"}, "cerdo": {"pig"}, "iberico": {"iberian"},
	"aire": {"air"}, "espacio": {"space"}, "rey": {"king"}, "reina": {"queen"}, "batalla": {"battle"},
	"nacimiento": {"birth"}, "muerte": {"death"}, "equipo": {"team"}, "olimpico": {"olympic"},
	"olimpicos": {"olympic"}, "juegos": {"games"}, "espanol": {"spanish"}, "espanola": {"spanish"},
	"museo": {"museum"}, "joyas": {"jewels"}, "ciudad": {"city"}, "ciudades": {"cities"},
	"patrimonio": {"heritage"}, "humanidad": {"humanity"}, "castillo": {"castle"}, "castillos": {"castles"},
	"mujer": {"woman", "women"}, "dia": {"day"}, "navegacion": {"navigation"}, "aviacion": {"aviation"},
	"pintura": {"painting"}, "puente": {"bridge"}, "iglesia": {"church"}, "palacio": {"palace"},
}

// fnmtInEnglish gives the shop's coins the English words of their Spanish
// ones too.
func fnmtInEnglish(coins []mintShopCoin) []mintShopCoin {
	translated := make([]mintShopCoin, len(coins))
	for i, coin := range coins {
		words := slices.Clone(coin.Words)
		for _, word := range coin.Words {
			for _, english := range fnmtEnglish[word] {
				if !slices.Contains(words, english) {
					words = append(words, english)
				}
			}
		}
		coin.Words = words
		translated[i] = coin
	}
	return translated
}
