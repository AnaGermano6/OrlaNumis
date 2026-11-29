package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// CatalogueCountry is a country of the catalogue, in one currency (the euro,
// or Portugal's escudo): how many commemorative and collector coins it
// lists, and how many of each the user has.
type CatalogueCountry struct {
	Country string `json:"country" example:"PT"`
	// Currency is the coins' currency when not the euro: "PTE" for
	// Portugal's escudos, "DEM", "FRF", "ESP", "ITL" for the currencies the
	// euro replaced, the currency of a country outside it ("GBP", "USD"…).
	Currency            string `json:"currency,omitempty" enums:",PTE,DEM,FRF,ESP,ITL,GBP,CHF,USD,CAD,AUD,NZD,PLN,HUF,RON,RUB,BRL,MXN,ARS,JPY,DKK,NOK,GIP,IMP,JEP,GGP"`
	Commemoratives      int    `json:"commemoratives"`
	Collector           int    `json:"collector"`
	OwnedCommemoratives int    `json:"ownedCommemoratives"`
	OwnedCollector      int    `json:"ownedCollector"`
	// CommemorativeYears are the country's €2 commemoratives year by year,
	// oldest first, with how many of each year the collection has (euro
	// countries only).
	CommemorativeYears []CatalogueYear `json:"commemorativeYears,omitempty"`
	// Pending is true for a country in another currency whose coins are
	// still being read from Numista: some, or all, are still to come.
	Pending bool `json:"pending,omitempty"`
}

// CoinCatalogueCountriesResponse lists the catalogue's countries, and year by
// year (oldest first) the euro area's €2 commemoratives, with how many of
// each year the collection has.
type CoinCatalogueCountriesResponse struct {
	Countries          []CatalogueCountry `json:"countries"`
	CommemorativeYears []CatalogueYear    `json:"commemorativeYears"`
	// Circulation is each euro country's circulation coins year by year
	// (the eight of each year, 1 cent to 2 euro), by country code, with how
	// many of them the collection has.
	Circulation []CatalogueCirculation `json:"circulation"`
}

// CatalogueCirculation is a euro country's circulation coins, year by year
// from its first euro coins to this year.
type CatalogueCirculation struct {
	Country string                         `json:"country" example:"PT"`
	Years   []services.EuroCirculationYear `json:"years"`
}

// CatalogueYear is how many coins of one year a part of the catalogue has,
// and how many of them the collection has.
type CatalogueYear struct {
	Year  int `json:"year" example:"2025"`
	Total int `json:"total"`
	Owned int `json:"owned"`
}

// catalogueYears adds a coin to its year's count, by the year it was first issued.
func catalogueYears(years map[int]*CatalogueYear, coin services.CoinRelease) {
	if len(coin.From) < 4 {
		return
	}
	year, err := strconv.Atoi(coin.From[:4])
	if err != nil {
		return
	}
	entry := years[year]
	if entry == nil {
		entry = &CatalogueYear{Year: year}
		years[year] = entry
	}
	entry.Total++
	if coin.Owned {
		entry.Owned++
	}
}

// sortedYears lists the years' counts, oldest first.
func sortedYears(years map[int]*CatalogueYear) []CatalogueYear {
	list := make([]CatalogueYear, 0, len(years))
	for _, entry := range years {
		list = append(list, *entry)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Year < list[j].Year })
	return list
}

// CoinCatalogueResponse is one country's catalogue in one currency, newest first. Complete
// is false while Numista has not answered every search of the catalogue
// (Portugal's escudos, the €5, €10 and €20 coins).
type CoinCatalogueResponse struct {
	Country string                 `json:"country" example:"PT"`
	Coins   []services.CoinRelease `json:"coins"`
	// Hidden are the coins the user hid, and those the user joined to
	// another (sameAs), which is listed in their place.
	Hidden   []services.CoinRelease `json:"hidden"`
	Complete bool                   `json:"complete"`
}

