package services

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// The CFN (Commercializzazione Filatelica e Numismatica), the Vatican's
// philatelic and numismatic office, has sold the Vatican's coins in an online
// shop since July 2025, whose catalogue pages carry a photo of each coin. It
// covers the recent Vatican coins, whose Numista photos the app cannot show.
const (
	cfnShopURL        = "https://www.cfn.va"
	cfnListingPath    = "/en/4-numismatics?page=%d"
	cfnPageLimit      = 4 << 20
	cfnImageLimit     = 4 << 20
	cfnTimeout        = 20 * time.Second
	cfnMaxPages       = 20
	cfnCoinsCacheKey  = "cfn:coins:v2"
	cfnCoinsCacheTTL  = 7 * 24 * time.Hour
	cfnShapeCacheKey  = "cfn:shape:v1:"
	cfnShapeCacheTTL  = 365 * 24 * time.Hour
	cfnMemoryLifetime = time.Hour
	cfnRetryDelay     = 10 * time.Minute
	// The pause between two photos checked in the background.
	cfnImageDelay = time.Second
	// The sizes the shop serves its photos in.
	cfnThumbnailSize = "home_default"
	cfnLargeSize     = "large_default"
)

// CfnImageHost serves the CFN shop's product photos.
const CfnImageHost = "www.cfn.va"

// CFNShopClient reads the CFN shop's numismatics catalogue pages and photos.
type CFNShopClient interface {
	ListingPage(ctx context.Context, page int) ([]byte, error)
	Image(ctx context.Context, url string) ([]byte, error)
}

// HTTPCFNShopClient reads them over HTTP.
type HTTPCFNShopClient struct {
	client  *http.Client
	baseURL string
}

// NewHTTPCFNShopClient creates the client; a nil client gets a default one.
func NewHTTPCFNShopClient(client *http.Client) *HTTPCFNShopClient {
	if client == nil {
		client = &http.Client{Timeout: cfnTimeout}
	}
	return &HTTPCFNShopClient{client: client, baseURL: cfnShopURL}
}

// ListingPage returns one page (twelve products) of the shop's numismatics catalogue.
func (c *HTTPCFNShopClient) ListingPage(ctx context.Context, page int) ([]byte, error) {
	return c.get(ctx, c.baseURL+fmt.Sprintf(cfnListingPath, page), cfnPageLimit)
}

// Image returns one of the shop's photos.
func (c *HTTPCFNShopClient) Image(ctx context.Context, url string) ([]byte, error) {
	if !cfnPhoto.MatchString(url) {
		return nil, fmt.Errorf("not a CFN photo: %s", url)
	}
	return c.get(ctx, url, cfnImageLimit)
}

func (c *HTTPCFNShopClient) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", CommonsUserAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cfn %s: status %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// CfnCoinPhotoService lists the Vatican's coins the CFN shop sells, with
// their photos, for the new releases and the catalogue.
type CfnCoinPhotoService struct {
	client CFNShopClient
	cache  *NumistaResponseCache
	now    func() time.Time
	// imageDelay is the pause between two photos checked in the background.
	imageDelay time.Duration

	mu       sync.Mutex
	coins    []mintCoin
	loadedAt time.Time
	// checking is true while photos are checked in the background; checks
	// waits for that.
	checking bool
	checks   sync.WaitGroup
}

// NewCfnCoinPhotoService creates the service; the shop's coins are kept in
// the shared response cache for a week, what each photo shows for a year.
func NewCfnCoinPhotoService(client CFNShopClient, cache *NumistaResponseCache) *CfnCoinPhotoService {
	return &CfnCoinPhotoService{client: client, cache: cache, now: time.Now, imageDelay: cfnImageDelay}
}

// Country, Source and Credit describe the CFN as a mint.
func (s *CfnCoinPhotoService) Country() string { return "Vatican City" }
func (s *CfnCoinPhotoService) Source() string  { return models.CoinPhotoSourceCFN }
func (s *CfnCoinPhotoService) Credit() string  { return "CFN – Città del Vaticano" }

