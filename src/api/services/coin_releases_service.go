package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
)

// New and upcoming coins, from the lists the app already reads for official
// photos: the ECB's €2 commemorative coins of the year and the collector
// coins the mints of Portugal (INCM), France (Monnaie de Paris) and Austria
// (Münze Österreich) sell; and the year's coins Numista knows of: the €2
// coins until the ECB lists them, the other countries' collector coins.
const (
	CoinReleaseSourceECB = "ecb"
	// CoinReleaseSourceNumista is Numista's catalogue: Portugal's coins in
	// escudos, every euro country's €5, €10 and €20, and the year's €2 coins
	// the ECB has not listed yet.
	CoinReleaseSourceNumista = "numista"
	// A coin is a commemorative (circulating) one, or a collector
	// (non-circulating) one.
	CoinReleaseKindCommemorative = "commemorative"
	CoinReleaseKindCollector     = "collector"
	// CoinReleaseGroupMints is the group of the mints' collector coins; each
	// release names its mint (models.CoinPhotoSource…).
	CoinReleaseGroupMints = "mints"
	// CoinReleaseGroupOthers is the commemoratives of the countries outside
	// the euro (the United Kingdom, Switzerland, the United States, Canada…).
	CoinReleaseGroupOthers = "others"
	// The lists change a few times a month; they are read again after an hour.
	coinReleasesLifetime = time.Hour
	// The new releases are the coins out in the last twelve months and those
	// due in the next three (see releaseWindow).
	releaseMonthsBack  = 12
	releaseMonthsAhead = 3
	// The catalogue of every coin is read again after six hours.
	coinCatalogueLifetime = 6 * time.Hour
	// The year's coins from Numista are read again (in the background)
	// after a day, or after a quarter of an hour when a search failed; its
	// searches are kept a week.
	numistaYearCoinsLifetime = 24 * time.Hour
	numistaYearCoinsRetry    = 15 * time.Minute
)

// MintReleaseSource is a mint's catalogue of the coins it sells.
type MintReleaseSource interface {
	Coins(ctx context.Context) ([]mintCoin, error)
	// Country is the ECB name of the mint's country; Source names the mint.
	Country() string
	Source() string
	Thumbnail(image string) string
}

// CoinRelease is a coin the ECB lists or a mint sells, issued lately or to come.
type CoinRelease struct {
	Source string `json:"source" enums:"ecb,incm,mdp,moe,cfn,numista"`
	Kind   string `json:"kind" enums:"commemorative,collector"`
	// Country is the issuing country's ISO code ("PT"); "" for a joint issue
	// of the euro area countries.
	Country string `json:"country"`
	// Title is what the coin shows: the ECB's feature (in English) or the
	// mint's name for the design.
	Title string `json:"title"`
	// TitlePT is the ECB's feature in Portuguese, when its Portuguese page
	// gives it; the other sources have none.
	TitlePT string `json:"titlePt,omitempty"`
	// Variants are the finishes and metals a mint sells the design in ("BNC", "Prata Proof").
	Variants []string `json:"variants,omitempty"`
	// FaceValue is the lowest of the design's face values; FaceValues all of
	// them, from the lowest, when there are several.
	FaceValue  float64   `json:"faceValue"`
	FaceValues []float64 `json:"faceValues,omitempty"`
	// Currency is the face value's, when not euros: "PTE" for escudos.
	Currency string `json:"currency,omitempty"`
	// Metals are the kinds of metal the design is struck in: gold, silver or
	// a base metal (cupronickel, nickel brass, copper…); none when the mint
	// does not say.
	Metals []string `json:"metals,omitempty" enums:"gold,silver,base"`
	// SpecialFinish is true when every coin of the release is in a
	// collector's finish: proof or "flor de cunho" (FDC), as the mint says.
	SpecialFinish bool   `json:"specialFinish,omitempty"`
	ImageURL      string `json:"imageUrl"`
	PageURL       string `json:"pageUrl"`
	// From and To are the first and last month of the issue period ("2025-10"
	// and "2025-12" for "Fourth quarter of 2025"); the same month when it is
	// known; January to December when only the year is.
	From string `json:"from" example:"2025-10"`
	To   string `json:"to" example:"2025-12"`
	// IssueText is the period as the ECB writes it, in English.
	IssueText string `json:"issueText,omitempty"`
	// Volume is how many are struck, when the source says.
	Volume int64 `json:"volume,omitempty"`
	// Upcoming is true before the issue period starts, and during a month or
	// a quarter of issue until it ends.
	Upcoming bool `json:"upcoming"`
	// Owned is true when a coin of the collection is this one.
	Owned bool `json:"owned"`
	// Wishlist is true when a coin of the wishlist is this one;
	// WishlistCoinID is that coin, to take it off the wishlist.
	Wishlist       bool `json:"wishlist"`
	WishlistCoinID uint `json:"wishlistCoinId,omitempty"`
	// Keys identify the coin in the official photos found for a collection
	// coin: the ECB images of a €2 commemorative, the shop pages of a mint's design.
	Keys []string `json:"-"`
	// ID identifies a coin of the catalogue (its first key), to hide it or
	// join it to another.
	ID string `json:"id,omitempty"`
	// SameAs is, for a coin the user joined to another, that one's id.
	SameAs string `json:"sameAs,omitempty"`
}

// CoinReleaseGroup is the €2 coins (source "ecb"), the mints' collector
// coins, or the commemoratives of the countries outside the euro (source
// "others", from Numista): those out in the last twelve months and those
// due in the next three; a coin known by its year only, of the ECB's lists
// of this year and the last, a mint's from this year on, Numista's of this
// year (the euro's) or of this year and the last (outside the euro).
type CoinReleaseGroup struct {
	Source string `json:"source" enums:"ecb,mints,others"`
	// Year is the year of the ECB's latest list. The €2 coins are those of
	// its lists (of this year and the last), and the mints' and Numista's
	// €2 coins it does not list yet.
	Year     int           `json:"year"`
	Releases []CoinRelease `json:"releases"`
}

// CoinReleasesService lists new and upcoming coins.
type CoinReleasesService struct {
	ecb     *EcbCoinPhotoService
	mints   []MintReleaseSource
	numista *NumistaCatalogService
	logger  *Logger
	now     func() time.Time

	mu       sync.Mutex
	groups   []CoinReleaseGroup
	loadedAt time.Time

	catalogueMu       sync.Mutex
	catalogue         []CoinRelease
	catalogueLoadedAt time.Time
	// numistaComplete is true once Numista has listed everything the
	// catalogue asks it for (Portugal's escudos, every country's €5, €10 and
	// €20) and described the coins a mint may name in its own language.
	numistaComplete bool

	// topicsRunning is true while topics are asked for in the background;
	// topics waits for them.
	topicsMu      sync.Mutex
	topicsRunning bool
	topics        sync.WaitGroup

	// The coins first struck this year that Numista lists, every euro
	// country's (see numistaYearCoins), read in the background; version
	// counts the readings, so that the lists built before are built again.
	yearCoinsMu       sync.Mutex
	yearCoinsYear     int
	yearTwoEuro       []CoinRelease
	yearCollector     []CoinRelease
	yearCoinsLoadedAt time.Time
	yearCoinsLoading  bool
	yearCoinsVersion  int
	yearCoinsLoads    sync.WaitGroup
	// The version of Numista's coins of the year the releases and the catalogue were built with.
	groupsYearCoinsVersion    int
	catalogueYearCoinsVersion int
	// photoSources give Numista's new releases their mints' photos (the
	// countries outside the euro, and those of the euro whose mint the app
	// does not otherwise read); the version of them the releases were built with.
	photoSources        []ReleasePhotoSource
	groupsPhotosVersion int

	// The coins of other currencies (see currencyCoins), when the catalogue
	// has them: their searches read in the background; version counts the
	// readings, so that the catalogue built before is built again.
	withCurrencies   bool
	currencyMu       sync.Mutex
	currencyLoading  bool
	currencyLoadedAt time.Time
	currencyVersion  int
	currencyLoads    sync.WaitGroup
	// currencyWanted are the catalogues the user opened while still to be
	// read ("GB|GBP"), and when: read before the others.
	currencyWanted map[string]time.Time
	// currencyPending tells, of each catalogue the coins were last listed
	// from, whether it is still to be read.
	currencyPending map[string]bool
	// How many requests the readings may make a day (0: currencyDailyRequests);
	// those made each day are kept with Numista's answers.
	currencyDailyLimit int
	// numistaKeys counts the Numista keys set: the day's share is each one's;
	// dailyShare is that share, as the admin set it.
	numistaKeys              func() int
	dailyShare               func() int
	catalogueCurrencyVersion int
	groupsCurrencyVersion    int
}

// WithNumista adds Portugal's coins in escudos, from Numista's catalogue, to
// the catalogue.
func (s *CoinReleasesService) WithNumista(numista *NumistaCatalogService) *CoinReleasesService {
	s.numista = numista
	return s
}

// WithCurrencies adds to the catalogue the commemoratives of other
// currencies (see currencyCatalogues), read from Numista in the background.
func (s *CoinReleasesService) WithCurrencies() *CoinReleasesService {
	s.withCurrencies = true
	return s
}

// WithNumistaKeys tells how many Numista keys are set: the other
// currencies' readings may make a day's share of requests for each.
func (s *CoinReleasesService) WithNumistaKeys(count func() int) *CoinReleasesService {
	s.numistaKeys = count
	return s
}

// WithDailyShare reads how many requests a day, for each key, the other
// currencies' readings may make.
func (s *CoinReleasesService) WithDailyShare(share func() int) *CoinReleasesService {
	s.dailyShare = share
	return s
}

// WithReleasePhotos shows the new releases outside the euro with their
// mints' photos, read in the background: the Royal Mint's of the United
// Kingdom's, the Royal Canadian Mint's of Canada's, the Bank of Russia's of
// Russia's.
func (s *CoinReleasesService) WithReleasePhotos(sources ...ReleasePhotoSource) *CoinReleasesService {
	s.photoSources = append(s.photoSources, sources...)
	return s
}

// cachedTypeFacts is what Numista's cached details say of a type.
func (s *CoinReleasesService) cachedTypeFacts(typeID int) (NumistaTypeFacts, bool) {
	if s.numista == nil {
		return NumistaTypeFacts{}, false
	}
	return s.numista.CachedTypeFacts(typeID)
}