// CatalogueOverrideRequest hides a coin of the catalogue, or joins it to
// another of the same country (sameAs), which is then listed in its place.
type CatalogueOverrideRequest struct {
	ID     string `json:"id" binding:"required,max=600"`
	SameAs string `json:"sameAs,omitempty" binding:"max=600"`
}

// JointIssuesResponse lists the euro area's joint issues, newest first.
type JointIssuesResponse struct {
	Issues []services.JointIssue `json:"issues"`
}

// JointIssues godoc
//
//	@Summary		Joint issues of the euro area
//	@Description	The €2 coins the euro area's countries issued together (the Treaty of Rome in 2007, the EU flag in 2015…), newest first, each with every country's version.
//	@Tags			Coins
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	JointIssuesResponse
//	@Failure		401	{object}	ErrorResponse
//	@Router			/coin-catalogue/joint-issues [get]
func (h *CoinCatalogueHandler) JointIssues(c *gin.Context) {
	c.JSON(http.StatusOK, JointIssuesResponse{Issues: h.releases.JointIssues(c.Request.Context())})
}

// CoinCatalogueHandler serves the catalogue of commemorative and collector
// coins by country, marking those the user has.
type CoinCatalogueHandler struct {
	releases  *services.CoinReleasesService
	coins     *repository.CoinRepository
	photos    *services.CoinPhotoSearchService
	overrides *repository.CatalogueOverrideRepository
	numista   *services.NumistaCatalogService
}

// NewCoinCatalogueHandler creates the handler; photos finds which coins of
// the catalogue the user's are, and may be nil.
func NewCoinCatalogueHandler(releases *services.CoinReleasesService, coins *repository.CoinRepository, photos *services.CoinPhotoSearchService) *CoinCatalogueHandler {
	return &CoinCatalogueHandler{releases: releases, coins: coins, photos: photos}
}

// WithOverrides lets each user hide coins of the catalogue, or join one to
// another.
func (h *CoinCatalogueHandler) WithOverrides(overrides *repository.CatalogueOverrideRepository) *CoinCatalogueHandler {
	h.overrides = overrides
	return h
}

// WithNumista finds how many of each euro circulation coin were struck.
func (h *CoinCatalogueHandler) WithNumista(numista *services.NumistaCatalogService) *CoinCatalogueHandler {
	h.numista = numista
	return h
}

// userCatalogue applies the user's choices to coins of the catalogue.
func (h *CoinCatalogueHandler) userCatalogue(c *gin.Context, coins []services.CoinRelease) (shown, hidden []services.CoinRelease, ok bool) {
	if h.overrides == nil {
		return coins, []services.CoinRelease{}, true
	}
	overrides, err := h.overrides.List(c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return nil, nil, false
	}
	shown, hidden = services.ApplyCatalogueOverrides(coins, overrides)
	return shown, hidden, true
}

// ownedKeys finds the catalogue keys of the user's coins of a country ("" for
// every country of the catalogue).
func (h *CoinCatalogueHandler) ownedKeys(c *gin.Context, country string) (map[string]uint, bool) {
	coins, err := h.coins.CollectionCoinsWithReferences(c.GetUint("userId"), models.CoinKindCoin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return nil, false
	}
	return h.ownedKeysOf(c, coins, country), true
}

// ownedKeysOf finds the catalogue keys of some of the user's coins, of a
// country ("" for every country of the catalogue).
func (h *CoinCatalogueHandler) ownedKeysOf(c *gin.Context, coins []models.Coin, country string) map[string]uint {
	queries := []services.CoinPhotoQuery{}
	for i := range coins {
		code := services.CatalogueCountryCode(coins[i].Country)
		if code == "" || (country != "" && code != country) {
			continue
		}
		query := services.CoinPhotoQueryFor(&coins[i])
		// Its Numista type as cached: no request to Numista for the catalogue.
		query.CachedTypesOnly = true
		queries = append(queries, query)
	}
	return h.releases.OwnedKeys(c.Request.Context(), queries, h.photos)
}

