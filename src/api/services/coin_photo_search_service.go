package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
)

const (
	defaultCommonsAPIURL  = "https://commons.wikimedia.org/w/api.php"
	commonsSearchCacheTTL = 7 * 24 * time.Hour
	commonsSearchLimit    = 12
	commonsResponseLimit  = 2 << 20
	commonsTimeout        = 15 * time.Second
	// Wikimedia asks clients to identify themselves with a way to learn more;
	// anonymous or browser-like agents are rate-limited much sooner.
	CommonsUserAgent = "OrlaNumis/1.0 (self-hosted coin collection app, based on https://github.com/briandenicola/Aurearia)"
)

// CommonsClient searches Wikimedia Commons files.
type CommonsClient interface {
	SearchFiles(ctx context.Context, query string, limit int) ([]byte, error)
}

// HTTPCommonsClient calls the Wikimedia Commons API.
type HTTPCommonsClient struct {
	client  *http.Client
	baseURL string
}

// NewHTTPCommonsClient creates a client; a nil client uses a default with a timeout.
func NewHTTPCommonsClient(client *http.Client) *HTTPCommonsClient {
	if client == nil {
		client = &http.Client{Timeout: commonsTimeout}
	}
	return &HTTPCommonsClient{client: client, baseURL: defaultCommonsAPIURL}
}

// SearchFiles returns the raw JSON of a file search with image details.
func (c *HTTPCommonsClient) SearchFiles(ctx context.Context, query string, limit int) ([]byte, error) {
	values := url.Values{
		"action":              {"query"},
		"format":              {"json"},
		"formatversion":       {"2"},
		"generator":           {"search"},
		"gsrnamespace":        {"6"},
		"gsrlimit":            {strconv.Itoa(limit)},
		"gsrsearch":           {query},
		"prop":                {"imageinfo"},
		"iiprop":              {"url|mime|extmetadata"},
		"iiurlwidth":          {"400"},
		"iiextmetadatafilter": {"Artist|LicenseShortName|Categories"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", CommonsUserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("commons search returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, commonsResponseLimit+1))
	if err != nil {
		return nil, err
	}
	if len(body) > commonsResponseLimit {
		return nil, errors.New("commons response exceeded limit")
	}
	return body, nil
}

// CoinPhotoSearchService finds real photos of a coin type: the Numista
// catalogue photos of a linked type, then matching Wikimedia Commons files.
type CoinPhotoSearchService struct {
	catalog *NumistaCatalogService
	commons CommonsClient
	cache   *NumistaResponseCache
	ecb     *EcbCoinPhotoService
	mints   []MintPhotoSource
}

// WithECB adds the ECB's images of €2 commemorative coins.
func (s *CoinPhotoSearchService) WithECB(ecb *EcbCoinPhotoService) *CoinPhotoSearchService {
	s.ecb = ecb
	return s
}

// WithMint adds a national mint's photos of the collector coins it sells.
func (s *CoinPhotoSearchService) WithMint(mint MintPhotoSource) *CoinPhotoSearchService {
	s.mints = append(s.mints, mint)
	return s
}

// commonsPhotoLimit bounds the Commons photos of all the searches made.
const commonsPhotoLimit = 24

// CoinPhotoQuery describes the coin whose photos to find.
type CoinPhotoQuery struct {
	Query         string
	NumistaTypeID int
	Lang          string
	// Year, Country, Denomination and Subject identify a €2 commemorative
	// coin on the ECB site; without a year the ECB is not searched.
	Year         int
	Country      string
	Denomination string
	Subject      string
	// Material helps tell a coin's silver version from its base-metal one.
	Material string
	// Banknote searches Commons for a banknote's photos, not a coin's.
	Banknote bool
	// CachedTypesOnly reads the Numista type from the cache only: no request
	// is made to Numista, so looking at many coins spends none of its quota.
	CachedTypesOnly bool
	// CoinID is the collection coin described, for callers that need it back.
	CoinID uint
}