// WithLogger notes the searches of the year's coins Numista did not answer.
func (s *CoinReleasesService) WithLogger(logger *Logger) *CoinReleasesService {
	s.logger = logger
	return s
}

// NewCoinReleasesService creates the service; ecb may be nil.
func NewCoinReleasesService(ecb *EcbCoinPhotoService, mints ...MintReleaseSource) *CoinReleasesService {
	return &CoinReleasesService{ecb: ecb, mints: mints, now: time.Now}
}

// Releases returns the €2 coins (the ECB's commemoratives of this year and
// the last, the mints' €2 coins it does not list yet, and Numista's of this
// year for the countries neither lists) and the collector coins (the mints',
// and Numista's of this year for the other countries), those to come first
// (soonest first), then the newest. A source that cannot be read adds nothing.
// Numista's coins of the year are read (in the background) for the page that
// shows them.
func (s *CoinReleasesService) Releases(ctx context.Context) []CoinReleaseGroup {
	return s.releases(ctx, true)
}

// releases is Releases; readYearCoins starts reading Numista's coins of the
// year when they are due, where it is false they are taken as last read.
func (s *CoinReleasesService) releases(ctx context.Context, readYearCoins bool) []CoinReleaseGroup {
	s.mu.Lock()
	defer s.mu.Unlock()
	numistaTwoEuro, numistaCollector, version := s.numistaYearCoins(readYearCoins)
	currencies := s.currencyCoinsVersion()
	// Versions only grow: their sum changes when any does.
	photos := 0
	for _, source := range s.photoSources {
		photos += source.PhotosVersion()
	}
	if s.groups == nil || s.now().Sub(s.loadedAt) >= coinReleasesLifetime || version != s.groupsYearCoinsVersion || currencies != s.groupsCurrencyVersion || photos != s.groupsPhotosVersion {
		mints := s.mintReleases(ctx)
		twoEuro, collector := withMintTwoEuroCoins(s.ecbReleases(ctx), mints)
		twoEuro.Releases = withNumistaTwoEuroCoins(twoEuro.Releases, numistaTwoEuro)
		withMintTwoEuroPhotos(twoEuro.Releases, mintTwoEuroCoins(mints.Releases))
		collector.Releases = s.withNumistaCollectorCoins(collector.Releases, numistaCollector)
		// Numista's coins of the countries whose mint the app reads apart.
		for _, source := range s.photoSources {
			twoEuro.Releases = source.WithPhotos(twoEuro.Releases, s.cachedTypeFacts)
			collector.Releases = source.WithPhotos(collector.Releases, s.cachedTypeFacts)
		}
		sortReleases(twoEuro.Releases)
		sortReleases(collector.Releases)
		groups := []CoinReleaseGroup{twoEuro, collector}
		// The countries outside the euro, once Numista has listed theirs.
		if others := s.recentCurrencyCoins(ctx); len(others) > 0 {
			for _, source := range s.photoSources {
				others = source.WithPhotos(others, s.cachedTypeFacts)
			}
			sortReleases(others)
			groups = append(groups, CoinReleaseGroup{Source: CoinReleaseGroupOthers, Year: s.now().Year(), Releases: others})
		}
		since, until := releaseWindow(s.now())
		for i := range groups {
			groups[i].Releases = withinReleaseWindow(groups[i].Releases, since, until)
		}
		s.groups, s.loadedAt, s.groupsYearCoinsVersion, s.groupsCurrencyVersion, s.groupsPhotosVersion = groups, s.now(), version, currencies, photos
	}
	// Callers mark the coins they own: each gets its own copy.
	groups := make([]CoinReleaseGroup, len(s.groups))
	for i, group := range s.groups {
		groups[i] = group
		groups[i].Releases = append([]CoinRelease{}, group.Releases...)
	}
	return groups
}

// MarkOwned flags the releases a collection coin is: the ECB image of a €2
// commemorative, or the mint's page of a collector coin, that the official
// photo search finds for it.
func (s *CoinReleasesService) MarkOwned(ctx context.Context, groups []CoinReleaseGroup, coins []CoinPhotoQuery, photos *CoinPhotoSearchService) {
	owned := s.OwnedKeys(ctx, coins, photos)
	for g := range groups {
		MarkOwnedReleases(groups[g].Releases, owned)
	}
}

// MarkOwnedReleases flags the releases one of the owned keys (see OwnedKeys) identifies.
func MarkOwnedReleases(releases []CoinRelease, owned map[string]uint) {
	for r := range releases {
		releases[r].Owned = releases[r].Owned || identified(releases[r], owned)
	}
}

// MarkWishlistReleases flags the releases one of the wishlist's keys (see
// OwnedKeys, given the wishlist's coins) identifies.
func MarkWishlistReleases(releases []CoinRelease, wishlist map[string]uint) {
	for r := range releases {
		if coinID, ok := identifiedBy(releases[r], wishlist); ok {
			releases[r].Wishlist = true
			if releases[r].WishlistCoinID == 0 {
				releases[r].WishlistCoinID = coinID
			}
		}
	}
}

func identified(release CoinRelease, keys map[string]uint) bool {
	_, ok := identifiedBy(release, keys)
	return ok
}

// identifiedBy returns the coin of the first of the release's keys found.
func identifiedBy(release CoinRelease, keys map[string]uint) (uint, bool) {
	for _, key := range release.Keys {
		if coinID, ok := keys[key]; ok {
			return coinID, true
		}
	}
	return 0, false
}

// MarkWishlist flags the releases a coin of the wishlist is.
func (s *CoinReleasesService) MarkWishlist(ctx context.Context, groups []CoinReleaseGroup, coins []CoinPhotoQuery, photos *CoinPhotoSearchService) {
	wishlist := s.OwnedKeys(ctx, coins, photos)
	for g := range groups {
		MarkWishlistReleases(groups[g].Releases, wishlist)
	}
}

// OwnedKeys finds what identifies each collection coin among the releases:
// its Numista type, and the ECB image of a €2 commemorative or the mint's
// page of a collector coin that the official photo search (when given) finds
// for it. Each key maps to the coin (its CoinID).
func (s *CoinReleasesService) OwnedKeys(ctx context.Context, coins []CoinPhotoQuery, photos *CoinPhotoSearchService) map[string]uint {
	owned := map[string]uint{}
	mintCountries := map[string]bool{}
	for _, mint := range s.mints {
		mintCountries[mint.Country()] = true
	}
	for _, coin := range coins {
		if coin.NumistaTypeID > 0 {
			owned[numistaReleaseKey(coin.NumistaTypeID)] = coin.CoinID
		}
		// Only €2 coins and coins of a mint's country can be one of the releases.
		if photos == nil || !twoEuroDenomination.MatchString(coin.Denomination) && !mintCountries[EcbCountryName(coin.Country)] {
			continue
		}
		obverse, _ := photos.OfficialPhotos(ctx, coin)
		if obverse == nil {
			continue
		}
		switch obverse.Source {
		case models.CoinPhotoSourceECB:
			owned[obverse.ImageURL] = coin.CoinID
		case models.CoinPhotoSourceINCM, models.CoinPhotoSourceMDP, models.CoinPhotoSourceMOE:
			owned[obverse.PageURL] = coin.CoinID
		}
	}
	return owned
}

// Catalogue lists every €2 commemorative coin the ECB has published since
// 2004, each country's own (a joint issue once for each country), and every
// collector coin the mints sell, newest first. It is read at most every six
// hours; each call gets its own copy.
func (s *CoinReleasesService) Catalogue(ctx context.Context) []CoinRelease {
	// The year's €2 coins as the new releases last read them (the app opens on them).
	numista, _, version := s.numistaYearCoins(false)
	currencies := s.currencyCoinsVersion()
	s.catalogueMu.Lock()
	defer s.catalogueMu.Unlock()
	if s.catalogue == nil || s.now().Sub(s.catalogueLoadedAt) >= coinCatalogueLifetime || version != s.catalogueYearCoinsVersion || currencies != s.catalogueCurrencyVersion {
		s.catalogue, s.catalogueLoadedAt, s.catalogueYearCoinsVersion = s.readCatalogue(ctx, numista), s.now(), version
	}
	return s.withTwoEuroSourcePhotos(append([]CoinRelease{}, s.catalogue...))
}

// withTwoEuroSourcePhotos gives Numista's €2 coins of coins (those the ECB
// does not list yet) the photos the new releases give them (see
// WithReleasePhotos): Belgium's NGI & Royal Observatory of 2026 has the
// Royal Mint of Belgium's. The sources are read in the background, so the
// photos come as they do.
func (s *CoinReleasesService) withTwoEuroSourcePhotos(coins []CoinRelease) []CoinRelease {
	at := []int{}
	numista := []CoinRelease{}
	for i, coin := range coins {
		if coin.Source == CoinReleaseSourceNumista && isTwoEuroCoin(coin) {
			at = append(at, i)
			numista = append(numista, coin)
		}
	}
	if len(numista) == 0 {
		return coins
	}
	for _, source := range s.photoSources {
		numista = source.WithPhotos(numista, s.cachedTypeFacts)
	}
	if len(numista) == len(at) {
		for j, i := range at {
			coins[i].ImageURL = numista[j].ImageURL
		}
	}
	return coins
}

// CatalogueComplete tells whether the catalogue lists all its coins, once
// each: those from Numista (Portugal's escudos, the €5, €10 and €20 coins)
// are partly listed until Numista has answered every search, and some may
// be listed twice (by Numista and by a mint, in its language) until Numista
// has described them.
func (s *CoinReleasesService) CatalogueComplete() bool {
	if s.numista == nil {
		return true
	}
	s.catalogueMu.Lock()
	defer s.catalogueMu.Unlock()
	return s.numistaComplete
}