// Countries godoc
//
//	@Summary		Countries of the coin catalogue
//	@Description	The countries of the catalogue, each in its currency: the euro (every €2 commemorative the ECB has published since 2004, the €5, €10 and €20 coins, and the collector coins the mints of Portugal, France and Austria sell) Portugal's escudo (its commemorative and collector coins, 1911–2001), and the commemoratives struck for circulation, from Numista, of the currencies the euro replaced (Germany's mark, France's franc, Spain's peseta, Italy's lira) and of countries outside it (the United Kingdom, Switzerland, the United States, Canada, Australia, New Zealand, Poland, Hungary, Romania, Russia, Brazil, Mexico, Argentina, Japan, Denmark, Norway, Gibraltar, the Isle of Man, Jersey, Guernsey), read in the background (a share of requests a day, country by country) and listed as Numista answers: a country still being read is listed already, pending, with the coins read so far. Each says how many commemorative and collector coins it lists, and how many of them the user has; a euro country, its €2 commemoratives year by year too. Then, year by year, the euro area's €2 commemoratives, with how many of each year the collection has; and each euro country's circulation coins, the eight of each year since its first euro coins, with how many of them the collection has.
//	@Tags			Coins
//	@Produce		json
//	@Success		200	{object}	CoinCatalogueCountriesResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue/countries [get]
func (h *CoinCatalogueHandler) Countries(c *gin.Context) {
	catalogue, _, ok := h.userCatalogue(c, h.releases.Catalogue(c.Request.Context()))
	if !ok {
		return
	}
	coins, err := h.coins.CollectionCoinsWithReferences(c.GetUint("userId"), models.CoinKindCoin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return
	}
	services.MarkOwnedReleases(catalogue, h.ownedKeysOf(c, coins, ""))
	byCountry := map[string]*CatalogueCountry{}
	countryYears := map[string]map[int]*CatalogueYear{}
	commemorativeYears := map[int]*CatalogueYear{}
	for _, coin := range catalogue {
		key := coin.Country + "|" + coin.Currency
		country := byCountry[key]
		if country == nil {
			country = &CatalogueCountry{Country: coin.Country, Currency: coin.Currency}
			byCountry[key] = country
			countryYears[key] = map[int]*CatalogueYear{}
		}
		if coin.Currency == "" && coin.Kind == services.CoinReleaseKindCommemorative {
			catalogueYears(commemorativeYears, coin)
			catalogueYears(countryYears[key], coin)
		}
		if coin.Kind == services.CoinReleaseKindCommemorative {
			country.Commemoratives++
			if coin.Owned {
				country.OwnedCommemoratives++
			}
		} else {
			country.Collector++
			if coin.Owned {
				country.OwnedCollector++
			}
		}
	}
	response := CoinCatalogueCountriesResponse{
		Countries:          make([]CatalogueCountry, 0, len(byCountry)),
		CommemorativeYears: sortedYears(commemorativeYears),
		Circulation:        []CatalogueCirculation{},
	}
	for country, years := range services.EuroCirculationYears(coins, time.Now().Year()) {
		response.Circulation = append(response.Circulation, CatalogueCirculation{Country: country, Years: years})
	}
	sort.Slice(response.Circulation, func(i, j int) bool { return response.Circulation[i].Country < response.Circulation[j].Country })
	// The other currencies' countries still being read: listed already, without coins or with some.
	for key := range h.releases.PendingCurrencyCatalogues() {
		country, currency, _ := strings.Cut(key, "|")
		if byCountry[key] == nil {
			byCountry[key] = &CatalogueCountry{Country: country, Currency: currency}
		}
		byCountry[key].Pending = true
	}
	for key, country := range byCountry {
		if years := countryYears[key]; len(years) > 0 {
			country.CommemorativeYears = sortedYears(years)
		}
		response.Countries = append(response.Countries, *country)
	}
	sort.Slice(response.Countries, func(i, j int) bool {
		a, b := response.Countries[i], response.Countries[j]
		return a.Country < b.Country || a.Country == b.Country && a.Currency < b.Currency
	})
	c.JSON(http.StatusOK, response)
}

