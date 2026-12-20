package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// CoinCountryHandler lists coin countries and fills them from Numista.
type CoinCountryHandler struct {
	coins *repository.CoinRepository
	svc   *services.CoinCountryService
}

// NewCoinCountryHandler creates a new CoinCountryHandler.
func NewCoinCountryHandler(coins *repository.CoinRepository, svc *services.CoinCountryService) *CoinCountryHandler {
	return &CoinCountryHandler{coins: coins, svc: svc}
}

// Countries lists the collection's countries with coin counts.
//
//	@Summary		List collection countries
//	@Description	Returns each country of the user's collection coins (excluding the wishlist) with how many coins it has, alphabetically.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{array}		repository.CountryCount
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/countries [get]
func (h *CoinCountryHandler) Countries(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	counts, err := h.coins.CountryCounts(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list countries"})
		return
	}
	if counts == nil {
		counts = []repository.CountryCount{}
	}
	c.JSON(http.StatusOK, counts)
}

// ExtinctCountries lists the countries that no longer exist, with the
// collection's coins of each.
//
//	@Summary		List the countries that no longer exist
//	@Description	Returns every country that no longer exists the app knows (the 20th century's, the empires and older states, the colonies), by group, each with the years it existed, the ISO codes of the countries it is part of today, how many of the user's collection items are of it and how many of the wishlist's; how many of them the collection has, in all and in each group. A colony with today's country's name (Angola, Macau) counts by its coins' years.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{object}	services.ExtinctCountriesReport
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/extinct-countries [get]
func (h *CoinCountryHandler) ExtinctCountries(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	collection, wishlist := false, true
	held, err := h.coins.CoinCountryYears(c.GetUint("userId"), kind, &collection)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list countries"})
		return
	}
	wanted, err := h.coins.CoinCountryYears(c.GetUint("userId"), kind, &wishlist)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list countries"})
		return
	}
	c.JSON(http.StatusOK, services.ReportExtinctCountries(held, wanted))
}

// WishlistFilters lists what the wishlist can be filtered by.
//
//	@Summary		List the wishlist's countries and years
//	@Description	Returns the countries of the user's wishlist items (alphabetically) and their years (the most recent first), each with how many items it has, and how many items the wishlist has; the list filters by them with country and year. With kind, only the wishlist's coins or banknotes; coins and banknotes always count the whole wishlist's.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{object}	repository.WishlistFilters
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/wishlist-filters [get]
func (h *CoinCountryHandler) WishlistFilters(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	filters, err := h.coins.WishlistFilters(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list the wishlist's filters"})
		return
	}
	c.JSON(http.StatusOK, filters)
}

// Periods lists a country's periods with coin counts.
//
//	@Summary		List a country's periods
//	@Description	Returns the periods of the user's collection coins (excluding the wishlist) of one country, the most recent first, with how many coins each has and the years they span.
//	@Tags			Coins
//	@Produce		json
//	@Param			country	query		string	true	"Country, as the collection names it"
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{array}		repository.PeriodCount
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/periods [get]
func (h *CoinCountryHandler) Periods(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	country := models.NormalizeCoinCountry(c.Query("country"))
	if country == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "country is required"})
		return
	}
	counts, err := h.coins.PeriodCounts(c.GetUint("userId"), kind, country)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list periods"})
		return
	}
	if counts == nil {
		counts = []repository.PeriodCount{}
	}
	services.SortPeriodsMostRecentFirst(counts)
	c.JSON(http.StatusOK, counts)
}

// Denominations lists the collection's face values with coin counts.
//
//	@Summary		List collection face values
//	@Description	Returns each face value of the user's collection coins (excluding the wishlist) with how many coins have it, by unit (alphabetically, without case, accents or plural) and amount, the smallest first (1, 2, 2½, 5, 10 Euro together); one written in more than one way ("2 euro", "2 Euros") is listed once, as most of its coins write it, and the coin list's face value filter keeps all of them.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{array}		repository.DenominationCount
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/denominations [get]
func (h *CoinCountryHandler) Denominations(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	counts, err := h.coins.DenominationCounts(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list face values"})
		return
	}
	if counts == nil {
		counts = []repository.DenominationCount{}
	}
	c.JSON(http.StatusOK, counts)
}

// Eras lists the collection's eras with coin counts.
//
//	@Summary		List collection eras
//	@Description	Returns each era of the user's collection coins (excluding the wishlist) with how many coins have it, the most common first; the coin list takes one as its era filter.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{array}		repository.EraCount
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/eras [get]
func (h *CoinCountryHandler) Eras(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	counts, err := h.coins.EraCounts(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list eras"})
		return
	}
	if counts == nil {
		counts = []repository.EraCount{}
	}
	c.JSON(http.StatusOK, counts)
}

// Themes lists the collection's themes with coin counts.
//
//	@Summary		List collection themes
//	@Description	Returns each theme of the user's collection coins (excluding the wishlist) with how many coins have it, the most common first; the coin list takes one as its theme filter.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only coins or only banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{array}		repository.ThemeCount
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/themes [get]
func (h *CoinCountryHandler) Themes(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	counts, err := h.coins.ThemeCounts(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list themes"})
		return
	}
	if counts == nil {
		counts = []repository.ThemeCount{}
	}
	c.JSON(http.StatusOK, counts)
}

// FillFromNumista sets missing countries from the coins' Numista types.
//
//	@Summary		Fill coin countries from Numista
//	@Description	For the user's coins that have no country but are linked to a Numista type, sets the country from the type's issuer. Handles up to 25 coins per call (issuer details are cached for 30 days); call again while remaining > 0. Stops early when Numista is not configured or the quota is spent (see status).
//	@Tags			Coins
//	@Produce		json
//	@Param			coinId	query		int		false	"Only this coin"
//	@Param			lang	query		string	false	"Language of country names"	default(en)
//	@Success		200		{object}	models.CoinCountryFillResult
//	@Failure		400		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/country-from-numista [post]
func (h *CoinCountryHandler) FillFromNumista(c *gin.Context) {
	lang, ok := numistaQueryLang(c)
	if !ok {
		return
	}
	var coinID uint64
	if raw := strings.TrimSpace(c.Query("coinId")); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || parsed == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "coinId must be a positive integer"})
			return
		}
		coinID = parsed
	}
	// The gallery fills countries on its own when grouped by country: it
	// waits when the month's Numista quota runs low.
	c.JSON(http.StatusOK, h.svc.FillFromNumista(services.WithNumistaBackground(c.Request.Context()), c.GetUint("userId"), uint(coinID), lang))
}