// CoinPhotoQueryFor describes a collection coin for the photo search: its
// Numista type, year, country, denomination and subject (what follows " – "
// in its name, unless that is just the country).
func CoinPhotoQueryFor(coin *models.Coin) CoinPhotoQuery {
	query := CoinPhotoQuery{CoinID: coin.ID, Country: coin.Country, Denomination: coin.Denomination, Material: string(coin.Material), Lang: "en"}
	if coin.Year != nil {
		query.Year = *coin.Year
	}
	if _, detail, found := strings.Cut(coin.Name, " – "); found && !strings.EqualFold(strings.TrimSpace(detail), strings.TrimSpace(coin.Country)) {
		query.Subject = strings.TrimSpace(detail)
	}
	for _, ref := range coin.References {
		if strings.EqualFold(ref.Catalog, "Numista") {
			if id, err := strconv.Atoi(strings.TrimSpace(ref.Number)); err == nil && id > 0 {
				query.NumistaTypeID = id
			}
		}
	}
	return query
}

// NewCoinPhotoSearchService creates the service. catalog may be nil.
func NewCoinPhotoSearchService(catalog *NumistaCatalogService, commons CommonsClient, cache *NumistaResponseCache) *CoinPhotoSearchService {
	return &CoinPhotoSearchService{catalog: catalog, commons: commons, cache: cache}
}

// Search returns photos for a Numista type (when numistaTypeID > 0) and for
// the text query. Commons searches are cached for a week.
func (s *CoinPhotoSearchService) Search(ctx context.Context, query string, numistaTypeID int, lang string) models.CoinPhotoSearchResult {
	return s.SearchCoin(ctx, CoinPhotoQuery{Query: query, NumistaTypeID: numistaTypeID, Lang: lang})
}

// SearchCoin returns the ECB image of a €2 commemorative coin first, then the
// Numista catalogue photos of its type and Wikimedia Commons images, from the
// searches of commonsPhotoQueries in their order.
func (s *CoinPhotoSearchService) SearchCoin(ctx context.Context, coin CoinPhotoQuery) models.CoinPhotoSearchResult {
	query, numistaTypeID, lang := strings.Join(strings.Fields(coin.Query), " "), coin.NumistaTypeID, coin.Lang
	result := models.CoinPhotoSearchResult{Status: models.NumistaDataStatusOK, Query: query, Photos: []models.CoinPhotoCandidate{}}
	seen := map[string]bool{}
	add := func(photo models.CoinPhotoCandidate) {
		if photo.ImageURL == "" || seen[photo.ImageURL] {
			return
		}
		seen[photo.ImageURL] = true
		result.Photos = append(result.Photos, photo)
	}

	ecbPhotos := s.ecbPhotos(ctx, coin)
	for _, photo := range ecbPhotos {
		add(photo)
	}
	numistaType := s.numistaType(ctx, coin)
	if len(ecbPhotos) == 0 {
		mint, mintQuery, ok := s.mintQuery(coin, numistaType)
		if ok {
			// The coin the mint clearly has, chosen already; then the mint's
			// coins of its face value and year, to choose from.
			obverse, reverse := mintCandidates(s.matchMint(ctx, mint, mintQuery))
			for _, photo := range []*models.CoinPhotoCandidate{obverse, reverse} {
				if photo != nil {
					add(*photo)
				}
			}
			for _, photo := range s.mintChoicePhotos(ctx, mint, mintQuery) {
				add(photo)
			}
		}
	}

	if numistaTypeID > 0 && s.catalog != nil {
		pageURL, _ := models.CanonicalNumistaURL(numistaTypeID)
		for _, photo := range s.catalog.Photos(ctx, numistaTypeID, lang) {
			imageURL := photo.Picture
			if imageURL == "" {
				imageURL = photo.Thumbnail
			}
			add(models.CoinPhotoCandidate{
				Source:    models.CoinPhotoSourceNumista,
				Side:      photo.Side,
				Thumbnail: photo.Thumbnail,
				ImageURL:  imageURL,
				PageURL:   pageURL,
				Author:    photo.Copyright,
				License:   photo.License,
			})
		}
	}

	// Commons: the photos of each search that show this coin (see
	// commonsRelevance), the best first, in their order otherwise.
	type ranked struct {
		photo models.CoinPhotoCandidate
		score int
	}
	var kept []ranked
	keptURLs := map[string]bool{}
	queries := commonsPhotoQueries(coin)
	topic := commonsTopicWords(coin, numistaType)
	failed := 0
	for _, commonsQuery := range queries {
		if len(kept) >= commonsPhotoLimit {
			break
		}
		photos, err := s.searchCommons(ctx, commonsQuery)
		if err != nil {
			failed++
			continue
		}
		for _, photo := range photos {
			keep, score := commonsRelevance(coin, photo)
			// A coin of a subject ("Superman logo") is not another coin of its
			// face value and country (Asterix's).
			if len(topic) > 0 && len(mintMatchedWords(topic, photo.Title+" "+photo.Categories)) == 0 {
				keep = false
			}
			if !keep || keptURLs[photo.ImageURL] || len(kept) >= commonsPhotoLimit {
				continue
			}
			keptURLs[photo.ImageURL] = true
			kept = append(kept, ranked{photo, score})
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].score > kept[j].score })
	for _, entry := range kept {
		add(entry.photo)
	}
	if len(queries) > 0 && failed == len(queries) && len(result.Photos) == 0 {
		result.Status = models.NumistaDataStatusUnavailable
	}
	return result
}

