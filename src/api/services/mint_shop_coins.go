package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// The mints' photos of the new releases outside the euro (Numista's
// thumbnails do not show in the browser): each mint's coins are read in the
// background, kept a week in the shared response cache, and each of its
// pages two months.
const (
	mintShopPageLimit    = 8 << 20
	mintShopTimeout      = 30 * time.Second
	mintShopReadTimeout  = 15 * time.Minute
	mintShopCoinsTTL     = 7 * 24 * time.Hour
	mintShopPageCacheTTL = 60 * 24 * time.Hour
	mintShopMemoryLife   = time.Hour
	mintShopRetry        = 30 * time.Minute
)

// MintPageClient reads pages of a mint's site.
type MintPageClient interface {
	// Page returns the page at path ("/sitemap.xml?…", "/shop/…").
	Page(ctx context.Context, path string) ([]byte, error)
}

// HTTPMintPageClient reads them over HTTP.
type HTTPMintPageClient struct {
	client  *http.Client
	baseURL string
}

// NewHTTPMintPageClient creates the client of the site at baseURL; a nil
// client gets a default one.
func NewHTTPMintPageClient(baseURL string, client *http.Client) *HTTPMintPageClient {
	if client == nil {
		client = &http.Client{Timeout: mintShopTimeout}
	}
	return &HTTPMintPageClient{client: client, baseURL: baseURL}
}

// Page returns one of the site's pages.
func (c *HTTPMintPageClient) Page(ctx context.Context, path string) ([]byte, error) {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return nil, fmt.Errorf("not a page of %s: %s", c.baseURL, path)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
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
		return nil, fmt.Errorf("%s%s: status %d", c.baseURL, path, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, mintShopPageLimit))
}

// mintShopCoin is a coin a mint sells or lists: its page, its number in the
// mint's catalogue and its name there (where the page is found by them),
// its year, face value (0 when the page does not say it), whether it is the
// coloured version, the words of its page's path, and its reverse's photo.
type mintShopCoin struct {
	Path    string   `json:"path,omitempty"`
	Number  string   `json:"number,omitempty"`
	Title   string   `json:"title,omitempty"`
	Year    int      `json:"year"`
	Value   float64  `json:"value,omitempty"`
	Colour  bool     `json:"colour,omitempty"`
	Words   []string `json:"words,omitempty"`
	Reverse string   `json:"reverse"`
	// Metal is the coin's kind of metal (gold, silver or base), where the mint says it.
	Metal string `json:"metal,omitempty"`
}

// ReleasePhotoSource gives some of the new releases outside the euro their
// mint's photos, read in the background.
type ReleasePhotoSource interface {
	// PhotosVersion starts reading the photos when due, and tells the
	// version of those read (it changes when a reading ends).
	PhotosVersion() int
	// WithPhotos gives the releases the photos read; facts is what
	// Numista's cached details say of a type.
	WithPhotos(releases []CoinRelease, facts func(typeID int) (NumistaTypeFacts, bool)) []CoinRelease
}

// mintShopReader reads a mint's coins in the background and keeps them.
type mintShopReader struct {
	// name is the mint, for the log; key, where its coins are kept.
	name  string
	key   string
	fetch func(ctx context.Context) ([]mintShopCoin, error)
	cache *NumistaResponseCache
	now   func() time.Time
	// logger notes the readings that failed.
	logger *Logger

	mu       sync.Mutex
	coins    []mintShopCoin
	loadedAt time.Time
	triedAt  time.Time
	loading  bool
	version  int
	loads    sync.WaitGroup
}

// setUp names the mint, where its coins are kept and how they are read.
func (r *mintShopReader) setUp(name, key string, cache *NumistaResponseCache, fetch func(ctx context.Context) ([]mintShopCoin, error)) {
	r.name, r.key, r.cache, r.fetch, r.now = name, key, cache, fetch, time.Now
}

// current returns the coins last read and their version, and starts reading
// them in the background when due.
func (r *mintShopReader) current() ([]mintShopCoin, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	due := r.coins == nil || r.now().Sub(r.loadedAt) >= mintShopMemoryLife
	if due && !r.loading && (r.triedAt.IsZero() || r.now().Sub(r.triedAt) >= mintShopRetry) {
		r.loading, r.triedAt = true, r.now()
		r.loads.Add(1)
		go r.load()
	}
	return r.coins, r.version
}

// currentVersion is the version of the coins read.
func (r *mintShopReader) currentVersion() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.version
}