func (s *CoinReleasesService) readCatalogue(ctx context.Context, numistaTwoEuro []CoinRelease) []CoinRelease {
	// Nobody waits for the catalogue's Numista searches: they stop when the
	// month's quota runs low.
	ctx = WithNumistaBackground(ctx)
	now := s.now()
	coins := []CoinRelease{}
	if s.ecb != nil {
		for year := ecbFirstCommemorativeYear; year <= now.Year(); year++ {
			photos, err := s.ecb.Commemoratives(ctx, year)
			if err != nil {
				continue
			}
			coins = append(coins, ecbCatalogue(photos, year, now)...)
		}
	}
	listed := ecbListedYears(coins)
	// The mints' €2 coins of a country and year the ECB lists: their photos
	// are those of Numista's it does not list yet.
	mintTwoEuro := []CoinRelease{}
	for _, mint := range s.mints {
		mintCoins, err := mint.Coins(ctx)
		if err != nil {
			continue
		}
		for _, coin := range mintReleases(mintCoins, mint, now, false) {
			if isMintTwoEuroCoin(coin) && listed[coin.Country+coin.From[:4]] {
				mintTwoEuro = append(mintTwoEuro, coin)
				continue
			}
			coins = append(coins, coin)
		}
	}
	coins = withNumistaTwoEuroCoins(coins, numistaTwoEuro)
	withMintTwoEuroPhotos(coins, mintTwoEuro)
	escudos, complete := s.escudoCoins(ctx)
	coins = append(coins, escudos...)
	if complete {
		// Numista answers: ask it for the euro collector coins too.
		coins, complete = s.euroCollectorCoins(ctx, coins)
	}
	// The other currencies' coins as kept; those missing are read in the background.
	others, othersComplete, othersVersion := s.currencyCoins(ctx, complete)
	coins = append(coins, others...)
	s.catalogueCurrencyVersion = othersVersion
	s.numistaComplete = complete && othersComplete
	sortReleases(coins)
	for i := range coins {
		coins[i].ID = coins[i].Keys[0]
	}
	return coins
}

// numistaYearCoins is the coins first struck this year that Numista lists,
// every euro country's: its €2 coins and its collector coins, and the
// version of those lists. The year's €2 commemoratives are known before the
// ECB publishes its list of them (in November 2026 it had not; San Marino,
// Slovakia and Germany had issued theirs months before), and the collector
// coins of the countries whose mint the app does not read (San Marino's
// €5 in silver, its €3…). They are read in the background, at most once a
// day, so that nobody waits for Numista's searches, when read asks for
// them (the new releases do; the catalogue takes what they read); until
// then, and when there is no Numista, the lists are empty.
func (s *CoinReleasesService) numistaYearCoins(read bool) (twoEuro, collector []CoinRelease, version int) {
	if s.numista == nil {
		return nil, nil, 0
	}
	year := s.now().Year()
	s.yearCoinsMu.Lock()
	start := read && !s.yearCoinsLoading && (s.yearCoinsYear != year || s.now().Sub(s.yearCoinsLoadedAt) >= numistaYearCoinsLifetime)
	if start {
		s.yearCoinsLoading = true
		s.yearCoinsLoads.Add(1)
	}
	twoEuro, collector, version = append([]CoinRelease{}, s.yearTwoEuro...), append([]CoinRelease{}, s.yearCollector...), s.yearCoinsVersion
	s.yearCoinsMu.Unlock()
	if start {
		go s.loadNumistaYearCoins(year)
	}
	return twoEuro, collector, version
}

// loadNumistaYearCoins asks Numista for every euro country's coins of the
// year, one search each (kept a week). A country it does not answer for (a
// search too slow) keeps the coins found before, and all are asked for
// again after a quarter of an hour; when it refuses (its quota, no key),
// no other country is asked.
func (s *CoinReleasesService) loadNumistaYearCoins(year int) {
	defer s.yearCoinsLoads.Done()
	ctx := WithNumistaBackground(context.Background())
	countries := make([]string, 0, len(numistaEuroIssuers))
	for country := range numistaEuroIssuers {
		countries = append(countries, country)
	}
	sort.Strings(countries)
	// The coins found before, by country: kept for those not answered for now.
	s.yearCoinsMu.Lock()
	before := map[string][]CoinRelease{}
	if s.yearCoinsYear == year {
		for _, coin := range append(append([]CoinRelease{}, s.yearTwoEuro...), s.yearCollector...) {
			before[coin.Country] = append(before[coin.Country], coin)
		}
	}
	s.yearCoinsMu.Unlock()

	twoEuro, collector := []CoinRelease{}, []CoinRelease{}
	add := func(coin CoinRelease) {
		if coin.FaceValue == 2 {
			twoEuro = append(twoEuro, coin)
		} else {
			collector = append(collector, coin)
		}
	}
	failed, refused := false, false
	for _, country := range countries {
		if refused {
			for _, coin := range before[country] {
				add(coin)
			}
			continue
		}
		types, err := s.numista.IssuerThisYearTypes(ctx, numistaEuroIssuers[country], year, "en")
		if err != nil {
			failed, refused = true, numistaRefuses(err)
			if s.logger != nil {
				s.logger.Warn("coin-releases", "Numista did not list %s's coins of %d: %v", country, year, err)
			}
			for _, coin := range before[country] {
				add(coin)
			}
			continue
		}
		for _, item := range types {
			if coin, ok := numistaTwoEuroRelease(item, country, year); ok {
				add(coin)
			} else if coin, ok := numistaCollectorRelease(item, country, year); ok {
				add(coin)
			}
		}
	}
	loadedAt := s.now()
	if failed {
		loadedAt = loadedAt.Add(numistaYearCoinsRetry - numistaYearCoinsLifetime)
	}
	s.yearCoinsMu.Lock()
	defer s.yearCoinsMu.Unlock()
	s.yearCoinsYear, s.yearTwoEuro, s.yearCollector, s.yearCoinsLoadedAt, s.yearCoinsLoading = year, twoEuro, collector, loadedAt, false
	s.yearCoinsVersion++
}

// numistaRefuses tells an error after which no other search is worth
// making now: Numista's quota used up, or no key (or a wrong one).
func numistaRefuses(err error) bool {
	var numistaErr *NumistaError
	if !errors.As(err, &numistaErr) {
		return false
	}
	switch numistaErr.Kind {
	case NumistaErrorQuotaLimited, NumistaErrorUnconfigured, NumistaErrorUnauthorized:
		return true
	}
	return false
}

// numistaTwoEuroRelease describes a Numista €2 type first struck in the
// year ("2 Euros (450th Anniversary of the Death of Titian)") as one of the
// year's €2 coins, without its picture (Numista refuses its pictures to the
// app). A type struck since before (a country's usual €2 coin) is not one.
func numistaTwoEuroRelease(item models.NumistaCatalogSearchItem, country string, year int) (CoinRelease, bool) {
	coin, ok := euroCollectorRelease(item, country, 2)
	if !ok || *item.MinYear != year {
		return CoinRelease{}, false
	}
	coin.Kind = CoinReleaseKindCommemorative
	coin.Metals = []string{ReleaseMetalBase}
	return coin, true
}

var (
	// "5 Euros (Peregrine Falcon)", "0.75 Euro (Canticle of the Creatures)".
	numistaEuroValue = regexp.MustCompile(`(?i)^\s*(\d+(?:[.,]\d+)?)\s+euros?\b`)
	// The face values of the coins for circulation: their new types (a
	// country's first euro coins, as Bulgaria's in 2026) are not collector coins.
	circulationEuroValues = map[float64]bool{0.01: true, 0.02: true, 0.05: true, 0.1: true, 0.2: true, 0.5: true, 1: true, 2: true}
)

// numistaCollectorRelease describes a Numista type first struck in the year
// of a face value not for circulation ("5 Euros (Peregrine Falcon)", "3
// Euros (Visit of Pope Leo XIV)") as one of the year's collector coins,
// with Numista's thumbnail; not a cent coin, a pattern or a coin of before.
func numistaCollectorRelease(item models.NumistaCatalogSearchItem, country string, year int) (CoinRelease, bool) {
	match := numistaEuroValue.FindStringSubmatch(item.Title)
	if match == nil || euroCents.MatchString(item.Title) || escudoPattern.MatchString(item.Title) || item.MinYear == nil || *item.MinYear != year {
		return CoinRelease{}, false
	}
	value, err := strconv.ParseFloat(strings.Replace(match[1], ",", ".", 1), 64)
	if err != nil || value <= 0 || circulationEuroValues[value] {
		return CoinRelease{}, false
	}
	name := item.Title
	if topic := escudoTopic.FindStringSubmatch(item.Title); topic != nil {
		name = strings.TrimSpace(topic[1])
	}
	return CoinRelease{
		Source:    CoinReleaseSourceNumista,
		Kind:      CoinReleaseKindCollector,
		Country:   country,
		Title:     name,
		FaceValue: value,
		ImageURL:  numistaThumbnail(item),
		PageURL:   fmt.Sprintf("https://pt.numista.com/catalogue/pieces%d.html", item.ID),
		From:      fmt.Sprintf("%04d-01", year),
		To:        fmt.Sprintf("%04d-12", year),
		Keys:      []string{numistaReleaseKey(item.ID)},
	}, true
}

// withNumistaTwoEuroCoins adds to coins Numista's €2 coins of the countries
// and years coins has no €2 coin of (the ECB's list and the mints' have the
// others, with their pictures), and those of a country and year it has that
// it does not list yet (see twoEuroCoinsNotListed).
func withNumistaTwoEuroCoins(coins, numista []CoinRelease) []CoinRelease {
	listed := map[string]bool{}
	for _, coin := range coins {
		if isTwoEuroCoin(coin) {
			listed[coin.Country+coin.From[:4]] = true
		}
	}
	// Numista's coins of each country and year listed, in its order.
	ofListed := map[string][]CoinRelease{}
	order := []string{}
	for _, coin := range numista {
		key := coin.Country + coin.From[:4]
		if !listed[key] {
			coins = append(coins, coin)
			continue
		}
		// A mint's €2 coin that is one of Numista's is known by its type as well.
		knownToMint(coins, coin)
		if ofListed[key] == nil {
			order = append(order, key)
		}
		ofListed[key] = append(ofListed[key], coin)
	}
	for _, key := range order {
		coins = append(coins, twoEuroCoinsNotListed(coins, ofListed[key])...)
	}
	return coins
}

// isTwoEuroCoin tells a €2 coin of the euro, of one face value.
func isTwoEuroCoin(coin CoinRelease) bool {
	return coin.FaceValue == 2 && coin.FaceValues == nil && coin.Currency == ""
}

