package handlers

import (
	"math"
	"net/http"

	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// CollectionSummaryHandler serves the collection's headline numbers.
type CollectionSummaryHandler struct {
	coins       *repository.CoinRepository
	rates       *services.ExchangeRateService
	settings    *services.SettingsService
	circulation *services.CoinCirculationService
	faceValues  *services.CollectionFaceValueService
}

// WithCirculation adds how many coins are still legal tender.
func (h *CollectionSummaryHandler) WithCirculation(circulation *services.CoinCirculationService) *CollectionSummaryHandler {
	h.circulation = circulation
	return h
}

// WithFaceValues adds the collection's face value, and how much more its
// items are worth.
func (h *CollectionSummaryHandler) WithFaceValues(faceValues *services.CollectionFaceValueService) *CollectionSummaryHandler {
	h.faceValues = faceValues
	return h
}

// NewCollectionSummaryHandler creates a new CollectionSummaryHandler.
func NewCollectionSummaryHandler(coins *repository.CoinRepository) *CollectionSummaryHandler {
	return &CollectionSummaryHandler{coins: coins}
}

// WithExchangeRates adds the collection value in euros.
func (h *CollectionSummaryHandler) WithExchangeRates(rates *services.ExchangeRateService) *CollectionSummaryHandler {
	h.rates = rates
	return h
}

// WithSettings adds the collection currency, the currency amounts are kept in.
func (h *CollectionSummaryHandler) WithSettings(settings *services.SettingsService) *CollectionSummaryHandler {
	h.settings = settings
	return h
}

// CollectionSummaryResponse is the collection summary, its value in euros and
// its rarest, oldest and most valuable coins.
type CollectionSummaryResponse struct {
	repository.CollectionSummary
	Highlights repository.CollectionHighlights `json:"highlights"`
	// Currency is the collection currency (an ISO code: EUR, USD, GBP…):
	// TotalValue and the highlights' values are in it.
	Currency string `json:"currency" example:"EUR"`
	// TotalValueEUR is TotalValue in euros: as is for a euro collection, else
	// converted with the ECB rate of its currency; null when no rate is available.
	TotalValueEUR *float64 `json:"totalValueEur"`
	// ExchangeRate is the latest ECB rate for the US dollar, when available.
	ExchangeRate *services.ExchangeRate `json:"exchangeRate,omitempty"`
	// FaceValue sums the items' face values, each times its quantity, in the
	// collection currency: the face values in euros, and in escudos at their
	// fixed rate of 200.482 to the euro; null when it cannot be converted to
	// the collection currency. WithoutFaceValue counts the other items held.
	FaceValue        *float64 `json:"faceValue"`
	WithoutFaceValue int64    `json:"withoutFaceValue"`
	// ValueOverFace is how much more the items with both a face value and a
	// current value are worth than their face value, in percent (negative
	// when less); null when no item has both.
	ValueOverFace *float64 `json:"valueOverFace"`
	// ExtinctCountries counts the collection's countries that no longer exist
	// (USSR, Yugoslavia, Ottoman Empire, Portuguese Angola…), each once
	// however its coins write it, a colony with today's country's name by its
	// coins' years; they are among Countries. ExtinctTotal is how many the
	// app knows (GET /coins/extinct-countries lists them).
	ExtinctCountries int64 `json:"extinctCountries"`
	ExtinctTotal     int64 `json:"extinctTotal" example:"98"`
	// CurrentCoins are circulation coins still legal tender, as Numista says
	// of their types (collector coins are not);
	// CirculationUnknown are coins it says nothing of (not linked to Numista).
	// These four count every coin held, with its quantity.
	CurrentCoins       int64 `json:"currentCoins"`
	CirculationUnknown int64 `json:"circulationUnknown"`
	// CommemorativeCoins are of types Numista says commemorate something;
	// CommemorativeUnknown are coins it says nothing of.
	CommemorativeCoins   int64 `json:"commemorativeCoins"`
	CommemorativeUnknown int64 `json:"commemorativeUnknown"`
	// Classifications are Numista's kinds of coin found in the collection,
	// the usual ones first; coins Numista says nothing of are in none. Each
	// coin counts once, as the gallery lists it.
	Classifications []CollectionClassification `json:"classifications"`
	// ByGrade counts the pieces held of each grade, each with its quantity;
	// those without a grade are the others of Coins.
	ByGrade []repository.GradeCount `json:"byGrade"`
	// Circulation sorts the items as the list's circulation filter does,
	// each counted once, as the gallery lists it.
	Circulation CollectionCirculation `json:"circulation"`
}

// CollectionCirculation counts the collection's items (each once, whatever
// its quantity) by what Numista says of their types: still legal tender, no
// longer (with those of countries that no longer exist), issued for
// collectors rather than for circulation, and those it says nothing of.
type CollectionCirculation struct {
	Current        int64 `json:"current"`
	Demonetized    int64 `json:"demonetized"`
	NonCirculating int64 `json:"nonCirculating"`
	Unknown        int64 `json:"unknown"`
}

// CollectionClassification is one Numista kind of coin and how many of the
// collection's coins are of it.
type CollectionClassification struct {
	// Key is "standard", "circulating-commemorative", "non-circulating" or,
	// for another kind, its label; it is the coin list's classification filter.
	Key string `json:"key"`
	// Label is Numista's name for it, in the language it was looked up in.
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// Summary returns the number of coins, coin types, countries and coincards in
// the collection, its total value in euros and its notable coins.
//
//	@Summary		Get collection summary
//	@Description	Counts the user's collection coins (excluding the wishlist), their distinct types (coins linked to the same Numista type count once; other coins once per distinct name), their distinct countries (and how many of them no longer exist), how many circulation coins are still legal tender (from their cached Numista types; collector coins and coins of extinct countries are not) how many are commemorative and how many are of each Numista kind of coin (standard circulation, circulating commemorative, non-circulating…), how many coins have no country, how many coins are in a coincard and how many pieces are of each grade (with their quantities). Also sums the coins' current values (kept in the collection currency) and gives the total in euros, converted with the ECB daily reference rates (cached; null when unavailable), and names the rarest (fixed rarity scale; ties go to the more valuable), oldest (lowest year) and most valuable (current value) coins. Sums the face values too (from the coins' Numista types as cached, else their denominations), in the collection currency: those in euros, and in escudos at their fixed rate of 200.482 to the euro; and says how much more, in percent, the coins with both a face value and a current value are worth than their face value.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"Only the coins or only the banknotes (every item when omitted)"	Enums(coin, banknote)
//	@Success		200		{object}	CollectionSummaryResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/summary [get]
func (h *CollectionSummaryHandler) Summary(c *gin.Context) {
	kind, ok := coinKindQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	summary, err := h.coins.CollectionSummary(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
		return
	}
	highlights, err := h.coins.CollectionHighlights(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
		return
	}
	byGrade, err := h.coins.GradeCounts(c.GetUint("userId"), kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
		return
	}
	response := CollectionSummaryResponse{CollectionSummary: summary, Highlights: highlights, Currency: h.settings.CollectionCurrency(), Classifications: []CollectionClassification{}, ByGrade: byGrade}
	collection := false
	countryYears, err := h.coins.CoinCountryYears(c.GetUint("userId"), kind, &collection)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
		return
	}
	extinct := map[string]bool{}
	for _, coin := range countryYears {
		if country, ok := services.ExtinctCountryOf(coin.Country, coin.Year); ok {
			extinct[country.Key] = true
		}
	}
	response.ExtinctCountries, response.ExtinctTotal = int64(len(extinct)), int64(len(services.ExtinctCountries))
	if h.circulation != nil {
		sorted, err := h.circulation.Classify(c.GetUint("userId"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
			return
		}
		// Only the items of the kind asked for count, each with its quantity.
		quantities, err := h.coins.CollectionQuantities(c.GetUint("userId"), kind)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
			return
		}
		held := func(ids []uint) int64 {
			n := int64(0)
			for _, id := range ids {
				n += quantities[id]
			}
			return n
		}
		// The gallery's kind-of-coin filter counts the coins it lists, once each.
		listed := func(ids []uint) int64 {
			n := int64(0)
			for _, id := range ids {
				if quantities[id] > 0 {
					n++
				}
			}
			return n
		}
		response.CurrentCoins, response.CirculationUnknown = held(sorted.Current), held(sorted.Unknown)
		response.CommemorativeCoins, response.CommemorativeUnknown = held(sorted.Commemorative), held(sorted.CommemorativeUnknown)
		response.Circulation = CollectionCirculation{
			Current: listed(sorted.Current), Demonetized: listed(sorted.Demonetized),
			NonCirculating: listed(sorted.NonCirculating), Unknown: listed(sorted.Unknown),
		}
		for _, group := range sorted.SortedClassifications() {
			if n := listed(group.CoinIDs); n > 0 {
				response.Classifications = append(response.Classifications, CollectionClassification{Key: group.Key, Label: group.Label, Count: n})
			}
		}
	}
	// How much of the collection currency one euro buys.
	perEUR, perEURKnown := 1.0, response.Currency == services.CurrencyEUR
	if perEURKnown {
		total := math.Round(summary.TotalValue*100) / 100
		response.TotalValueEUR = &total
	}
	if h.rates != nil {
		if rates, err := h.rates.Rates(c.Request.Context()); err == nil {
			if usd, ok := rates.Rate(services.CurrencyUSD); ok {
				response.ExchangeRate = &services.ExchangeRate{USDPerEUR: usd, Date: rates.Date}
			}
			if rate, ok := rates.Rate(response.Currency); ok && response.TotalValueEUR == nil {
				total := math.Round(summary.TotalValue/rate*100) / 100
				response.TotalValueEUR = &total
				perEUR, perEURKnown = rate, true
			}
		}
	}
	if h.faceValues != nil {
		faces, err := h.faceValues.Summarise(c.GetUint("userId"), kind)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to summarise the collection"})
			return
		}
		response.WithoutFaceValue = faces.Without
		if perEURKnown {
			total := math.Round(faces.EUR*perEUR*100) / 100
			response.FaceValue = &total
			if faces.ValuedEUR > 0 {
				over := math.Round((faces.Value/(faces.ValuedEUR*perEUR)-1)*1000) / 10
				response.ValueOverFace = &over
			}
		}
	}
	c.JSON(http.StatusOK, response)
}