// load reads the coins: those kept, while fresh; else the mint's, kept for
// a week. The reading is not made under the shared cache's lock, which it
// would hold for minutes.
func (r *mintShopReader) load() {
	defer r.loads.Done()
	ctx, cancel := context.WithTimeout(context.Background(), mintShopReadTimeout)
	defer cancel()
	var coins []mintShopCoin
	entry := r.cache.find(r.key)
	fresh := entry != nil && r.now().Sub(entry.FetchedAt) < mintShopCoinsTTL
	if fresh {
		if err := json.Unmarshal([]byte(entry.Payload), &coins); err != nil {
			fresh = false
		}
	}
	if !fresh {
		read, err := r.fetch(ctx)
		if err != nil {
			if r.logger != nil {
				r.logger.Warn("releases", "Could not read %s's coins: %v", r.name, err)
			}
			// What was kept before, rather than nothing.
			if entry != nil {
				_ = json.Unmarshal([]byte(entry.Payload), &coins)
			}
		} else {
			coins = read
			if body, err := json.Marshal(coins); err == nil {
				if err := r.cache.store.Save(&models.NumistaCacheEntry{Key: r.key, Payload: string(body), FetchedAt: r.now()}); err != nil && r.logger != nil {
					r.logger.Warn("releases", "Could not keep %s's coins: %v", r.name, err)
				}
			}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loading = false
	if coins == nil {
		return
	}
	r.coins, r.loadedAt = coins, r.now()
	r.version++
}

// keptMintPage is what parse makes of one of a mint's pages, kept under key
// for two months; ok is false when the page could not be read.
func keptMintPage[T any](ctx context.Context, cache *NumistaResponseCache, key string, read func(ctx context.Context) ([]byte, error), parse func([]byte) T) (value T, ok bool) {
	body, _, _, err := cache.Get(ctx, key, mintShopPageCacheTTL, func(ctx context.Context) ([]byte, error) {
		page, err := read(ctx)
		if err != nil {
			return nil, err
		}
		return json.Marshal(parse(page))
	})
	if err != nil || json.Unmarshal(body, &value) != nil {
		return value, false
	}
	return value, true
}

var (
	mintShopWord   = regexp.MustCompile(`[a-z0-9]+`)
	mintShopYear   = regexp.MustCompile(`^(19|20)\d\d$`)
	mintShopNumber = regexp.MustCompile(`^\d+$`)
)

// mintShopColours are the words that call a coin, or a release, the coloured version.
var mintShopColours = map[string]bool{
	"colour": true, "color": true, "coloured": true, "colored": true,
	"colourized": true, "colorized": true, "colourised": true, "colorised": true,
}

// mintShopColoured tells whether words call a coin the coloured version
// ("colourized", not "non-colourized").
func mintShopColoured(words []string) bool {
	for i, word := range words {
		if mintShopColours[word] && (i == 0 || words[i-1] != "non") {
			return true
		}
	}
	return false
}

// mintShopStopWords are the words of a release's title that tell nothing of its design.
var mintShopStopWords = map[string]bool{
	"the": true, "of": true, "and": true, "a": true, "an": true, "to": true, "in": true, "on": true, "for": true,
	"at": true, "by": true, "with": true, "uk": true, "coin": true, "charles": true, "iii": true, "s": true,
}

// mintShopMetalNote is what a title says of the metal of one of a design's
// versions (Numista's "Wuppertaler Schwebebahn, silver 925‰", "Equal
// Marriage; silver"): not what it marks.
var mintShopMetalNote = regexp.MustCompile(`(?i)\s*[,;]\s*(?:silver|gold)(?:\s*\d{3}\s*‰)?\s*$`)

// mintShopTopicWords are the words of a release's title that say what it
// marks: not its year, its colour, nor its metal.
func mintShopTopicWords(title string) []string {
	words := []string{}
	seen := map[string]bool{}
	for _, word := range mintShopWord.FindAllString(strings.ToLower(foldASCII(mintShopMetalNote.ReplaceAllString(title, ""))), -1) {
		if !mintShopStopWords[word] && !mintShopColours[word] && !mintShopYear.MatchString(word) && !seen[word] {
			seen[word] = true
			words = append(words, word)
		}
	}
	return words
}

// mintShopScore is how much of a release's title a coin's page names: the
// share of its words the path has, a run of them also by their initials
// ("Zoological Society of London", "zsl").
func mintShopScore(topic []string, coin mintShopCoin) float64 {
	if len(topic) == 0 {
		return 0
	}
	has := map[string]bool{}
	for _, word := range coin.Words {
		has[word] = true
	}
	matched := make([]bool, len(topic))
	for i, word := range topic {
		matched[i] = has[word]
	}
	for _, word := range coin.Words {
		if len(word) < 3 || mintShopNumber.MatchString(word) {
			continue
		}
		for start := 0; start+len(word) <= len(topic); start++ {
			initials := ""
			for _, topicWord := range topic[start : start+len(word)] {
				initials += topicWord[:1]
			}
			if initials == word {
				for i := start; i < start+len(word); i++ {
					matched[i] = true
				}
			}
		}
	}
	count := 0
	for _, ok := range matched {
		if ok {
			count++
		}
	}
	return float64(count) / float64(len(topic))
}

// mintShopDesign is what a coin's versions share: its page's path without
// its colour.
func mintShopDesign(coin mintShopCoin) string {
	return strings.NewReplacer("-colour", "", "-color", "").Replace(strings.ToLower(coin.Path))
}

// withMintShopPhotos gives a country's releases its mint's photo of their
// reverse (thumbnail asks for a copy sharp on a card): of the coin of their
// year and face value whose page names most of their title (at least half
// of its words, and more than any other design does), in the version the
// title says. A release that does not say it is coloured takes the version
// without colour first, its coloured one only when there is none (the
// pages are not always named alike); a coloured release, only its coloured
// version. A design two releases name goes to the one it names more, to
// neither when as much: no photo rather than another coin's.
func withMintShopPhotos(releases []CoinRelease, country string, coins []mintShopCoin, thumbnail string) []CoinRelease {
	if len(coins) == 0 {
		return releases
	}
	type choice struct {
		design string
		topic  string
		score  float64
		photo  string
	}
	// best is the design of the coins of a version that names a release most.
	best := func(release CoinRelease, year int, topic []string, colour bool) (choice, bool) {
		scores := map[string]float64{}
		photos := map[string]string{}
		for _, coin := range coins {
			if coin.Colour != colour || coin.Year != year || coin.Reverse == "" || (coin.Value != 0 && coin.Value != release.FaceValue) {
				continue
			}
			design := mintShopDesign(coin)
			scores[design], photos[design] = mintShopScore(topic, coin), coin.Reverse
		}
		top, second, design := 0.0, 0.0, ""
		for candidate, score := range scores {
			switch {
			case score > top:
				top, second, design = score, top, candidate
			case score > second:
				second = score
			}
		}
		if top < 0.5 || top == second {
			return choice{}, false
		}
		return choice{design: design, score: top, photo: photos[design]}, true
	}
	chosen := map[int]choice{}
	for i, release := range releases {
		if release.Country != country || len(release.From) < 4 {
			continue
		}
		year, err := strconv.Atoi(release.From[:4])
		if err != nil {
			continue
		}
		topic := mintShopTopicWords(release.Title)
		coloured := mintShopColoured(mintShopWord.FindAllString(strings.ToLower(release.Title), -1))
		mine, ok := best(release, year, topic, coloured)
		if !ok && !coloured {
			mine, ok = best(release, year, topic, true)
		}
		if ok {
			mine.topic = strings.Join(topic, " ")
			chosen[i] = mine
		}
	}
	// A design named by more than one release goes to the one naming it
	// most; releases named alike are its versions (in silver of two
	// finenesses), each of which has it.
	for i, mine := range chosen {
		alone := true
		for j, other := range chosen {
			if j != i && other.design == mine.design && other.score >= mine.score && other.topic != mine.topic {
				alone = false
				break
			}
		}
		if alone {
			releases[i].ImageURL = mine.photo + thumbnail
		}
	}
	return releases
}

var releaseMetalWord = regexp.MustCompile(`(?i)\b(gold|silver)\b`)

// releaseMetalOf is the kind of metal a release's title says ("…, silver
// 925‰"), else its type's composition, as Numista gives them; "" when
// neither says.
func releaseMetalOf(release CoinRelease, facts func(int) (NumistaTypeFacts, bool)) string {
	if metal := releaseMetalWord.FindString(release.Title); metal != "" {
		return strings.ToLower(metal)
	}
	for _, key := range release.Keys {
		if id, ok := numistaKeyTypeID(key); ok && facts != nil {
			if fact, known := facts(id); known && fact.Composition != "" {
				return releaseMetal(fact.Composition)
			}
		}
	}
	return ""
}

// withOnlyCoinOfItsKind gives a country's releases that have no photo of the
// mint yet (none starting with mintURL) the photo of the mint's only coin of
// their year, face value and metal (where the release says it), when no
// release has that photo already and the releases that would take it are
// named alike (a design's versions). A mint lists each of its coins of the
// year, and a country strikes one coin of a kind a year (Germany's €20 in
// gold, Spain's €200), so the only one is theirs; where there are two, or a
// release names another, none: no photo rather than another coin's.
func withOnlyCoinOfItsKind(releases []CoinRelease, country string, coins []mintShopCoin, facts func(int) (NumistaTypeFacts, bool), mintURL string) []CoinRelease {
	taken := map[string]bool{}
	for _, release := range releases {
		taken[release.ImageURL] = true
	}
	// The coin each release left would take, and the releases taking each.
	takes := map[int]mintShopCoin{}
	takers := map[string][]int{}
	for i, release := range releases {
		year, ok := issuedYear(release)
		if release.Country != country || !ok || strings.HasPrefix(release.ImageURL, mintURL) {
			continue
		}
		metal := releaseMetalOf(release, facts)
		same := []mintShopCoin{}
		for _, coin := range coins {
			if coin.Year == year && coin.Value == release.FaceValue && coin.Reverse != "" && (metal == "" || coin.Metal == metal) {
				same = append(same, coin)
			}
		}
		if len(same) == 1 && !taken[same[0].Reverse] {
			takes[i] = same[0]
			takers[same[0].Reverse] = append(takers[same[0].Reverse], i)
		}
	}
	for i, coin := range takes {
		alike := true
		for _, j := range takers[coin.Reverse] {
			alike = alike && strings.Join(mintShopTopicWords(releases[j].Title), " ") == strings.Join(mintShopTopicWords(releases[i].Title), " ")
		}
		if alike {
			releases[i].ImageURL = coin.Reverse
		}
	}
	return releases
}

// coinNameStopWords are the words of a name that do not tell a coin apart:
// of Spanish and English, and of the mints' names of their series and units
// ("250 ANIV. EEUU - …", "8 REALES", "AÑO GAUDÍ - …", "10 Euros - …").
var coinNameStopWords = map[string]bool{
	"de": true, "del": true, "la": true, "las": true, "el": true, "los": true, "y": true, "e": true, "en": true, "al": true,
	"the": true, "of": true, "and": true, "an": true, "to": true, "in": true, "on": true, "for": true, "at": true, "by": true, "with": true,
	"reales": true, "real": true, "escudos": true, "escudo": true, "ano": true, "aniv": true, "aniversario": true, "eeuu": true,
	"cent": true, "euro": true, "euros": true, "eur": true, "moneda": true, "monedas": true, "felipe": true, "vi": true,
}

// coinNameWords are the words of a name that tell a coin apart: in lower case,
// without accents, numbers ("2026", "150th"), single letters and stop words.
func coinNameWords(name string) []string {
	words := []string{}
	seen := map[string]bool{}
	for _, word := range mintShopWord.FindAllString(foldASCII(name), -1) {
		if len(word) > 1 && !coinNameNumber.MatchString(word) && !coinNameStopWords[word] && !seen[word] {
			seen[word] = true
			words = append(words, word)
		}
	}
	return words
}

// sameNameWord tells whether two words are one, in Spanish and English
// alike: the same, or sharing their first five letters or more, and three
// quarters of the shorter ("isabel" and "isabella", "academia" and "academy").
func sameNameWord(a, b string) bool {
	if a == b {
		return true
	}
	common := 0
	for common < len(a) && common < len(b) && a[common] == b[common] {
		common++
	}
	shorter := min(len(a), len(b))
	return common >= 5 && 4*common >= 3*shorter
}

// nameShare is the share of words that others has.
func nameShare(words, others []string) float64 {
	if len(words) == 0 {
		return 0
	}
	found := 0
	for _, word := range words {
		for _, other := range others {
			if sameNameWord(word, other) {
				found++
				break
			}
		}
	}
	return float64(found) / float64(len(words))
}

var coinNameNumber = regexp.MustCompile(`^\d`)

// withCoinsNamedAlike gives a country's releases the photo of the mint's coin
// of their year and face value that names most of their name, or whose name
// they name most ("B. DE GALVEZ 8 REALES" for "General Bernardo de Gálvez",
// "the Battle of Mohács" for "500th anniversary of the Battle of Mohács"),
// half of it at least and more than any other coin; a coin two releases
// name goes to the one naming it most, to both when named alike (a design's
// versions). Else none: no photo rather than another coin's.
func withCoinsNamedAlike(releases []CoinRelease, country string, coins []mintShopCoin) []CoinRelease {
	type choice struct {
		photo, topic string
		score        float64
	}
	chosen := map[int]choice{}
	for i, release := range releases {
		year, ok := issuedYear(release)
		if release.Country != country || !ok {
			continue
		}
		words := coinNameWords(release.Title)
		top, second, photo := 0.0, 0.0, ""
		for _, coin := range coins {
			if coin.Year != year || coin.Value != release.FaceValue {
				continue
			}
			score := max(nameShare(words, coin.Words), nameShare(coin.Words, words))
			switch {
			case score > top:
				top, second, photo = score, top, coin.Reverse
			case score > second:
				second = score
			}
		}
		if top >= 0.5 && top > second {
			chosen[i] = choice{photo: photo, topic: strings.Join(words, " "), score: top}
		}
	}
	for i, mine := range chosen {
		alone := true
		for j, other := range chosen {
			if j != i && other.photo == mine.photo && other.score >= mine.score && other.topic != mine.topic {
				alone = false
				break
			}
		}
		if alone {
			releases[i].ImageURL = mine.photo
		}
	}
	return releases
}