// Country godoc
//
//	@Summary		A country's coin catalogue
//	@Description	A country's coins in one currency, newest first: in euros, its €2 commemoratives (every one the ECB has published since 2004), its €5, €10 and €20 coins and the collector coins its mint sells (Portugal, France, Austria); in escudos (currency PTE), Portugal's commemorative and collector coins of 1911–2001; in another currency (DEM, FRF, ESP, ITL for the currencies the euro replaced; GBP, CHF, USD, CAD, AUD and the others of countries outside it), the country's commemoratives struck for circulation, from Numista (a country still being read is read before the others, and is not complete until then). Each says whether a coin of the collection is it. The coins the user hid, or joined to another, are listed apart.
//	@Tags			Coins
//	@Produce		json
//	@Param			country		query		string	true	"The country's ISO code, e.g. PT"
//	@Param			currency	query		string	false	"The coins' currency (PTE for Portugal's escudos, DEM, FRF, ESP, ITL, or a country's outside the euro: GBP, USD…); the euro coins when omitted"	Enums(PTE, DEM, FRF, ESP, ITL, GBP, CHF, USD, CAD, AUD, NZD, PLN, HUF, RON, RUB, BRL, MXN, ARS, JPY, DKK, NOK, GIP, IMP, JEP, GGP)
//	@Success		200		{object}	CoinCatalogueResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue [get]
func (h *CoinCatalogueHandler) Country(c *gin.Context) {
	country := strings.ToUpper(strings.TrimSpace(c.Query("country")))
	currency := strings.ToUpper(strings.TrimSpace(c.Query("currency")))
	if currency == "" && services.CatalogueCountryName(country) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "country must be the ISO code of a country of the catalogue"})
		return
	}
	if currency != "" && !services.CatalogueCurrency(country, currency) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "currency must be one the catalogue has the country's coins in, or omitted for the euro"})
		return
	}
	coins := []services.CoinRelease{}
	for _, coin := range h.releases.Catalogue(c.Request.Context()) {
		if coin.Country == country && coin.Currency == currency {
			coins = append(coins, coin)
		}
	}
	coins, hidden, ok := h.userCatalogue(c, coins)
	if !ok {
		return
	}
	owned, ok := h.ownedKeys(c, country)
	if !ok {
		return
	}
	services.MarkOwnedReleases(coins, owned)
	services.MarkOwnedReleases(hidden, owned)
	wishlist, err := h.coins.WishlistCoinsWithReferences(c.GetUint("userId"), models.CoinKindCoin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return
	}
	ofCountry := []models.Coin{}
	for _, coin := range wishlist {
		if services.CatalogueCountryCode(coin.Country) == country {
			ofCountry = append(ofCountry, coin)
		}
	}
	services.MarkWishlistReleases(coins, h.releases.OwnedKeys(c.Request.Context(), wishlistQueries(ofCountry, nil), h.photos))
	complete := h.releases.CatalogueComplete()
	if currency != "" && currency != "PTE" {
		// A country in another currency: read before the others while some of its coins are still to come.
		complete = !h.releases.PendingCurrencyCatalogues()[country+"|"+currency]
		if !complete {
			h.releases.WantCurrencyCatalogue(country, currency)
		}
	}
	c.JSON(http.StatusOK, CoinCatalogueResponse{Country: country, Coins: coins, Hidden: hidden, Complete: complete})
}

