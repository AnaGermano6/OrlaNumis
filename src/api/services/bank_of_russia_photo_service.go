package services

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The Bank of Russia's photos of Russia's new commemoratives of base metal
// (its 10 and 25 roubles), for the new releases. Its database of
// commemorative coins lists a year's coins of base metal by their catalogue
// number ("5714-0108"); each coin's page gives its name, face value and
// reverse, with the photo of each side.
const (
	bankOfRussiaURL           = "https://www.cbr.ru"
	bankOfRussiaListPath      = "/cash_circulation/memorable_coins/coins_base/?UniDbQuery.Posted=True&UniDbQuery.year=%d&UniDbQuery.metal_id=-2"
	bankOfRussiaCoinPath      = "/cash_circulation/memorable_coins/coins_base/ShowCoins/?cat_num=%s"
	bankOfRussiaCoinsCacheKey = "cbr:coins:v1"
	bankOfRussiaPageCacheKey  = "cbr:page:v1:"
)

// BankOfRussiaImageHost and BankOfRussiaImagePath locate the Bank of Russia's photos.
const (
	BankOfRussiaImageHost = "www.cbr.ru"
	BankOfRussiaImagePath = "/legacy/PhotoStore/img/"
)

// NewHTTPBankOfRussiaClient reads the Bank of Russia's site; a nil client gets a default one.
func NewHTTPBankOfRussiaClient(client *http.Client) *HTTPMintPageClient {
	return NewHTTPMintPageClient(bankOfRussiaURL, client)
}

// BankOfRussiaPhotoService finds the photos of Russia's new releases at the
// Bank of Russia, reading its database in the background.
type BankOfRussiaPhotoService struct {
	mintShopReader
	client MintPageClient
}

// NewBankOfRussiaPhotoService creates the service; the coins are kept in
// the shared response cache for a week, each coin's page for two months.
func NewBankOfRussiaPhotoService(client MintPageClient, cache *NumistaResponseCache) *BankOfRussiaPhotoService {
	s := &BankOfRussiaPhotoService{client: client}
	s.setUp("the Bank of Russia", bankOfRussiaCoinsCacheKey, cache, s.read)
	return s
}

// WithLogger notes the readings that failed.
func (s *BankOfRussiaPhotoService) WithLogger(logger *Logger) *BankOfRussiaPhotoService {
	s.logger = logger
	return s
}

// Coins returns the coins last read and their version, and starts reading
// them in the background when due.
func (s *BankOfRussiaPhotoService) Coins() ([]mintShopCoin, int) {
	if s == nil {
		return nil, 0
	}
	return s.current()
}

// PhotosVersion starts reading the coins when due and tells their version.
func (s *BankOfRussiaPhotoService) PhotosVersion() int {
	_, version := s.Coins()
	return version
}

// WithPhotos gives Russia's releases the photos of their coins.
func (s *BankOfRussiaPhotoService) WithPhotos(releases []CoinRelease, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	coins, _ := s.Coins()
	return withBankOfRussiaPhotos(releases, coins, facts)
}

// read lists the coins of base metal of this year and the last, each with
// what its page says.
func (s *BankOfRussiaPhotoService) read(ctx context.Context) ([]mintShopCoin, error) {
	coins := []mintShopCoin{}
	seen := map[string]bool{}
	for year := s.now().Year() - 1; year <= s.now().Year(); year++ {
		body, err := s.client.Page(ctx, fmt.Sprintf(bankOfRussiaListPath, year))
		if err != nil {
			return nil, err
		}
		for _, number := range ParseBankOfRussiaList(body) {
			if seen[number] {
				continue
			}
			seen[number] = true
			coin, ok := keptMintPage(ctx, s.cache, bankOfRussiaPageCacheKey+number, func(ctx context.Context) ([]byte, error) {
				return s.client.Page(ctx, fmt.Sprintf(bankOfRussiaCoinPath, number))
			}, func(page []byte) mintShopCoin {
				return ParseBankOfRussiaCoin(page, number)
			})
			if ok && coin.Reverse != "" {
				coin.Year = year
				coins = append(coins, coin)
			}
		}
	}
	return coins, nil
}

var bankOfRussiaListed = regexp.MustCompile(`ShowCoins/\?cat_num=(\d{4}-\d{4}(?:-\d+)?)`)

// ParseBankOfRussiaList returns the catalogue numbers a page of the
// database lists, in its order, each once.
func ParseBankOfRussiaList(body []byte) []string {
	numbers := []string{}
	seen := map[string]bool{}
	for _, match := range bankOfRussiaListed.FindAllSubmatch(body, -1) {
		number := string(match[1])
		if !seen[number] {
			seen[number] = true
			numbers = append(numbers, number)
		}
	}
	return numbers
}