// numistaTwoEuroVersion is a topic that is a version of a coin ("Hologram
// Version", "coloured"), not a coin of its own.
var numistaTwoEuroVersion = regexp.MustCompile(`(?i)\bversion\b|\bhologram|\bcolou?red\b`)

// twoEuroCoinsNotListed are the €2 coins of a country and year from one
// source (others, Numista's or a mint's) that coins, of the others
// sources, lists but not each of them: those named like none of its coins
// of that country and year (nor of the joint issues of the year), once each
// of those is named like one of the source's — the lists agree on the coins
// they share, and the others are new to it (Portugal's Calouste Gulbenkian
// Foundation of 2026, after the ECB had listed its Rotary). A version of a
// coin ("Hologram Version") or a coin of the country's usual series ("2
// Euros - Guillaume V") is not one. Else none: no coin rather than one
// listed twice.
func twoEuroCoinsNotListed(coins, others []CoinRelease) []CoinRelease {
	country, year, source := others[0].Country, others[0].From[:4], others[0].Source
	listed, joint := []CoinRelease{}, []CoinRelease{}
	for _, coin := range coins {
		if !isTwoEuroCoin(coin) || coin.Source == source || coin.Source == CoinReleaseSourceNumista || coin.From[:4] != year {
			continue
		}
		switch coin.Country {
		case country:
			listed = append(listed, coin)
		case "":
			joint = append(joint, coin)
		}
	}
	named := make([]bool, len(listed))
	extra := []CoinRelease{}
	for _, coin := range others {
		alike := false
		for i, other := range listed {
			if twoEuroNamedAlike(coin, other) {
				named[i], alike = true, true
			}
		}
		for _, other := range joint {
			alike = alike || twoEuroNamedAlike(coin, other)
		}
		if !alike && !numistaTwoEuroVersion.MatchString(coin.Title) && !collectorEuroValue.MatchString(coin.Title) {
			extra = append(extra, coin)
		}
	}
	if slices.Contains(named, false) {
		return nil
	}
	return extra
}

// twoEuroNamedAlike tells whether a source's coin and a listed one share
// most of their distinctive words (of the shorter name), in its English or
// Portuguese name: "Rotary" and "100 Years of Rotarians in Portugal".
func twoEuroNamedAlike(coin, listed CoinRelease) bool {
	words := topicWords(coin.Title)
	for _, name := range []string{listed.Title, listed.TitlePT} {
		other := topicWords(name)
		shorter := min(len(words), len(other))
		if shorter > 0 && wordOverlap(words, other, topicSimilarWords) >= (shorter+1)/2 {
			return true
		}
	}
	return false
}

// withNumistaCollectorCoins adds to coins Numista's collector coins of the
// countries whose mint the app does not read (the mints' have theirs, with
// their pictures); a mint's coin that is one of Numista's is known by its
// type as well, so that the collection's coin linked to it is found.
func (s *CoinReleasesService) withNumistaCollectorCoins(coins, numista []CoinRelease) []CoinRelease {
	read := map[string]bool{}
	for _, mint := range s.mints {
		read[ecbCountryCodes[EcbCountryName(mint.Country())]] = true
	}
	for _, coin := range numista {
		if !read[coin.Country] {
			coins = append(coins, coin)
		} else {
			knownToMint(coins, coin)
		}
	}
	return coins
}

// The face values of the collector coins listed for every euro country.
var catalogueEuroValues = []int{5, 10, 20}

// catalogueLeftOutSeries are Numista series a country's catalogue does not
// list, by the start of their names: Portugal's square, coloured "Portuguese
// tiles" coins (one per century), which the owner does not collect.
var catalogueLeftOutSeries = map[string][]string{"PT": {"portuguese tiles"}}

// catalogueLeavesOut tells whether a coin is of a series the catalogue leaves out.
func catalogueLeavesOut(coin CoinRelease) bool {
	name := strings.ToLower(strings.TrimSpace(coin.Title))
	for _, series := range catalogueLeftOutSeries[coin.Country] {
		if strings.HasPrefix(name, series) {
			return true
		}
	}
	return false
}

// numistaEuroIssuers are Numista's codes of the euro countries, by ISO code.
var numistaEuroIssuers = map[string]string{
	"AD": "andorre", "AT": "autriche", "BE": "belgique", "BG": "bulgarie", "HR": "croatie", "CY": "chypre",
	"EE": "estonie", "FI": "finlande", "FR": "france", "DE": "germany", "GR": "grece", "IE": "irlande",
	"IT": "italie", "LV": "lettonie", "LT": "lituanie", "LU": "luxembourg", "MT": "malte", "MC": "monaco",
	"NL": "pays-bas", "PT": "portugal", "SM": "saint-marin", "SK": "slovaquie", "SI": "slovenie",
	"ES": "espagne", "VA": "vatican",
}

// euroCollectorCoins adds every euro country's €5, €10 and €20 coins from
// Numista to coins. A coin its mint's catalogue lists already (Portugal,
// France, Austria) is not listed again: the mint's, with its pictures, is
// known by its Numista type too. complete is false when Numista stopped
// answering.
func (s *CoinReleasesService) euroCollectorCoins(ctx context.Context, coins []CoinRelease) ([]CoinRelease, bool) {
	countries := make([]string, 0, len(numistaEuroIssuers))
	for country := range numistaEuroIssuers {
		countries = append(countries, country)
	}
	sort.Strings(countries)
	seen := map[int]bool{}
	var unmatched []numistaEuroCoin
	for _, country := range countries {
		for _, value := range catalogueEuroValues {
			types, err := s.numista.IssuerEuroTypes(ctx, numistaEuroIssuers[country], value, "en")
			if err != nil {
				return coins, false
			}
			for _, item := range types {
				coin, ok := euroCollectorRelease(item, country, value)
				if !ok || seen[item.ID] || catalogueLeavesOut(coin) {
					continue
				}
				seen[item.ID] = true
				if knownToMint(coins, coin) {
					continue
				}
				unmatched = append(unmatched, numistaEuroCoin{coin: coin, typeID: item.ID})
			}
		}
	}
	unmatched, complete := s.knownToMintByTopic(coins, unmatched)
	for _, numista := range unmatched {
		coins = append(coins, numista.coin)
	}
	return coins, complete
}

// numistaEuroCoin is a collector coin from Numista and its type.
type numistaEuroCoin struct {
	coin   CoinRelease
	typeID int
}

// mintTopicLangs are the languages of the mints that do not name their coins
// in English, as Numista's searches do: the INCM names "The knowledge" "O
// Conhecimento", Münze Österreich "Waterpower" "Wasserkraft". The Monnaie de
// Paris names its coins in English already.
var mintTopicLangs = map[string]string{models.CoinPhotoSourceINCM: "pt", models.CoinPhotoSourceMOE: "de"}

// topicLookup is a type whose topic the catalogue has not read yet, and the
// language to read it in.
type topicLookup struct {
	typeID int
	lang   string
}

// knownToMintByTopic leaves out the coins a mint lists under a name in its
// own language. What Numista says a coin commemorates, in that language, or
// its reverse's lettering, shares the words of the mint's name ("Heróis e
// criaturas da mitologia: Fénix" and "Fénix — Heróis e Criaturas da
// Mitologia"; "EINSTEINRING" and "Einsteinring"); or the coin is a
// version of a type the mint's coin is known by already (Numista's related
// types: "Freedom, freedom! Proof issue" of "Liberdade, Liberdade!"). Only a
// coin of a year and face value its mint has is looked up. Topics come from
// the cache; those not read yet are asked for in the background, and
// complete is false until they are.
func (s *CoinReleasesService) knownToMintByTopic(coins []CoinRelease, unmatched []numistaEuroCoin) ([]numistaEuroCoin, bool) {
	type lookedUp struct {
		numistaEuroCoin
		related []int
	}
	var kept []numistaEuroCoin
	var versions []lookedUp
	var missing []topicLookup
	for _, numista := range unmatched {
		lang := mintTopicLang(coins, numista.coin)
		if lang == "" {
			kept = append(kept, numista)
			continue
		}
		topic, ok := s.numista.CachedTypeTopic(numista.typeID, lang)
		if !ok {
			missing = append(missing, topicLookup{numista.typeID, lang})
			kept = append(kept, numista)
			continue
		}
		if knownToMintByName(coins, numista.coin, topic.Topic, topic.ReverseLettering) {
			continue
		}
		versions = append(versions, lookedUp{numista, topic.Related})
	}
	// A version is known once the type it relates to is; that one may be a
	// version found here too.
	for found := true; found; {
		found = false
		left := versions[:0]
		for _, version := range versions {
			if mint := mintKnownByType(coins, version.coin, version.related); mint != nil {
				mint.Keys = append(mint.Keys, version.coin.Keys...)
				found = true
				continue
			}
			left = append(left, version)
		}
		versions = left
	}
	for _, version := range versions {
		kept = append(kept, version.numistaEuroCoin)
	}
	if len(missing) > 0 {
		s.lookUpTopics(missing)
		return kept, false
	}
	return kept, true
}

// lookUpTopics asks Numista, in the background, for the topics the catalogue
// has not read yet: a few hundred types the first time, too many to wait
// for. It stops at the first refusal (out of quota) and tries again at the
// next reading; the catalogue is read again once some topics are known.
func (s *CoinReleasesService) lookUpTopics(missing []topicLookup) {
	s.topicsMu.Lock()
	defer s.topicsMu.Unlock()
	if s.topicsRunning {
		return
	}
	s.topicsRunning = true
	s.topics.Add(1)
	go func() {
		defer s.topics.Done()
		found := 0
		for _, lookup := range missing {
			if _, err := s.numista.TypeTopic(WithNumistaBackground(context.Background()), lookup.typeID, lookup.lang); err != nil {
				break
			}
			found++
		}
		s.topicsMu.Lock()
		s.topicsRunning = false
		s.topicsMu.Unlock()
		if found > 0 {
			s.catalogueMu.Lock()
			s.catalogue = nil
			s.catalogueMu.Unlock()
		}
	}()
}