// SetOverride godoc
//
//	@Summary		Hide a coin of the catalogue, or join it to another
//	@Description	Hides a coin of the catalogue from the user's catalogue and checklist sets; or, with sameAs, says it is the same coin as another of the same country and currency, which is then listed in its place (and is the user's when the user has either). It replaces what the user had chosen for the coin.
//	@Tags			Coins
//	@Accept			json
//	@Param			request	body	CatalogueOverrideRequest	true	"The coin's id, and the other's"
//	@Success		204
//	@Failure		400	{object}	ErrorResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue/overrides [put]
func (h *CoinCatalogueHandler) SetOverride(c *gin.Context) {
	var request CatalogueOverrideRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	catalogue := h.releases.Catalogue(c.Request.Context())
	coin, ok := services.FindCatalogueCoin(catalogue, request.ID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a coin of the catalogue"})
		return
	}
	sameAs := ""
	if request.SameAs != "" {
		other, ok := services.FindCatalogueCoin(catalogue, request.SameAs)
		if !ok || other.Country != coin.Country || other.Currency != coin.Currency || other.ID == coin.ID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sameAs must be another coin of the catalogue, of the same country and currency"})
			return
		}
		sameAs = other.ID
	}
	userID := c.GetUint("userId")
	// One choice per coin, whichever of its ids it was made by.
	if err := h.overrides.Delete(userID, coin.Keys); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the choice"})
		return
	}
	if err := h.overrides.Set(userID, coin.ID, sameAs, time.Now()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the choice"})
		return
	}
	c.Status(http.StatusNoContent)
}