// Thumbnail is the catalogue's smaller copy of a photo (350 pixels wide, the
// photo itself 2,000).
func (s *CfnCoinPhotoService) Thumbnail(image string) string {
	return strings.Replace(image, "-"+cfnLargeSize+"/", "-"+cfnThumbnailSize+"/", 1)
}

// Coins returns the shop's coins, reading its catalogue at most once a week.
func (s *CfnCoinPhotoService) Coins(ctx context.Context) ([]mintCoin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.coins != nil && s.now().Sub(s.loadedAt) < cfnMemoryLifetime {
		return s.coins, nil
	}
	body, _, _, err := s.cache.Get(ctx, cfnCoinsCacheKey, cfnCoinsCacheTTL, func(ctx context.Context) ([]byte, error) {
		coins, err := s.readShop(ctx)
		if err != nil {
			return nil, err
		}
		return json.Marshal(coins)
	})
	var coins []mintCoin
	if err == nil {
		err = json.Unmarshal(body, &coins)
	}
	if err != nil {
		// Try the shop again in a few minutes, not on every search.
		s.coins, s.loadedAt = []mintCoin{}, s.now().Add(cfnRetryDelay-cfnMemoryLifetime)
		return nil, err
	}
	s.coins, s.loadedAt = s.withPhotoShapes(coins), s.now()
	return s.coins, nil
}

// readShop reads every page of the shop's numismatics catalogue.
func (s *CfnCoinPhotoService) readShop(ctx context.Context) ([]mintCoin, error) {
	var coins []mintCoin
	seen := map[string]bool{}
	read := 0
	for page := 1; page <= cfnMaxPages; page++ {
		body, err := s.client.ListingPage(ctx, page)
		if err != nil {
			return nil, err
		}
		listing := ParseCfnListing(body)
		fresh := 0
		for _, product := range listing.products {
			if seen[product.page] {
				continue
			}
			seen[product.page] = true
			fresh++
			if coin, ok := cfnCoinFromProduct(product); ok {
				coins = append(coins, coin)
			}
		}
		read += fresh
		// A page past the last shows the last one again, or nothing.
		if fresh == 0 || (listing.total > 0 && read >= listing.total) {
			break
		}
	}
	return coins, nil
}

// withPhotoShapes says of each coin whether its photo shows the coin alone
// (the CFN's first photo of a €2 coin in BNC is its card); the photos not
// checked yet are checked in the background, and the coins read again then.
func (s *CfnCoinPhotoService) withPhotoShapes(coins []mintCoin) []mintCoin {
	var unchecked []string
	for i := range coins {
		entry := s.cache.find(cfnShapeCacheKey + coins[i].Obverse)
		var isCoin bool
		if entry == nil || json.Unmarshal([]byte(entry.Payload), &isCoin) != nil {
			unchecked = append(unchecked, coins[i].Obverse)
			continue
		}
		coins[i].CoinPhoto = isCoin
	}
	// A version shown in its card takes the photo of another version of
	// its design that shows the coin (a €2 coin in BNC, the proof's).
	shown := map[string]string{}
	for _, coin := range coins {
		if coin.CoinPhoto {
			shown[fmt.Sprintf("%s|%d", coin.DesignKey, coin.Year)] = coin.Obverse
		}
	}
	for i := range coins {
		if photo := shown[fmt.Sprintf("%s|%d", coins[i].DesignKey, coins[i].Year)]; !coins[i].CoinPhoto && photo != "" {
			coins[i].Obverse, coins[i].CoinPhoto = photo, true
		}
	}
	if len(unchecked) > 0 && !s.checking {
		s.checking = true
		s.checks.Add(1)
		go s.checkPhotoShapes(unchecked)
	}
	return coins
}