var (
	bankOfRussiaTitle   = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	bankOfRussiaTag     = regexp.MustCompile(`<[^>]+>`)
	bankOfRussiaValue   = regexp.MustCompile(`(?s)Номинал\s*</div>\s*<div[^>]*>\s*([\d\s\x{00a0}]+)`)
	bankOfRussiaReverse = regexp.MustCompile(`(?s)<h2>\s*Реверс\s*</h2>\s*<p>(.*?)</p>`)
)

// ParseBankOfRussiaCoin describes the coin a page of the database shows:
// its name, face value, whether its reverse is in colour ("выполненное в
// цвете"), and the photo of its reverse (its number with "r").
func ParseBankOfRussiaCoin(page []byte, number string) mintShopCoin {
	coin := mintShopCoin{Number: number}
	if title := bankOfRussiaTitle.FindSubmatch(page); title != nil {
		coin.Title = strings.Join(strings.Fields(html.UnescapeString(bankOfRussiaTag.ReplaceAllString(string(title[1]), " "))), " ")
	}
	if value := bankOfRussiaValue.FindSubmatch(page); value != nil {
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, string(value[1]))
		coin.Value, _ = strconv.ParseFloat(digits, 64)
	}
	if reverse := bankOfRussiaReverse.FindSubmatch(page); reverse != nil {
		coin.Colour = strings.Contains(strings.ToLower(html.UnescapeString(string(reverse[1]))), "цвет")
	}
	photo := regexp.MustCompile(`"(` + regexp.QuoteMeta(BankOfRussiaImagePath+number) + `r\.(?:jpe?g|png))"`).FindSubmatch(page)
	if photo != nil {
		coin.Reverse = bankOfRussiaURL + string(photo[1])
	}
	return coin
}

var bankOfRussiaWord = regexp.MustCompile(`[\p{L}\p{N}]+`)

// bankOfRussiaWords are the words of a name or a lettering, in lower case
// ("ё" as "е"), without those of one letter.
func bankOfRussiaWords(text string) []string {
	words := []string{}
	for _, word := range bankOfRussiaWord.FindAllString(strings.ReplaceAll(strings.ToLower(text), "ё", "е"), -1) {
		if utf8.RuneCountInString(word) > 1 {
			words = append(words, word)
		}
	}
	return words
}

// withBankOfRussiaPhotos gives Russia's releases the Bank of Russia's photo
// of their reverse: of the coin whose catalogue number Numista gives their
// type ("CBR"); else of the only coin of their year and face value whose
// name their reverse reads, every word of it, in the version their title
// says (Numista catalogues the coloured versions apart). Two coins it reads
// give none: no photo rather than another coin's.
func withBankOfRussiaPhotos(releases []CoinRelease, coins []mintShopCoin, facts func(int) (NumistaTypeFacts, bool)) []CoinRelease {
	if len(coins) == 0 || facts == nil {
		return releases
	}
	byNumber := map[string]mintShopCoin{}
	for _, coin := range coins {
		if coin.Reverse != "" {
			byNumber[coin.Number] = coin
		}
	}
	for i, release := range releases {
		if release.Country != "RU" || len(release.From) < 4 {
			continue
		}
		year, err := strconv.Atoi(release.From[:4])
		if err != nil {
			continue
		}
		photo := ""
		reads := map[string]bool{}
		for _, key := range release.Keys {
			id, ok := numistaKeyTypeID(key)
			if !ok {
				continue
			}
			fact, known := facts(id)
			if !known {
				continue
			}
			for _, reference := range fact.References {
				if coin, listed := byNumber[strings.TrimSpace(reference.Number)]; listed && strings.EqualFold(reference.Catalogue, "CBR") && photo == "" {
					photo = coin.Reverse
				}
			}
			for _, word := range bankOfRussiaWords(fact.ReverseLettering) {
				reads[word] = true
			}
		}
		if photo == "" && len(reads) > 0 {
			coloured := mintShopColoured(mintShopWord.FindAllString(strings.ToLower(release.Title), -1))
			found := map[string]string{}
			for _, coin := range coins {
				if coin.Colour != coloured || coin.Year != year || coin.Value != release.FaceValue || coin.Reverse == "" {
					continue
				}
				words := bankOfRussiaWords(coin.Title)
				named := len(words) > 0
				for _, word := range words {
					named = named && reads[word]
				}
				if named {
					found[coin.Number] = coin.Reverse
				}
			}
			if len(found) == 1 {
				for _, reverse := range found {
					photo = reverse
				}
			}
		}
		if photo != "" {
			releases[i].ImageURL = photo
		}
	}
	return releases
}