// commonsBulkLimit is how many Commons photos are proposed for one item
// among many (Saúde › Completar dados › Fotografias).
const commonsBulkLimit = 4

// CommonsPhotos are the Wikimedia Commons photos sure enough to propose for
// an item among many, each to be checked before it is added: of a coin (or
// banknote) of the item's country and face value, as their titles or
// categories say, and of its year in their titles when it has one (a
// category's years, "Coins of Belgium (1948-1993)", span other coins); not
// of another part of its country ("East Germany" for Germany's); of its
// subject too, when a euro coin has one. The best first, at most commonsBulkLimit, each with
// the side its title names (obverse, reverse), "" when it names none or
// both. Without the item's country or face value, none: a search by name
// alone finds too many other coins. The Numista type is read from the cache
// only. coin.Country should be in English, as Commons names its categories.
func (s *CoinPhotoSearchService) CommonsPhotos(ctx context.Context, coin CoinPhotoQuery) []models.CoinPhotoCandidate {
	photos := []models.CoinPhotoCandidate{}
	if s.commons == nil || englishDenomination(coin.Denomination) == "" || strings.TrimSpace(coin.Country) == "" {
		return photos
	}
	coin.Query, coin.CachedTypesOnly = "", true
	topic := commonsTopicWords(coin, s.numistaType(ctx, coin))
	// The face value always; the year too when the item has one.
	enough := commonsValueScore
	if coin.Year > 0 {
		enough += commonsYearScore
	}
	type ranked struct {
		photo models.CoinPhotoCandidate
		score int
	}
	var kept []ranked
	seen := map[string]bool{}
	for _, query := range commonsPhotoQueries(coin) {
		found, err := s.searchCommons(ctx, query)
		if err != nil {
			continue
		}
		for _, photo := range found {
			keep, score := commonsRelevance(coin, photo)
			if !keep || score < enough || seen[photo.ImageURL] {
				continue
			}
			if len(topic) > 0 && len(mintMatchedWords(topic, photo.Title+" "+photo.Categories)) == 0 {
				continue
			}
			if (coin.Year > 0 && !commonsTitleHasYear(photo.Title, coin.Year)) || commonsOtherPart(coin.Country, photo.Title+" | "+photo.Categories) {
				continue
			}
			seen[photo.ImageURL] = true
			photo.Side = commonsPhotoSide(photo.Title)
			kept = append(kept, ranked{photo, score})
		}
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].score > kept[j].score })
	for _, entry := range kept {
		if len(photos) == commonsBulkLimit {
			break
		}
		photos = append(photos, entry.photo)
	}
	return photos
}

