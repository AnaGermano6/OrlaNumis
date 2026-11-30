package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// SimilarCoinsResponse lists the user's items like the one being added.
type SimilarCoinsResponse struct {
	Matches []services.SimilarCoin `json:"matches"`
}

// Similar finds the user's items like one about to be added, so that it is
// not added twice by mistake.
//
//	@Summary		Find coins like one being added
//	@Description	Returns the user's coins or banknotes (in the collection and on the wishlist) like the one described, the likest first: the very banknote (its serial number), the same Numista type of the same year or issue, the same country, face value, year and subject; then the same Numista type of other years (reason other_year), which are other coins.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind			query		string	false	"coin or banknote"	Enums(coin, banknote)	default(coin)
//	@Param			name			query		string	false	"Its name"
//	@Param			country			query		string	false	"Its country"
//	@Param			denomination	query		string	false	"Its face value"
//	@Param			year			query		int		false	"Its year"
//	@Param			numistaTypeId	query		int		false	"Its Numista type"
//	@Param			numistaIssueId	query		int		false	"Its Numista issue"
//	@Param			serialNumber	query		string	false	"A banknote's serial number"
//	@Success		200				{object}	SimilarCoinsResponse
//	@Failure		400				{object}	ErrorResponse
//	@Failure		500				{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/similar [get]
func (h *CoinHandler) Similar(c *gin.Context) {
	kind := strings.TrimSpace(c.DefaultQuery("kind", models.CoinKindCoin))
	if !models.ValidCoinKind(kind) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	query := services.SimilarCoinQuery{Kind: kind}
	for _, field := range []struct {
		name  string
		max   int
		value *string
	}{{"name", 200, &query.Name}, {"country", 120, &query.Country}, {"denomination", 200, &query.Denomination}, {"serialNumber", 100, &query.SerialNumber}} {
		*field.value = strings.TrimSpace(c.Query(field.name))
		if len([]rune(*field.value)) > field.max {
			c.JSON(http.StatusBadRequest, gin.H{"error": field.name + " is too long"})
			return
		}
	}
	for _, field := range []struct {
		name  string
		value *int
	}{{"numistaTypeId", &query.NumistaTypeID}, {"numistaIssueId", &query.NumistaIssueID}} {
		value, ok := optionalIntQuery(c, field.name, 0, models.NumistaMaxID)
		if !ok {
			return
		}
		*field.value = value
	}
	if raw := strings.TrimSpace(c.Query("year")); raw != "" {
		year, err := strconv.Atoi(raw)
		if err != nil || year < -5000 || year > 3000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "year must be a year"})
			return
		}
		query.Year = &year
	}
	rows, err := h.repo.SimilarCandidates(c.GetUint("userId"), kind)
	if err != nil {
		h.logger.Error("coins", "Looking for coins like one being added failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to look for similar coins"})
		return
	}
	c.JSON(http.StatusOK, SimilarCoinsResponse{Matches: services.FindSimilarCoins(rows, query)})
}

// NumistaTypeHolding is how many items of a Numista type the user has.
type NumistaTypeHolding struct {
	ID         int   `json:"id"`
	Collection int64 `json:"collection"`
	Wishlist   int64 `json:"wishlist"`
	// WishlistCoinID is the wishlist's item of the type when it has one only
	// (a heart takes it off again).
	WishlistCoinID uint `json:"wishlistCoinId,omitempty"`
}

// NumistaTypesResponse lists the Numista types of the user's items.
type NumistaTypesResponse struct {
	Types []NumistaTypeHolding `json:"types"`
}

// NumistaTypes counts the user's items by Numista type, so that a catalogue
// search can show those already held or wished for.
//
//	@Summary		Count the user's coins by Numista type
//	@Description	Returns, for each Numista type the user's coins or banknotes are linked to, how many are in the collection (counting quantities) and on the wishlist.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	false	"coin or banknote"	Enums(coin, banknote)	default(coin)
//	@Success		200		{object}	NumistaTypesResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/numista-types [get]
func (h *CoinHandler) NumistaTypes(c *gin.Context) {
	kind := strings.TrimSpace(c.DefaultQuery("kind", models.CoinKindCoin))
	if !models.ValidCoinKind(kind) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind must be 'coin' or 'banknote'"})
		return
	}
	rows, err := h.repo.NumistaTypeCounts(c.GetUint("userId"), kind)
	if err != nil {
		h.logger.Error("coins", "Counting coins by Numista type failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count coins by Numista type"})
		return
	}
	// Each type's place in the list (the list grows, so no pointers into it).
	byType := map[int]int{}
	response := NumistaTypesResponse{Types: []NumistaTypeHolding{}}
	for _, row := range rows {
		id, err := strconv.Atoi(strings.TrimSpace(row.NumistaTypeID))
		if err != nil || id <= 0 {
			continue
		}
		index, ok := byType[id]
		if !ok {
			index = len(response.Types)
			response.Types = append(response.Types, NumistaTypeHolding{ID: id})
			byType[id] = index
		}
		holding := &response.Types[index]
		if row.IsWishlist {
			holding.Wishlist += row.Quantity
			// One item only, the heart can take it off; a type written two ways ("1234", "01234") has two rows.
			if holding.WishlistCoinID == 0 && row.Items == 1 {
				holding.WishlistCoinID = row.CoinID
			} else {
				holding.WishlistCoinID = 0
			}
		} else {
			holding.Collection += row.Quantity
		}
	}
	c.JSON(http.StatusOK, response)
}