// checkPhotoShapes checks photos one at a time, then has the coins read again with them.
func (s *CfnCoinPhotoService) checkPhotoShapes(photos []string) {
	defer s.checks.Done()
	for i, photo := range photos {
		if i > 0 {
			time.Sleep(s.imageDelay)
		}
		ctx, cancel := context.WithTimeout(context.Background(), cfnTimeout)
		_, _, _, _ = s.cache.Get(ctx, cfnShapeCacheKey+photo, cfnShapeCacheTTL, func(ctx context.Context) ([]byte, error) {
			// The smaller copy says as much.
			data, err := s.client.Image(ctx, s.Thumbnail(photo))
			if err != nil {
				return nil, err
			}
			return json.Marshal(LooksLikeCoin(data))
		})
		cancel()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checking, s.loadedAt = false, time.Time{}
}

// cfnProduct is a product of the catalogue: its name, page and photo.
type cfnProduct struct {
	name, page, photo string
}

// cfnListing is a page of the catalogue: its products, and how many the
// whole catalogue has.
type cfnListing struct {
	products []cfnProduct
	total    int
}

var (
	cfnArticle = regexp.MustCompile(`(?s)<article class="product-miniature[^"]*"[^>]*>(.*?)</article>`)
	cfnPage    = regexp.MustCompile(`href="(https://www\.cfn\.va/en/numismatics/[^"]+\.html)"`)
	cfnName    = regexp.MustCompile(`(?s)class="h3 product-title"[^>]*>\s*<a[^>]*>([^<]+)</a>`)
	cfnCover   = regexp.MustCompile(`src\s*=\s*"(https://www\.cfn\.va/\d+-home_default/[^"]+\.jpg)"`)
	cfnTotal   = regexp.MustCompile(`class="pagination" data-total="(\d+)"`)
	// The shop's photos: "https://www.cfn.va/5844-home_default/25-euro-….jpg".
	cfnPhoto = regexp.MustCompile(`^https://www\.cfn\.va/\d+-[a-z_]+/[a-z0-9-]+\.jpg$`)
)

// ParseCfnListing reads a page of the shop's numismatics catalogue.
func ParseCfnListing(body []byte) cfnListing {
	var listing cfnListing
	if match := cfnTotal.FindSubmatch(body); match != nil {
		listing.total, _ = strconv.Atoi(string(match[1]))
	}
	for _, article := range cfnArticle.FindAllSubmatch(body, -1) {
		page, name, cover := cfnPage.FindSubmatch(article[1]), cfnName.FindSubmatch(article[1]), cfnCover.FindSubmatch(article[1])
		if page == nil || name == nil {
			continue
		}
		product := cfnProduct{page: string(page[1]), name: incmSpaces(html.UnescapeString(string(name[1])))}
		if cover != nil {
			product.photo = string(cover[1])
		}
		listing.products = append(listing.products, product)
	}
	return listing
}

var (
	// A coin's name starts with its face value: "25 euro AG col. with gold
	// 2026 400th St. Peter's Basilica", "5 € bimetallic coin proof 2026 St.
	// Francis of Assisi"; sets, coin cards and volumes do not.
	cfnValue  = regexp.MustCompile(`(?i)^\s*(\d+(?:[.,]\d+)?)\s*(?:euros?|€)\s+`)
	cfnNotOne = regexp.MustCompile(`(?i)\b(?:sets?|cards?|volumes?|albums?|triptych|series of|folder|stamp)\b`)
	cfnYear   = regexp.MustCompile(`\b(20\d{2})\b`)
	cfnGold   = regexp.MustCompile(`(?i)\b(?:gold|au)\b`)
	cfnSilver = regexp.MustCompile(`(?i)\b(?:silver|ag)\b`)
	// What says the metal, colour and finish rather than the design.
	cfnNoise = regexp.MustCompile(`(?i)\b(?:ag/au|ag|au|gold|silver|copper|bimetallic|bi-metallic|coloured|colored|col\.|with gold|coin|proof|bu|fdc|version)(?:\s|$)`)
	// The year as the shop writes it after the finish: "BU year 2024" (not
	// a design's "Holy Year 2025").
	cfnShopYear = regexp.MustCompile(`(?i)\b(bu|proof|fdc|coin)\s+year\s+(20\d{2})\b`)
	cfnProof    = regexp.MustCompile(`(?i)\bproof\b`)
	cfnBNC      = regexp.MustCompile(`(?i)\bbu\b`)
	cfnFDC      = regexp.MustCompile(`(?i)\bfdc\b`)
)

// cfnCoinFromProduct reads a product's name: a coin of a face value in euro,
// of a year, not a set, a card or a volume.
func cfnCoinFromProduct(product cfnProduct) (mintCoin, bool) {
	name := product.name
	value := cfnValue.FindStringSubmatchIndex(name)
	if value == nil || cfnNotOne.MatchString(name) || product.photo == "" {
		return mintCoin{}, false
	}
	amount, err := strconv.ParseFloat(strings.Replace(name[value[2]:value[3]], ",", ".", 1), 64)
	year := cfnYear.FindStringSubmatchIndex(name)
	if err != nil || amount <= 0 || year == nil {
		return mintCoin{}, false
	}
	// The photo itself, not the catalogue's copy.
	coin := mintCoin{PageURL: product.page, Value: amount, Obverse: strings.Replace(product.photo, "-"+cfnThumbnailSize+"/", "-"+cfnLargeSize+"/", 1)}
	coin.Year, _ = strconv.Atoi(name[year[2]:year[3]])
	rest := name[value[1]:]
	lower := strings.ToLower(rest)
	switch {
	// Gold plating ("with gold") or silver and gold ("AG/AU") make a silver coin.
	case cfnGold.MatchString(strings.ReplaceAll(strings.ReplaceAll(lower, "with gold", ""), "ag/au", "ag")):
		coin.Metal = "gold"
	case cfnSilver.MatchString(lower):
		coin.Metal = "silver"
	default:
		coin.Metal = "common metal"
	}
	finish := ""
	switch {
	case cfnProof.MatchString(rest):
		finish = mintFinishProof
	case cfnBNC.MatchString(rest):
		finish = mintFinishBNC
	case cfnFDC.MatchString(rest):
		finish = mintFinishFDC
	}
	coin.Variant = mintVariant(coin.Metal, finish)
	// The design: what the name says besides its value, metal, finish and year.
	title := cfnShopYear.ReplaceAllString(rest, "$1 $2")
	title = strings.Replace(title, name[year[2]:year[3]], " ", 1)
	for {
		cleaned := cfnNoise.ReplaceAllString(title, " ")
		if cleaned == title {
			break
		}
		title = cleaned
	}
	title = strings.Trim(incmSpaces(title), " -–:,")
	// A name that says nothing of the design ("20 euro copper coin BU year
	// 2024") tells the coin from no other.
	if len(mintWords(title)) == 0 {
		return mintCoin{}, false
	}
	coin.Title = title
	// The Vatican strikes a topic's €2 and €25 coins to different designs.
	coin.DesignKey = strconv.FormatFloat(amount, 'f', -1, 64) + " " + mintDesignKey(title)
	return coin, true
}

// Match finds no photos for a coin being added: the shop's photos show both
// sides together, or the coin in its card, never one side each. They are
// offered to choose from in the photo search (see mintChoicePhotos).
func (s *CfnCoinPhotoService) Match(context.Context, MintPhotoQuery) (*MintPhoto, error) {
	return nil, nil
}

// ListPhoto is the shop's photo of the coin clearly described, for a list
// of coins (it shows both sides together), or "".
func (s *CfnCoinPhotoService) ListPhoto(ctx context.Context, query MintPhotoQuery) string {
	coins, err := s.Coins(ctx)
	if err != nil {
		return ""
	}
	if coin := matchMintCoin(coins, query); coin != nil {
		return coin.Obverse
	}
	return ""
}

// mintListPhotos is a mint whose photo of a coin is fit for a list of coins
// though not to be added to one.
type mintListPhotos interface {
	ListPhoto(ctx context.Context, query MintPhotoQuery) string
}

// Confirm has nothing to check.
func (s *CfnCoinPhotoService) Confirm(_ context.Context, photo *MintPhoto) *MintPhoto { return photo }