var (
	commonsObverseWords = regexp.MustCompile(`(?i)\b(obverse|obv|avers|anverso|vorderseite|front|droit|diritto|dritto)\b`)
	commonsReverseWords = regexp.MustCompile(`(?i)\b(reverse|rev|revers|reverso|ruckseite|rückseite|back|rovescio)\b`)
)

// commonsTitleHasYear tells whether a Commons file's title has the year, as
// a word of its own ("50 Pfennig (1950)", "1975-Spagna--1-peseta").
func commonsTitleHasYear(title string, year int) bool {
	text := strings.NewReplacer("_", " ", "-", " ").Replace(title)
	return regexp.MustCompile(`\b` + strconv.Itoa(year) + `\b`).MatchString(text)
}

// commonsOtherPart tells whether a Commons file is of another part of the
// item's country, or another country named after it: "East Germany",
// "North Korea", "South Sudan" for an item of Germany, Korea or Sudan (West
// Germany's coins are Germany's).
func commonsOtherPart(country, text string) bool {
	word := foldASCII(commonsCountryWord(country))
	own := foldASCII(country)
	folded := foldASCII(strings.NewReplacer("_", " ", "-", " ").Replace(text))
	for _, compass := range []string{"east", "north", "south"} {
		if strings.Contains(own, compass) {
			continue
		}
		if regexp.MustCompile(`\b` + compass + `\s+` + regexp.QuoteMeta(word) + `\b`).MatchString(folded) {
			return true
		}
	}
	return false
}

// A file named, as some collections do, with the side's initial last, in
// lower case after a hyphen ("1975-Spagna--1-peseta-d": diritto, the
// obverse; "-r", rovescio), not a mint's capital letter ("1950 D").
var commonsSideInitial = regexp.MustCompile(`-([dr])$`)

// commonsPhotoSide is the side a Commons file's title names: obverse,
// reverse, or "" when it names none, or both (a photo of the two sides).
func commonsPhotoSide(title string) string {
	if initial := commonsSideInitial.FindStringSubmatch(strings.TrimSpace(title)); initial != nil {
		if initial[1] == "d" {
			return string(models.ImageTypeObverse)
		}
		return string(models.ImageTypeReverse)
	}
	text := strings.NewReplacer("_", " ", "-", " ").Replace(title)
	obverse, reverse := commonsObverseWords.MatchString(text), commonsReverseWords.MatchString(text)
	switch {
	case obverse && !reverse:
		return string(models.ImageTypeObverse)
	case reverse && !obverse:
		return string(models.ImageTypeReverse)
	}
	return ""
}

func (s *CoinPhotoSearchService) searchCommons(ctx context.Context, query string) ([]models.CoinPhotoCandidate, error) {
	digest := sha256.Sum256([]byte(strings.ToLower(query)))
	// v2: the searches kept carry each file's categories.
	body, _, _, err := s.cache.Get(ctx, "commons:v2:"+hex.EncodeToString(digest[:]), commonsSearchCacheTTL, func(ctx context.Context) ([]byte, error) {
		return s.commons.SearchFiles(ctx, query, commonsSearchLimit)
	})
	if err != nil {
		return nil, err
	}
	return parseCommonsPhotos(body)
}

var commonsImageMimes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