// DeleteOverride godoc
//
//	@Summary		Show a coin of the catalogue again
//	@Description	Forgets the user's choice for a coin of the catalogue: hidden, it is listed again; joined to another, it is listed apart again.
//	@Tags			Coins
//	@Param			id	query	string	true	"The coin's id"
//	@Success		204
//	@Failure		400	{object}	ErrorResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue/overrides [delete]
func (h *CoinCatalogueHandler) DeleteOverride(c *gin.Context) {
	id := strings.TrimSpace(c.Query("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	keys := []string{id}
	if coin, ok := services.FindCatalogueCoin(h.releases.Catalogue(c.Request.Context()), id); ok {
		keys = coin.Keys
	}
	if err := h.overrides.Delete(c.GetUint("userId"), keys); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the choice"})
		return
	}
	c.Status(http.StatusNoContent)
}

// EuroGridResponse is every euro country's coins, to show in a grid: the
// eight face values (from 2 euro), the common side's two series, and each
// country's circulation coins series by series and €2 commemoratives, with
// those the collection has.
type EuroGridResponse struct {
	Values      []string                  `json:"values" example:"2euro,1euro,50cent,20cent,10cent,5cent,2cent,1cent"`
	CommonSides []services.EuroGridSeries `json:"commonSides"`
	Countries   []EuroGridCountry         `json:"countries"`
}

// EuroGridCountry is a euro country's circulation coins, series by series
// (oldest first), and its €2 commemoratives (oldest first), each saying
// whether the collection has it.
type EuroGridCountry struct {
	Country        string                    `json:"country" example:"BE"`
	Series         []services.EuroGridSeries `json:"series"`
	Commemoratives []services.CoinRelease    `json:"commemoratives"`
}

// EuroGrid godoc
//
//	@Summary		Every euro coin, by country
//	@Description	Each euro country's coins, for a grid: its circulation coins series by series (a new monarch, pope or design; the ECB's image of each of the eight coins, and the years of the series the collection has it of), and its €2 commemoratives (every one the ECB has published since 2004, the joint issues included, oldest first, marked when the collection has it, and when the wishlist has it with that wishlist coin). With the eight face values and the common side's two series (the first map of Europe, and the new one from 2007). The coins the user hid from the catalogue are left out.
//	@Tags			Coins
//	@Produce		json
//	@Success		200	{object}	EuroGridResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue/euro-grid [get]
func (h *CoinCatalogueHandler) EuroGrid(c *gin.Context) {
	commemoratives := []services.CoinRelease{}
	for _, coin := range h.releases.Catalogue(c.Request.Context()) {
		if coin.Kind == services.CoinReleaseKindCommemorative && coin.Currency == "" && coin.Country != "" && coin.FaceValue == 2 {
			commemoratives = append(commemoratives, coin)
		}
	}
	commemoratives, _, ok := h.userCatalogue(c, commemoratives)
	if !ok {
		return
	}
	coins, err := h.coins.CollectionCoinsWithReferences(c.GetUint("userId"), models.CoinKindCoin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return
	}
	services.MarkOwnedReleases(commemoratives, h.ownedKeysOf(c, coins, ""))
	wishlist, err := h.coins.WishlistCoinsWithReferences(c.GetUint("userId"), models.CoinKindCoin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read the catalogue"})
		return
	}
	services.MarkWishlistReleases(commemoratives, h.releases.OwnedKeys(c.Request.Context(), wishlistQueries(wishlist, nil), h.photos))
	sort.SliceStable(commemoratives, func(i, j int) bool { return commemoratives[i].From < commemoratives[j].From })
	byCountry := map[string][]services.CoinRelease{}
	for _, coin := range commemoratives {
		byCountry[coin.Country] = append(byCountry[coin.Country], coin)
	}
	response := EuroGridResponse{Values: services.EuroGridValues, CommonSides: services.EuroCommonSides(), Countries: []EuroGridCountry{}}
	for _, country := range services.EuroCirculationGrid(coins, time.Now().Year()) {
		ofCountry := byCountry[country.Country]
		if ofCountry == nil {
			ofCountry = []services.CoinRelease{}
		}
		response.Countries = append(response.Countries, EuroGridCountry{Country: country.Country, Series: country.Series, Commemoratives: ofCountry})
	}
	c.JSON(http.StatusOK, response)
}

// EuroGridMintages godoc
//
//	@Summary		How many of a euro circulation coin were struck
//	@Description	A euro country's circulation coin of a face value, struck from one year to another (a series of the grid): its Numista types of those years, each with its issues of those years (the year, the mint mark, how many were struck, Numista's comment). Numista's answers are kept: its search of a country and value for three months, a type's issues as the shared cache keeps them.
//	@Tags			Coins
//	@Produce		json
//	@Param			country	query		string	true	"The country's ISO code, e.g. BE"
//	@Param			value	query		string	true	"The face value"	Enums(2euro, 1euro, 50cent, 20cent, 10cent, 5cent, 2cent, 1cent)
//	@Param			from	query		int		true	"The series' first year"
//	@Param			to		query		int		false	"The series' last year; still struck when omitted"
//	@Success		200		{object}	services.EuroGridMintages
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coin-catalogue/euro-grid/mintages [get]
func (h *CoinCatalogueHandler) EuroGridMintages(c *gin.Context) {
	country := strings.ToUpper(strings.TrimSpace(c.Query("country")))
	value := strings.TrimSpace(c.Query("value"))
	from, fromErr := strconv.Atoi(c.Query("from"))
	to := 0
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < from {
			c.JSON(http.StatusBadRequest, gin.H{"error": "to must be a year from the series' first"})
			return
		}
		to = parsed
	}
	if services.CatalogueCountryName(country) == "" || !services.EuroGridValue(value) || fromErr != nil || from < 1999 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "country must be a euro country's ISO code, value one of the eight face values, and from a year since 1999"})
		return
	}
	if h.numista == nil {
		c.JSON(http.StatusOK, services.EuroGridMintages{Status: models.NumistaDataStatusUnconfigured, Types: []services.EuroGridMintageType{}})
		return
	}
	c.JSON(http.StatusOK, h.numista.EuroCirculationMintages(c.Request.Context(), country, value, from, to, time.Now().Year()))
}