// knownToMintByName tells whether the mint lists the coin under one of the
// names Numista gives it in the mint's language: what it commemorates, or the
// lettering of its reverse ("EINSTEINRING"). Its obverse often lists every
// coin of a series (the other signs of the zodiac), and is left out.
func knownToMintByName(coins []CoinRelease, coin CoinRelease, names ...string) bool {
	for _, name := range names {
		if name == "" {
			continue
		}
		named := coin
		named.Title = name
		if knownToMintBy(coins, named, topicWords, topicSimilarWords) {
			return true
		}
	}
	return false
}

// mintTopicLang is the language to read a coin's topic in: its mint's, when
// the mint has a coin of the same country, year and face value and does not
// name its coins in English; "" otherwise.
func mintTopicLang(coins []CoinRelease, coin CoinRelease) string {
	for _, mint := range coins {
		if lang := mintTopicLangs[mint.Source]; lang != "" && sameMintIssue(mint, coin) {
			return lang
		}
	}
	return ""
}

// mintKnownByType returns the mint's coin of the same issue known by one of
// the types, or nil.
func mintKnownByType(coins []CoinRelease, coin CoinRelease, typeIDs []int) *CoinRelease {
	for i := range coins {
		mint := &coins[i]
		if !sameMintIssue(*mint, coin) {
			continue
		}
		for _, typeID := range typeIDs {
			if slices.Contains(mint.Keys, numistaReleaseKey(typeID)) {
				return mint
			}
		}
	}
	return nil
}

// sameMintIssue tells whether mint is a mint's coin of the coin's country,
// year and face value.
func sameMintIssue(mint, coin CoinRelease) bool {
	return mintReleaseSources[mint.Source] && mint.Country == coin.Country && mint.From[:4] == coin.From[:4] && releaseHasFaceValue(mint, coin.FaceValue)
}

// knownToMint tells whether the country's mint lists the coin already: a
// coin of its mint of the same year and face value whose name shares most
// of the coin's distinctive words ("Notre-Dame de Paris" and "French
// Excellence - Notre-Dame de Paris"; "10 euros Asterix aux jeux Olympiques"
// and "Asterix and the Olympic Games"). The mint's coin is then known by the
// coin's Numista type as well.
func knownToMint(coins []CoinRelease, coin CoinRelease) bool {
	return knownToMintBy(coins, coin, func(name string) []string { return uniqueStrings(mintWords(name)) }, mintSimilarWords)
}

// knownToMintBy is knownToMint with the words each name is read as, and
// when two words are alike.
func knownToMintBy(coins []CoinRelease, coin CoinRelease, nameWords func(string) []string, similar func(a, b string) bool) bool {
	best := mintCoinNamedAlike(coins, coin, nameWords, similar)
	if best < 0 {
		return false
	}
	coins[best].Keys = append(coins[best].Keys, coin.Keys...)
	return true
}

// withMintTwoEuroPhotos gives Numista's €2 coins of coins the photo of their
// mint's €2 coin (of mints) named alike (see knownToMint), and its keys:
// Portugal's Calouste Gulbenkian Foundation of 2026, which the ECB does not
// list yet, has the INCM's.
func withMintTwoEuroPhotos(coins, mints []CoinRelease) {
	for i := range coins {
		if coins[i].Source != CoinReleaseSourceNumista || !isTwoEuroCoin(coins[i]) {
			continue
		}
		if at := mintCoinNamedAlike(mints, coins[i], func(name string) []string { return uniqueStrings(mintWords(name)) }, mintSimilarWords); at >= 0 && mints[at].ImageURL != "" {
			coins[i].ImageURL = mints[at].ImageURL
			coins[i].Keys = append(coins[i].Keys, mints[at].Keys...)
		}
	}
}

// mintCoinNamedAlike is the index of the mint's coin of the coin's country,
// year and face value named most like it (see knownToMint), or -1.
func mintCoinNamedAlike(coins []CoinRelease, coin CoinRelease, nameWords func(string) []string, similar func(a, b string) bool) int {
	words := nameWords(coin.Title)
	if len(words) == 0 {
		return -1
	}
	// Of the mint's coins that share enough words, the one sharing most, and
	// then naming least besides: "Superman" is "DC COMICS – Superman", not
	// "DC COMICS – Superman Logo".
	best, bestOverlap, bestOthers := -1, 0, 0
	for i := range coins {
		if !sameMintIssue(coins[i], coin) {
			continue
		}
		mintNameWords := nameWords(coins[i].Title)
		shorter := min(len(words), len(mintNameWords))
		overlap := wordOverlap(words, mintNameWords, similar)
		if shorter == 0 || overlap < (shorter+1)/2 {
			continue
		}
		others := len(mintNameWords) - overlap
		if best < 0 || overlap > bestOverlap || (overlap == bestOverlap && others < bestOthers) {
			best, bestOverlap, bestOthers = i, overlap, others
		}
	}
	return best
}

// wordOverlap counts the words of other found among words.
func wordOverlap(words, other []string, similar func(a, b string) bool) int {
	count := 0
	for _, word := range other {
		for _, candidate := range words {
			if similar(word, candidate) {
				count++
				break
			}
		}
	}
	return count
}