func parseCommonsPhotos(body []byte) ([]models.CoinPhotoCandidate, error) {
	var response struct {
		Query struct {
			Pages []struct {
				Title     string `json:"title"`
				Index     int    `json:"index"`
				ImageInfo []struct {
					Mime           string `json:"mime"`
					URL            string `json:"url"`
					ThumbURL       string `json:"thumburl"`
					DescriptionURL string `json:"descriptionurl"`
					ExtMetadata    map[string]struct {
						Value json.RawMessage `json:"value"`
					} `json:"extmetadata"`
				} `json:"imageinfo"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	pages := response.Query.Pages
	// Pages come keyed by title; "index" is the search rank.
	for i := 1; i < len(pages); i++ {
		for j := i; j > 0 && pages[j].Index < pages[j-1].Index; j-- {
			pages[j], pages[j-1] = pages[j-1], pages[j]
		}
	}
	photos := []models.CoinPhotoCandidate{}
	for _, page := range pages {
		if len(page.ImageInfo) == 0 {
			continue
		}
		info := page.ImageInfo[0]
		if !commonsImageMimes[info.Mime] || httpsOnly(info.URL) == "" {
			continue
		}
		metadata := func(name string) string {
			var value string
			if field, ok := info.ExtMetadata[name]; ok && json.Unmarshal(field.Value, &value) == nil {
				return plainText(value, 200)
			}
			return ""
		}
		thumbnail := httpsOnly(info.ThumbURL)
		if thumbnail == "" {
			thumbnail = info.URL
		}
		photos = append(photos, models.CoinPhotoCandidate{
			Source:     models.CoinPhotoSourceWikimedia,
			Thumbnail:  thumbnail,
			ImageURL:   info.URL,
			PageURL:    httpsURL(info.DescriptionURL),
			Title:      commonsFileTitle(page.Title),
			Author:     metadata("Artist"),
			License:    metadata("LicenseShortName"),
			Categories: rawMetadata(info.ExtMetadata["Categories"].Value),
		})
	}
	return photos, nil
}

var (
	htmlTag         = regexp.MustCompile(`<[^>]*>`)
	photoQueryNoise = regexp.MustCompile(`[()\[\]{}"“”'’,;:/–—-]+`)
)

// rawMetadata reads an extmetadata string ("Coins of Austria|Self-published
// work"), "" when absent.
func rawMetadata(raw json.RawMessage) string {
	var value string
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

// plainText turns Commons' HTML metadata ("<a href=…>Name</a>") into text.
func plainText(value string, max int) string {
	text := strings.Join(strings.Fields(html.UnescapeString(htmlTag.ReplaceAllString(value, " "))), " ")
	if runes := []rune(text); len(runes) > max {
		text = string(runes[:max-1]) + "…"
	}
	return text
}

func commonsFileTitle(title string) string {
	title = strings.TrimPrefix(title, "File:")
	if dot := strings.LastIndex(title, "."); dot > 0 {
		title = title[:dot]
	}
	return title
}

// httpsURL accepts Commons' protocol-relative links ("//commons…").
func httpsURL(value string) string {
	if strings.HasPrefix(value, "//") {
		value = "https:" + value
	}
	return httpsOnly(value)
}

// simplifyPhotoQuery drops punctuation that makes Commons' full-text search
// miss, e.g. "Semis - Augustus (Gaius Caesar)" → "Semis Augustus Gaius Caesar".
func simplifyPhotoQuery(query string) string {
	return strings.Join(strings.Fields(photoQueryNoise.ReplaceAllString(query, " ")), " ")
}

var twoEuroDenomination = regexp.MustCompile(`(?i)^\s*2\s*(€|eur|euro|euros)\b`)

// ecbPhotos finds the coin on the ECB's €2 commemorative pages. Only €2
// coins of a single year with a subject qualify, so a regular €2 coin never
// gets a commemorative's image.
func (s *CoinPhotoSearchService) ecbPhotos(ctx context.Context, coin CoinPhotoQuery) []models.CoinPhotoCandidate {
	if s.ecb == nil || coin.Year == 0 {
		return nil
	}
	query := EcbPhotoQuery{Year: coin.Year, Country: coin.Country, Subject: coin.Subject}
	commemorative := strings.TrimSpace(coin.Subject) != ""
	denomination := coin.Denomination
	if numistaType := s.numistaType(ctx, coin); numistaType != nil {
		query.Title = numistaType.Title
		if query.Country == "" {
			query.Country = numistaType.Issuer.Code
		}
		if denomination == "" {
			denomination = numistaType.Title
		}
		commemorative = numistaType.MinYear != nil && numistaType.MaxYear != nil && *numistaType.MinYear == *numistaType.MaxYear
	}
	if !commemorative || !twoEuroDenomination.MatchString(denomination) {
		return nil
	}
	photos, err := s.ecb.Match(ctx, query)
	if err != nil {
		return nil
	}
	return photos
}

// ExactPhoto returns the photo a source identifies as this very coin (the
// ECB's image of a €2 commemorative), or nil.
func (s *CoinPhotoSearchService) ExactPhoto(ctx context.Context, coin CoinPhotoQuery) *models.CoinPhotoCandidate {
	for _, photo := range s.ecbPhotos(ctx, coin) {
		if photo.Match == models.CoinPhotoMatchExact {
			return &photo
		}
	}
	return nil
}

// OfficialPhotos returns the ECB's images of a euro coin: its obverse (the
// €2 commemorative it is, or its country's regular design) and its common
// reverse; nil for a side the ECB has no image of.
func (s *CoinPhotoSearchService) OfficialPhotos(ctx context.Context, coin CoinPhotoQuery) (obverse, reverse *models.CoinPhotoCandidate) {
	if coin.Year == 0 {
		return nil, nil
	}
	country, denomination := coin.Country, coin.Denomination
	// A coin named after its country only, or of a value with no
	// commemoratives, has the regular design.
	regular := strings.TrimSpace(coin.Subject) == "" || !twoEuroDenomination.MatchString(denomination)
	numistaType := s.numistaType(ctx, coin)
	if numistaType != nil {
		regular = RegularEuroType(numistaType.Title, numistaType.MinYear, numistaType.MaxYear)
		if denomination == "" {
			denomination = numistaType.Title
		}
		if country == "" {
			country = numistaType.Issuer.Name
		}
	}
	if regular {
		if image, page := EcbNationalSideImage(denomination, coin.Year, country); image != "" {
			obverse = ecbOfficialPhoto(models.ImageTypeObverse, image, page)
		}
	} else {
		obverse = s.ExactPhoto(ctx, coin)
	}
	if image, page := EcbCommonSideImage(denomination, coin.Year, country); image != "" {
		reverse = ecbOfficialPhoto(models.ImageTypeReverse, image, page)
	}
	// Recent collector coins: their mint's own photos.
	if obverse == nil {
		if mintObverse, mintReverse := mintCandidates(s.mintPhoto(ctx, coin, numistaType)); mintObverse != nil {
			obverse, reverse = mintObverse, mintReverse
		}
	}
	return obverse, reverse
}

// numistaType returns the coin's Numista type, from the cache when it can.
func (s *CoinPhotoSearchService) numistaType(ctx context.Context, coin CoinPhotoQuery) *models.NumistaCatalogType {
	if coin.NumistaTypeID <= 0 || s.catalog == nil {
		return nil
	}
	if coin.CachedTypesOnly {
		return s.catalog.cachedTypeDetail(coin.NumistaTypeID, coin.Lang)
	}
	numistaType, err := s.catalog.knownTypeDetail(ctx, coin.NumistaTypeID, coin.Lang)
	if err != nil {
		return nil
	}
	return numistaType
}

// mintPhoto finds a coin in its mint's catalogue, by its Numista type when
// it has one, else by its own fields.
func (s *CoinPhotoSearchService) mintPhoto(ctx context.Context, coin CoinPhotoQuery, numistaType *models.NumistaCatalogType) (MintPhotoSource, *MintPhoto) {
	mint, query, ok := s.mintQuery(coin, numistaType)
	if !ok {
		return nil, nil
	}
	return s.matchMint(ctx, mint, query)
}

// mintQuery is the coin's mint and the coin as its catalogue is searched
// for, by its Numista type when it has one, else by its own fields; ok is
// false when the app reads no mint of its country or it has no face value.
func (s *CoinPhotoSearchService) mintQuery(coin CoinPhotoQuery, numistaType *models.NumistaCatalogType) (MintPhotoSource, MintPhotoQuery, bool) {
	query, ok := mintQueryForType(numistaType)
	mint := mintSourceFor(s.mints, coin.Country)
	if numistaType != nil {
		mint = mintSourceFor(s.mints, numistaType.Issuer.Code, numistaType.Issuer.Name)
		// Numista's first year can be the year before the one on the coin.
		if coin.Year != 0 && coin.Year != query.Year {
			query.AltYears = []int{coin.Year}
		}
	} else {
		query = MintPhotoQuery{Year: coin.Year, Value: MintFaceValue(coin.Denomination), Metal: coin.Material, Topic: coin.Subject}
		if query.Topic == "" {
			query.Topic = MintTopic(coin.Query)
		}
		ok = query.Value > 0
	}
	return mint, query, mint != nil && ok
}

// matchMint returns the mint's photos of the coin it clearly has, confirmed, or nil.
func (s *CoinPhotoSearchService) matchMint(ctx context.Context, mint MintPhotoSource, query MintPhotoQuery) (MintPhotoSource, *MintPhoto) {
	photo, _ := mint.Match(ctx, query)
	if photo == nil {
		return nil, nil
	}
	return mint, mint.Confirm(ctx, photo)
}

// mintCatalogue is a mint whose whole catalogue can be read.
type mintCatalogue interface {
	Coins(ctx context.Context) ([]mintCoin, error)
}

// mintChoicePhotos are the photos of the mint's coins of the coin's face
// value and year, the closest first, each named as the mint names its design:
// the coin is often one of them when none is clearly it ("Superman" is one
// of the Monnaie de Paris's six Superman coins).
func (s *CoinPhotoSearchService) mintChoicePhotos(ctx context.Context, mint MintPhotoSource, query MintPhotoQuery) []models.CoinPhotoCandidate {
	catalogue, ok := mint.(mintCatalogue)
	if !ok {
		return nil
	}
	coins, err := catalogue.Coins(ctx)
	if err != nil {
		return nil
	}
	var photos []models.CoinPhotoCandidate
	for _, coin := range mintChoices(coins, query) {
		name := mintDesignName(coin)
		if coin.Variant != "" {
			name += " (" + coin.Variant + ")"
		}
		for _, side := range []struct{ side, image string }{{"obverse", coin.Obverse}, {"reverse", coin.Reverse}} {
			if side.image == "" {
				continue
			}
			photos = append(photos, models.CoinPhotoCandidate{
				Source: mint.Source(), Side: side.side, Thumbnail: mint.Thumbnail(side.image), ImageURL: side.image, PageURL: coin.PageURL,
				Title: name, Author: mint.Credit(),
			})
		}
	}
	return photos
}

// commonsTopicWords are the words of what a euro coin shows ("superman",
// "logo" in "10 Euros (DC Comics, Superman logo)"): its subject, else its
// Numista type's or the searched text's words in brackets; none for a coin
// known by its face value alone. Older coins, which Commons names in its own
// words ("Semis - Augustus (Gaius Caesar)"), have none either.
func commonsTopicWords(coin CoinPhotoQuery, numistaType *models.NumistaCatalogType) []string {
	euro := MintFaceValue(coin.Denomination) > 0 || MintFaceValue(coin.Query) > 0 ||
		(numistaType != nil && strings.Contains(foldASCII(numistaType.Currency), "euro"))
	if !euro {
		return nil
	}
	text := coin.Subject
	if text == "" && numistaType != nil {
		text = MintTopic(numistaType.Title)
	}
	if text == "" {
		if open, end := strings.Index(coin.Query, "("), strings.LastIndex(coin.Query, ")"); open >= 0 && end > open {
			text = coin.Query[open+1 : end]
		}
	}
	country := foldASCII(strings.ToLower(commonsCountryWord(coin.Country)))
	var words []string
	for _, word := range mintWords(MintTitleSubject(text)) {
		if !unicode.IsDigit(rune(word[0])) && word != country {
			words = append(words, word)
		}
	}
	return uniqueStrings(words)
}

func ecbOfficialPhoto(side models.ImageType, image, page string) *models.CoinPhotoCandidate {
	return &models.CoinPhotoCandidate{
		Source: models.CoinPhotoSourceECB, Side: string(side), Thumbnail: image, ImageURL: image, PageURL: page,
		Author: "European Central Bank", Match: models.CoinPhotoMatchExact,
	}
}