// topicSimilarWords allows, besides small spelling differences, for German
// compounds: "Salzbergbau" is "Bergbau", "Bienentanz" "Tanz der Bienen".
func topicSimilarWords(a, b string) bool {
	if mintSimilarWords(a, b) {
		return true
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	return len(b) >= 5 && (strings.HasPrefix(a, b) || strings.HasSuffix(a, b))
}

// topicWords are the distinctive words of a name without its years: the
// coins compared are of the same year, and a topic says it in words ("50
// anos de eleições livres" for "50 anos de Eleições em Liberdade –
// 1975.2025"). Names, unlike topics, keep them: "FIFA World Cup 2026"
// against "Coupe du Monde FIFA 2026".
func topicWords(name string) []string {
	var words []string
	for _, word := range uniqueStrings(mintWords(name)) {
		if year, err := strconv.Atoi(word); err == nil && year >= 1900 && year <= 2100 {
			continue
		}
		words = append(words, word)
	}
	return words
}

// mintReleaseSources are the mints whose catalogues the releases come from.
var mintReleaseSources = map[string]bool{models.CoinPhotoSourceINCM: true, models.CoinPhotoSourceMDP: true, models.CoinPhotoSourceMOE: true, models.CoinPhotoSourceCFN: true}

func releaseHasFaceValue(release CoinRelease, value float64) bool {
	if release.FaceValue == value {
		return true
	}
	for _, other := range release.FaceValues {
		if other == value {
			return true
		}
	}
	return false
}

var (
	collectorEuroValue = regexp.MustCompile(`(?i)^\s*(\d+)\s+euros?\b`)
	euroCents          = regexp.MustCompile(`(?i)\bcents?\b|\bcentimes?\b`)
)

// euroCollectorRelease describes a Numista type of a euro country as one of
// its collector coins, when it is one of the face value searched for ("10
// Euros (Albert Einstein)"), not a cent coin, a pattern or a coin of
// before the euro.
func euroCollectorRelease(item models.NumistaCatalogSearchItem, country string, value int) (CoinRelease, bool) {
	denomination := collectorEuroValue.FindStringSubmatch(item.Title)
	if denomination == nil || denomination[1] != strconv.Itoa(value) || euroCents.MatchString(item.Title) ||
		escudoPattern.MatchString(item.Title) || item.MinYear == nil || *item.MinYear < 1999 {
		return CoinRelease{}, false
	}
	name := item.Title
	if topic := escudoTopic.FindStringSubmatch(item.Title); topic != nil {
		name = strings.TrimSpace(topic[1])
	}
	return CoinRelease{
		Source:    CoinReleaseSourceNumista,
		Kind:      CoinReleaseKindCollector,
		Country:   country,
		Title:     name,
		FaceValue: float64(value),
		ImageURL:  numistaThumbnail(item),
		PageURL:   fmt.Sprintf("https://pt.numista.com/catalogue/pieces%d.html", item.ID),
		From:      fmt.Sprintf("%04d-01", *item.MinYear),
		To:        fmt.Sprintf("%04d-12", *item.MinYear),
		Keys:      []string{numistaReleaseKey(item.ID)},
	}, true
}

// Portugal's coins in escudos: from the Republic's first coins to the euro.
const (
	escudoFirstYear = 1911
	escudoLastYear  = 2001
)

// escudoCoins lists Portugal's commemorative and collector coins in escudos:
// those Numista lists year by year, and those whose details the app has
// cached (the collection's own among them). complete is false while Numista
// has not answered for every year (its monthly quota used up).
func (s *CoinReleasesService) escudoCoins(ctx context.Context) (coins []CoinRelease, complete bool) {
	if s.numista == nil {
		return nil, false
	}
	byID := map[int]CoinRelease{}
	complete = true
	for year := escudoFirstYear; year <= escudoLastYear; year++ {
		types, err := s.numista.IssuerYearTypes(ctx, "portugal", year, "pt")
		if err != nil {
			// Try again at the next reading, not for every year now.
			complete = false
			break
		}
		for _, item := range types {
			if _, seen := byID[item.ID]; seen {
				continue
			}
			facts, _ := s.numista.CachedTypeFacts(item.ID)
			if coin, ok := escudoRelease(item.ID, item.Title, item.MinYear, item.MaxYear, facts.Classification); ok {
				coin.ImageURL = numistaThumbnail(item)
				byID[item.ID] = coin
			}
		}
	}
	for _, detail := range s.numista.CachedIssuerTypes("portugal") {
		if _, seen := byID[detail.ID]; seen {
			continue
		}
		if coin, ok := escudoRelease(detail.ID, detail.Title, detail.MinYear, detail.MaxYear, detail.Classification); ok {
			byID[detail.ID] = coin
		}
	}
	for _, coin := range byID {
		coins = append(coins, coin)
	}
	return coins, complete
}

var (
	escudoDenomination = regexp.MustCompile(`(?i)^\s*(\d+(?:[.,]\d+)?|\d*½)\s*escudos?\b`)
	escudoTopic        = regexp.MustCompile(`\(([^)]+)\)\s*$`)
	// Patterns and trial strikes are not coins one can collect as issued.
	escudoPattern = regexp.MustCompile(`(?i)\b(pattern|ensaio|prova|essai|trial)\b`)
	// A version in a precious metal, or struck as a proof, is a collector coin.
	escudoPrecious     = regexp.MustCompile(`(?i)silver|prata|gold|ouro|proof|piedfort|platin`)
	classCollector     = regexp.MustCompile(`(?i)n[ãa]o circulante|non.?circulating`)
	classCommemorative = regexp.MustCompile(`(?i)comemorativ|commemorativ`)
)

// escudoRelease describes a Portuguese type in escudos as a coin of the
// catalogue, when it is a commemorative or collector coin. Numista's
// classification, when known, says which; otherwise a type of a single year
// whose title names what it marks ("200 Escudos (Colombo e Portugal)") is
// one, a collector coin when struck in a precious metal or as a proof.
func escudoRelease(id int, title string, minYear, maxYear *int, classification string) (CoinRelease, bool) {
	denomination := escudoDenomination.FindStringSubmatch(title)
	if denomination == nil || escudoPattern.MatchString(title) || minYear == nil || *minYear > escudoLastYear {
		return CoinRelease{}, false
	}
	topic := escudoTopic.FindStringSubmatch(title)
	kind := ""
	switch {
	case classCollector.MatchString(classification):
		kind = CoinReleaseKindCollector
	case classCommemorative.MatchString(classification):
		kind = CoinReleaseKindCommemorative
	case classification != "":
		// A regular circulation coin.
		return CoinRelease{}, false
	case topic == nil || maxYear == nil || *maxYear != *minYear:
		return CoinRelease{}, false
	case escudoPrecious.MatchString(title):
		kind = CoinReleaseKindCollector
	default:
		kind = CoinReleaseKindCommemorative
	}
	value := strings.ReplaceAll(denomination[1], ",", ".")
	half := strings.HasSuffix(value, "½")
	value = strings.TrimSuffix(value, "½")
	faceValue, _ := strconv.ParseFloat(value, 64)
	if half {
		faceValue += 0.5
	}
	name := title
	if topic != nil {
		name = strings.TrimSpace(topic[1])
	}
	return CoinRelease{
		Source:    CoinReleaseSourceNumista,
		Kind:      kind,
		Country:   "PT",
		Title:     name,
		FaceValue: faceValue,
		Currency:  "PTE",
		PageURL:   fmt.Sprintf("https://pt.numista.com/catalogue/pieces%d.html", id),
		From:      fmt.Sprintf("%04d-01", *minYear),
		To:        fmt.Sprintf("%04d-12", *minYear),
		Keys:      []string{numistaReleaseKey(id)},
	}, true
}

// numistaThumbnail is the picture of a Numista type the lists show, as
// Numista's search gave it: its reverse, where a commemorative's design is,
// else its obverse. The pictures are Numista's contributors'; Numista's check
// stops some browsers from showing them, and a list shows its coin icon then.
// The app never downloads them (Numista refuses them to the server).
func numistaThumbnail(item models.NumistaCatalogSearchItem) string {
	if item.ReverseThumbnail != "" {
		return item.ReverseThumbnail
	}
	return item.ObverseThumbnail
}

// IsNumistaImage tells a picture of Numista's (a thumbnail of its search)
// from an official one: the server cannot download it.
func IsNumistaImage(imageURL string) bool {
	parsed, err := url.Parse(imageURL)
	return err == nil && (parsed.Hostname() == "numista.com" || strings.HasSuffix(parsed.Hostname(), ".numista.com"))
}

// numistaReleaseKey identifies a coin of the catalogue by its Numista type.
func numistaReleaseKey(typeID int) string {
	return fmt.Sprintf("numista:%d", typeID)
}

// ecbCatalogue lists a year's €2 commemoratives as each country issues them:
// a joint issue once for every country whose image the ECB shows.
func ecbCatalogue(photos []EcbCoinPhoto, year int, now time.Time) []CoinRelease {
	page := ecbBaseURL + fmt.Sprintf(ecbCommemorativePagePath, year)
	current := now.Format("2006-01")
	coins := []CoinRelease{}
	for _, photo := range withJointIssueCountries(photos, year) {
		country := ecbCountryCodes[photo.Country]
		if country == "" {
			continue
		}
		from, to := releasePeriod(photo.IssueDate, year)
		coins = append(coins, CoinRelease{
			Source:    CoinReleaseSourceECB,
			Kind:      CoinReleaseKindCommemorative,
			Country:   country,
			Title:     photo.Feature,
			TitlePT:   photo.FeaturePT,
			FaceValue: 2,
			Metals:    []string{ReleaseMetalBase},
			ImageURL:  photo.ImageURL,
			PageURL:   page,
			From:      from,
			To:        to,
			IssueText: photo.IssueDate,
			Volume:    photo.Volume,
			Upcoming:  releaseUpcoming(from, to, current),
			Keys:      []string{photo.ImageURL},
		})
	}
	return coins
}

// jointIssueMinCountries: a joint issue of the euro area is one design many
// countries issue together; a theme two or four countries share (Louis
// Braille, the Élysée Treaty, human rights) is not one.
const jointIssueMinCountries = 5

// euroMicrostates issue the euro by agreement, outside the European Union.
var euroMicrostates = map[string]bool{"Andorra": true, "Monaco": true, "San Marino": true, "Vatican City": true}

// JointIssue is a €2 coin the euro area's countries issued together (the
// Treaty of Rome in 2007, the EU flag in 2015): one design, each country's
// own version.
type JointIssue struct {
	Year int `json:"year" example:"2007"`
	// Title is the ECB's feature, in English.
	Title   string           `json:"title" example:"50th anniversary of the Treaty of Rome"`
	PageURL string           `json:"pageUrl"`
	Coins   []JointIssueCoin `json:"coins"`
}

// JointIssueCoin is a country's version of a joint issue.
type JointIssueCoin struct {
	// Country is an ISO code.
	Country  string `json:"country" example:"PT"`
	ImageURL string `json:"imageUrl"`
}

// jointIssueGroups groups a year's coins by feature, keeping the groups of a
// joint issue.
func jointIssueGroups(photos []EcbCoinPhoto) [][]int {
	byFeature := map[string][]int{}
	order := []string{}
	for i, photo := range photos {
		if _, seen := byFeature[photo.Feature]; !seen {
			order = append(order, photo.Feature)
		}
		byFeature[photo.Feature] = append(byFeature[photo.Feature], i)
	}
	groups := [][]int{}
	for _, feature := range order {
		if len(byFeature[feature]) >= jointIssueMinCountries {
			groups = append(groups, byFeature[feature])
		}
	}
	return groups
}

// withJointIssueCountries names the country of the joint-issue images the
// page did not: from the file name when it says it in another language, or,
// when one image is left and one member state of that year is missing, that
// member state (2022's "EU1-erasmus" is Germany's).
func withJointIssueCountries(photos []EcbCoinPhoto, year int) []EcbCoinPhoto {
	resolved := append([]EcbCoinPhoto{}, photos...)
	for _, group := range jointIssueGroups(resolved) {
		known := map[string]bool{}
		unknown := []int{}
		for _, i := range group {
			if resolved[i].Country == "" {
				resolved[i].Country = ecbCountryFromFile(resolved[i].ImageURL)
			}
			if resolved[i].Country == "" {
				unknown = append(unknown, i)
			}
			known[resolved[i].Country] = true
		}
		if len(unknown) != 1 {
			continue
		}
		missing := []string{}
		for country, first := range euroCoinFirstYear {
			if !euroMicrostates[country] && first <= year && !known[country] {
				missing = append(missing, country)
			}
		}
		if len(missing) == 1 {
			resolved[unknown[0]].Country = missing[0]
		}
	}
	return resolved
}

// JointIssue is the euro area's joint issue of a year; nil when it had none.
func (s *CoinReleasesService) JointIssue(ctx context.Context, year int) *JointIssue {
	if s.ecb == nil {
		return nil
	}
	photos, err := s.ecb.Commemoratives(ctx, year)
	if err != nil {
		return nil
	}
	photos = withJointIssueCountries(photos, year)
	var issue *JointIssue
	for _, group := range jointIssueGroups(photos) {
		candidate := &JointIssue{Year: year, Title: photos[group[0]].Feature, PageURL: ecbBaseURL + fmt.Sprintf(ecbCommemorativePagePath, year), Coins: []JointIssueCoin{}}
		seen := map[string]bool{}
		for _, i := range group {
			code := ecbCountryCodes[photos[i].Country]
			if code == "" || seen[code] {
				continue
			}
			seen[code] = true
			candidate.Coins = append(candidate.Coins, JointIssueCoin{Country: code, ImageURL: photos[i].ImageURL})
		}
		sort.Slice(candidate.Coins, func(a, b int) bool { return candidate.Coins[a].Country < candidate.Coins[b].Country })
		if issue == nil || len(candidate.Coins) > len(issue.Coins) {
			issue = candidate
		}
	}
	return issue
}

// JointIssues lists the euro area's joint issues, newest first.
func (s *CoinReleasesService) JointIssues(ctx context.Context) []JointIssue {
	issues := []JointIssue{}
	if s.ecb == nil {
		return issues
	}
	for year := s.now().Year(); year >= ecbFirstCommemorativeYear; year-- {
		if issue := s.JointIssue(ctx, year); issue != nil {
			issues = append(issues, *issue)
		}
	}
	return issues
}

// CatalogueCountryName is the ECB name of a country of the catalogue (an ISO
// code, "PT"); "" for another.
func CatalogueCountryName(code string) string {
	for name, iso := range ecbCountryCodes {
		if strings.EqualFold(iso, code) {
			return name
		}
	}
	return ""
}

// CatalogueCountryCode is the ISO code of a country written in English or
// Portuguese, when the catalogue has it ("Alemanha" → "DE", "Reino Unido" →
// "GB"); "" otherwise.
func CatalogueCountryCode(name string) string {
	if code := ecbCountryCodes[EcbCountryName(name)]; code != "" {
		return code
	}
	return catalogueCurrencyCountryCode(name)
}

func (s *CoinReleasesService) ecbReleases(ctx context.Context) CoinReleaseGroup {
	group := CoinReleaseGroup{Source: CoinReleaseSourceECB, Releases: []CoinRelease{}}
	if s.ecb == nil {
		return group
	}
	now := s.now()
	// Last year's list and this year's, which the ECB opens some time into it.
	for year := now.Year() - 1; year <= now.Year(); year++ {
		photos, err := s.ecb.Commemoratives(ctx, year)
		if err != nil || len(photos) == 0 {
			continue
		}
		group.Year = year
		group.Releases = append(group.Releases, ecbReleases(photos, year, now)...)
	}
	sortReleases(group.Releases)
	return group
}

// isMintTwoEuroCoin tells a mint's €2 coin: a commemorative's collector
// version (BNC, proof), or a year's coin in a coincard.
func isMintTwoEuroCoin(coin CoinRelease) bool {
	return coin.Source != CoinReleaseSourceECB && coin.FaceValue == 2 && coin.FaceValues == nil && coin.Currency == ""
}

// mintTwoEuroCoins are the mints' €2 coins of releases.
func mintTwoEuroCoins(releases []CoinRelease) []CoinRelease {
	coins := []CoinRelease{}
	for _, coin := range releases {
		if isMintTwoEuroCoin(coin) {
			coins = append(coins, coin)
		}
	}
	return coins
}

// ecbListedYears are the countries' years the ECB's €2 coins are of
// ("PT2025"): a mint's €2 coin of one of them is one of those already.
func ecbListedYears(coins []CoinRelease) map[string]bool {
	listed := map[string]bool{}
	for _, coin := range coins {
		if coin.Source == CoinReleaseSourceECB {
			listed[coin.Country+coin.From[:4]] = true
		}
	}
	return listed
}

// withMintTwoEuroCoins moves the mints' €2 coins to the €2 coins: those of
// a country and year the ECB does not list yet, and those of one it lists
// that it does not list yet (see twoEuroCoinsNotListed; its list has the
// others), leaving the mints' collector coins.
func withMintTwoEuroCoins(twoEuro, mints CoinReleaseGroup) (CoinReleaseGroup, CoinReleaseGroup) {
	listed := ecbListedYears(twoEuro.Releases)
	collector := []CoinRelease{}
	// The mint's €2 coins of each country and year the ECB lists, in its order.
	ofListed := map[string][]CoinRelease{}
	order := []string{}
	for _, coin := range mints.Releases {
		key := coin.Country + coin.From[:4]
		switch {
		case !isMintTwoEuroCoin(coin):
			collector = append(collector, coin)
		case !listed[key]:
			twoEuro.Releases = append(twoEuro.Releases, coin)
		default:
			if ofListed[key] == nil {
				order = append(order, key)
			}
			ofListed[key] = append(ofListed[key], coin)
		}
	}
	// Of a country and year the ECB lists, those it does not list yet.
	for _, key := range order {
		twoEuro.Releases = append(twoEuro.Releases, twoEuroCoinsNotListed(twoEuro.Releases, ofListed[key])...)
	}
	mints.Releases = collector
	sortReleases(twoEuro.Releases)
	return twoEuro, mints
}

// ecbJointIssueCountries: a feature shared by more countries than this is a
// joint issue of the euro area, listed once.
const ecbJointIssueCountries = 3

func ecbReleases(photos []EcbCoinPhoto, year int, now time.Time) []CoinRelease {
	countries := map[string]int{}
	for _, photo := range photos {
		countries[photo.Feature]++
	}
	page := ecbBaseURL + fmt.Sprintf(ecbCommemorativePagePath, year)
	current := now.Format("2006-01")
	releases := []CoinRelease{}
	joint := map[string]int{}
	for _, photo := range photos {
		if countries[photo.Feature] > ecbJointIssueCountries {
			if at, seen := joint[photo.Feature]; seen {
				releases[at].Keys = append(releases[at].Keys, photo.ImageURL)
				continue
			}
			joint[photo.Feature] = len(releases)
			photo.Country = ""
		}
		from, to := releasePeriod(photo.IssueDate, year)
		releases = append(releases, CoinRelease{
			Source:    CoinReleaseSourceECB,
			Kind:      CoinReleaseKindCommemorative,
			Country:   ecbCountryCodes[photo.Country],
			Title:     photo.Feature,
			TitlePT:   photo.FeaturePT,
			FaceValue: 2,
			Metals:    []string{ReleaseMetalBase},
			ImageURL:  photo.ImageURL,
			PageURL:   page,
			From:      from,
			To:        to,
			IssueText: photo.IssueDate,
			Volume:    photo.Volume,
			Upcoming:  releaseUpcoming(from, to, current),
			Keys:      []string{photo.ImageURL},
		})
	}
	sortReleases(releases)
	return releases
}

// releasePicture is the photo a mint's coin is shown with among the
// releases: the one the mint chooses (see mintReleasePictures), else its
// value side's.
func releasePicture(mint MintReleaseSource, coin mintCoin) string {
	if chooser, ok := mint.(mintReleasePictures); ok {
		return chooser.ReleasePicture(coin)
	}
	return coin.Obverse
}

// mintReleasePictures is a mint whose coins are better shown by another
// side than their value side's.
type mintReleasePictures interface {
	ReleasePicture(coin mintCoin) string
}

func (s *CoinReleasesService) mintReleases(ctx context.Context) CoinReleaseGroup {
	now := s.now()
	group := CoinReleaseGroup{Source: CoinReleaseGroupMints, Year: now.Year(), Releases: []CoinRelease{}}
	for _, mint := range s.mints {
		coins, err := mint.Coins(ctx)
		if err != nil {
			continue
		}
		// A design's gold coins, and its coins in proof or FDC, are releases
		// of their own, to show or leave out apart from its others.
		for _, part := range splitGoldAndSpecialFinish(coins) {
			group.Releases = append(group.Releases, mintReleases(part, mint, now, true)...)
		}
	}
	sortReleases(group.Releases)
	return group
}

// splitGoldAndSpecialFinish parts a mint's coins: the others, those in
// proof or FDC, and the gold ones.
func splitGoldAndSpecialFinish(coins []mintCoin) [3][]mintCoin {
	var parts [3][]mintCoin
	for _, coin := range coins {
		switch {
		case releaseMetal(coin.Metal) == ReleaseMetalGold:
			parts[2] = append(parts[2], coin)
		case isSpecialFinishCoin(coin):
			parts[1] = append(parts[1], coin)
		default:
			parts[0] = append(parts[0], coin)
		}
	}
	return parts
}

// "Proof" or "FDC" in a version's name: Portugal's titles ("(Prata Proof)"),
// the variants worked out for France's and Austria's coins.
var mintSpecialFinish = regexp.MustCompile(`\b(proof|fdc)\b`)

// isSpecialFinishCoin tells a coin the mint sells in proof or "flor de
// cunho" (FDC) finish.
func isSpecialFinishCoin(coin mintCoin) bool {
	return mintSpecialFinish.MatchString(foldASCII(coin.Title + " " + coin.Variant))
}

// A version named at the end of a title: "Rotary (Prata Proof)".
var mintTitleVariant = regexp.MustCompile(`\(([^)]*)\)\s*$`)

// mintReleases groups a design's finishes, metals and face values ("Rotary",
// "Rotary (BNC)", "Rotary (Proof)"; the Year of the Goat in gold and silver)
// into one release, of the month its first one went on sale. Recent only
// lists the coins of the new releases' months (see releaseWindow); a coin
// the mint dates by its year only, from that year on.
func mintReleases(coins []mintCoin, mint MintReleaseSource, now time.Time, recent bool) []CoinRelease {
	since, until := releaseWindow(now)
	current := now.Format("2006-01")
	releases := []CoinRelease{}
	designs := []mintReleaseDesign{}
	byDesign := map[string]int{}
	for _, coin := range coins {
		from, to := coin.Released, coin.Released
		if from == "" {
			if recent && coin.Year < now.Year() {
				continue
			}
			from, to = fmt.Sprintf("%04d-01", coin.Year), fmt.Sprintf("%04d-12", coin.Year)
		} else if recent && !inReleaseWindow(from, to, since, until) {
			continue
		}
		title, variant := coin.Title, coin.Variant
		if match := mintTitleVariant.FindStringSubmatchIndex(title); match != nil {
			variant = strings.TrimSpace(title[match[2]:match[3]])
			title = strings.TrimSpace(title[:match[0]])
		}
		// The design and its year: the design as the mint names it (the
		// Monnaie de Paris files Superman, Batman and Wonder Woman under
		// "DC COMICS"), else by its name, under which a mint can file its gold
		// and silver versions apart.
		design := mintReleaseDesignKey(coin.DesignKey)
		if design == "" {
			design = mintDesignKey(title)
		}
		key := fmt.Sprintf("%s|%d", design, coin.Year)
		at, seen := byDesign[key]
		if !seen {
			at = len(releases)
			byDesign[key] = at
			designs = append(designs, mintReleaseDesign{design: design, title: title, coinPhoto: coin.CoinPhoto})
			releases = append(releases, CoinRelease{
				Source:        mint.Source(),
				Kind:          CoinReleaseKindCollector,
				Country:       ecbCountryCodes[mint.Country()],
				Title:         title,
				FaceValue:     coin.Value,
				ImageURL:      mint.Thumbnail(releasePicture(mint, coin)),
				PageURL:       coin.PageURL,
				From:          from,
				To:            to,
				SpecialFinish: true,
			})
		}
		release := &releases[at]
		release.SpecialFinish = release.SpecialFinish && isSpecialFinishCoin(coin)
		if variant != "" {
			release.Variants = append(release.Variants, variant)
		}
		switch {
		case variant == "" && (coin.CoinPhoto || !designs[at].coinPhoto):
			// The plain edition is the one to show and open, unless only
			// another version's photo shows the coin itself.
			release.Title, release.ImageURL, release.PageURL = title, mint.Thumbnail(releasePicture(mint, coin)), coin.PageURL
			designs[at].coinPhoto = coin.CoinPhoto
		case coin.CoinPhoto && !designs[at].coinPhoto:
			// A photo of the coin rather than of its card or box.
			release.ImageURL = mint.Thumbnail(releasePicture(mint, coin))
			designs[at].coinPhoto = true
		}
		if from < release.From {
			release.From, release.To = from, to
		}
		release.Volume += coin.Volume
		release.Keys = append(release.Keys, coin.PageURL)
		release.FaceValues = append(release.FaceValues, coin.Value)
		if metal := releaseMetal(coin.Metal); metal != "" {
			release.Metals = append(release.Metals, metal)
		}
	}
	withDesignNames(releases, designs)
	for i := range releases {
		releases[i].Upcoming = releaseUpcoming(releases[i].From, releases[i].To, current)
		releases[i].Variants = uniqueStrings(releases[i].Variants)
		releases[i].Metals = uniqueStrings(releases[i].Metals)
		releases[i].FaceValues = sortedFaceValues(releases[i].FaceValues)
		releases[i].FaceValue = releases[i].FaceValues[0]
		if len(releases[i].FaceValues) == 1 {
			releases[i].FaceValues = nil
		}
	}
	sortReleases(releases)
	return releases
}

// mintReleaseDesignKey is a mint's key of a design without its metal: the
// design's gold and silver versions are one design.
func mintReleaseDesignKey(key string) string {
	var words []string
	for _, word := range uniqueStrings(strings.Fields(key)) {
		if !releaseGold.MatchString(word) && !releaseSilver.MatchString(word) {
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

// mintReleaseDesign is what mintReleases knows of a release's design: its
// key and title, and whether its photo shows the coin itself.
type mintReleaseDesign struct {
	design, title string
	coinPhoto     bool
}

// withDesignNames tells apart the designs a mint sells under one title in a
// year: each is named by its own words besides the title's ("DC COMICS –
// Superman and Lex Luthor", "Notre-Dame de Paris – Commemorative"); the
// one with none keeps the title alone.
func withDesignNames(releases []CoinRelease, designs []mintReleaseDesign) {
	count := map[string]int{}
	key := func(i int) string {
		return strings.ToLower(designs[i].title) + "|" + releases[i].From[:4]
	}
	for i := range releases {
		count[key(i)]++
	}
	for i := range releases {
		if count[key(i)] < 2 {
			continue
		}
		if extra := designExtraWords(designs[i].title, designs[i].design); len(extra) > 0 {
			releases[i].Title = designs[i].title + " – " + designTitleCase(extra)
		}
	}
}

// designExtraWords are the words of a design's key its title does not have;
// a face value in the key ("2 holy year") is on the coin's card already.
func designExtraWords(title, design string) []string {
	inTitle := map[string]bool{}
	for _, word := range strings.FieldsFunc(foldASCII(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		inTitle[word] = true
	}
	var extra []string
	for _, word := range strings.Fields(design) {
		if _, err := strconv.ParseFloat(word, 64); err != nil && !inTitle[word] {
			extra = append(extra, word)
		}
	}
	return extra
}

// designSmallWords stay in lower case inside a design's name.
var designSmallWords = map[string]bool{"and": true, "with": true, "of": true, "the": true, "on": true, "to": true, "in": true, "de": true, "du": true, "des": true, "la": true, "le": true, "et": true, "en": true}

// designTitleCase writes a design's words as a name: "superman and lex
// luthor" is "Superman and Lex Luthor".
func designTitleCase(words []string) string {
	named := make([]string, len(words))
	for i, word := range words {
		if i > 0 && designSmallWords[word] {
			named[i] = word
			continue
		}
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		named[i] = string(runes)
	}
	return strings.Join(named, " ")
}

// The kinds of metal of a release (see CoinRelease.Metals).
const (
	ReleaseMetalGold   = "gold"
	ReleaseMetalSilver = "silver"
	ReleaseMetalBase   = "base"
)

// releaseMetal is the kind of a mint's metal ("Prata 925‰", "Or", "Silber",
// "common metal"); "" when the mint gives none. Gilded silver is silver and
// Nordic gold a base metal.
func releaseMetal(metal string) string {
	folded := foldASCII(metal)
	switch {
	case folded == "":
		return ""
	case strings.Contains(folded, "nordic"):
		return ReleaseMetalBase
	case releaseGold.MatchString(folded):
		return ReleaseMetalGold
	case releaseSilver.MatchString(folded):
		return ReleaseMetalSilver
	default:
		return ReleaseMetalBase
	}
}

// Gold and silver as words, in the mints' languages: not "dourada" (gilded)
// nor "vergoldet".
var (
	releaseGold   = regexp.MustCompile(`\b(ouro|gold|or)\b`)
	releaseSilver = regexp.MustCompile(`\b(prata|silver|argent|silber)\b`)
)

// sortedFaceValues returns the face values once each, from the lowest.
func sortedFaceValues(values []float64) []float64 {
	sort.Float64s(values)
	unique := values[:0]
	for i, value := range values {
		if i == 0 || value != values[i-1] {
			unique = append(unique, value)
		}
	}
	return unique
}

// releaseUpcoming tells whether a coin is still to come in the month current
// (all "YYYY-MM"): its period has not started, or, a month or a quarter long,
// has not ended. A coin known by a longer period, such as its year, is out
// once that period starts.
// releaseWindow is the months of the new releases ("YYYY-MM"): from twelve
// months back to three ahead ("2025-12" to "2027-03" in December 2026).
func releaseWindow(now time.Time) (since, until string) {
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return month.AddDate(0, -releaseMonthsBack, 0).Format("2006-01"), month.AddDate(0, releaseMonthsAhead, 0).Format("2006-01")
}

// inReleaseWindow tells whether a coin out from one month to another is out
// in some month of the window.
func inReleaseWindow(from, to, since, until string) bool {
	return to >= since && from <= until
}

// withinReleaseWindow keeps the releases out in the window's months. A
// coin known by its year only (January to December) stays as its list has
// it: the ECB's of this year and the last, a mint's from this year on,
// Numista's of this year (the euro's) or of this year and the last (the
// countries outside the euro).
func withinReleaseWindow(releases []CoinRelease, since, until string) []CoinRelease {
	kept := []CoinRelease{}
	for _, release := range releases {
		to := release.To
		if to == "" {
			to = release.From
		}
		if releaseKnownByYear(release.From, to) || inReleaseWindow(release.From, to, since, until) {
			kept = append(kept, release)
		}
	}
	return kept
}

// releaseKnownByYear tells a coin known by its year only: out from its
// year's January to its December.
func releaseKnownByYear(from, to string) bool {
	return len(from) == 7 && len(to) == 7 && from[:4] == to[:4] && from[5:] == "01" && to[5:] == "12"
}

func releaseUpcoming(from, to, current string) bool {
	if current < from {
		return true
	}
	return monthsBetween(from, to) < 3 && current < to
}

// monthsBetween counts the months from one "YYYY-MM" to another.
func monthsBetween(from, to string) int {
	month := func(value string) int {
		year, _ := strconv.Atoi(value[:min(4, len(value))])
		number := 0
		if len(value) >= 7 {
			number, _ = strconv.Atoi(value[5:7])
		}
		return year*12 + number
	}
	return month(to) - month(from)
}

// sortReleases puts the coins to come first, soonest first, then the newest,
// a known month before a mere year; those of one period Numista's in its
// order (see releaseNumistaOrder), the others by title.
func sortReleases(releases []CoinRelease) {
	sort.SliceStable(releases, func(i, j int) bool {
		a, b := releases[i], releases[j]
		switch {
		case a.Upcoming != b.Upcoming:
			return a.Upcoming
		case a.From != b.From:
			if a.Upcoming {
				return a.From < b.From
			}
			return a.From > b.From
		case a.To != b.To:
			return a.To < b.To
		}
		// The same period. Numista's coins, of which only the year is known,
		// in the order Numista catalogued them, the latest first: near enough
		// the order they come out in, whatever their country; then the others
		// by title, a design's versions together.
		if ida, idb := releaseNumistaOrder(a), releaseNumistaOrder(b); ida != idb {
			return ida > idb
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
}

// releaseNumistaOrder is the Numista type of a coin of Numista's, which
// grows as Numista catalogues coins; 0 for the other sources.
func releaseNumistaOrder(release CoinRelease) int {
	if release.Source != CoinReleaseSourceNumista {
		return 0
	}
	return numistaPageTypeID(release.PageURL)
}

var (
	releaseYear   = regexp.MustCompile(`\b(20\d{2})\b`)
	releaseMonths = map[string]int{
		"january": 1, "february": 2, "march": 3, "april": 4, "may": 5, "june": 6,
		"july": 7, "august": 8, "september": 9, "october": 10, "november": 11, "december": 12,
	}
	releaseOrdinals = map[string]int{"first": 1, "second": 2, "third": 3, "fourth": 4}
	// Seasons, as the ECB writes them for the northern hemisphere.
	releaseSeasons = map[string][2]int{"spring": {3, 5}, "summer": {6, 8}, "autumn": {9, 11}, "fall": {9, 11}}
)

// releasePeriod reads when the ECB says a coin is issued ("June 2025", "1 July
// 2022", "Fourth quarter of 2025", "Second half of 2025", "Autumn 2025") as
// the first and last month of that period; the whole year when it says no more.
func releasePeriod(text string, year int) (from, to string) {
	lower := strings.ToLower(text)
	if match := releaseYear.FindString(lower); match != "" {
		year, _ = strconv.Atoi(match)
	}
	first, last := 1, 12
	words := strings.FieldsFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) })
words:
	for i, word := range words {
		if month, ok := releaseMonths[word]; ok {
			first, last = month, month
			break
		}
		if season, ok := releaseSeasons[word]; ok {
			first, last = season[0], season[1]
			break
		}
		if i == 0 {
			continue
		}
		switch n := releaseOrdinals[words[i-1]]; {
		case word == "quarter" && n > 0:
			first, last = 3*n-2, 3*n
			break words
		case word == "half" && (n == 1 || n == 2):
			first, last = 6*n-5, 6*n
			break words
		}
	}
	return fmt.Sprintf("%04d-%02d", year, first), fmt.Sprintf("%04d-%02d", year, last)
}

// ecbCountryCodes maps the ECB's country names to ISO codes.
var ecbCountryCodes = map[string]string{
	"Andorra": "AD", "Austria": "AT", "Belgium": "BE", "Bulgaria": "BG", "Croatia": "HR", "Cyprus": "CY",
	"Estonia": "EE", "Finland": "FI", "France": "FR", "Germany": "DE", "Greece": "GR", "Ireland": "IE",
	"Italy": "IT", "Latvia": "LV", "Lithuania": "LT", "Luxembourg": "LU", "Malta": "MT", "Monaco": "MC",
	"Netherlands": "NL", "Portugal": "PT", "San Marino": "SM", "Slovakia": "SK", "Slovenia": "SI",
	"Spain": "ES", "Vatican City": "VA",
}
