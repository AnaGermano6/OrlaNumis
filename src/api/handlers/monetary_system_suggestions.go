package handlers

import (
	"net/http"

	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// MonetarySystemSuggestionHandler proposes a monetary system for the items
// of the collection that have none.
type MonetarySystemSuggestionHandler struct {
	svc    *services.MonetarySystemSuggestionService
	logger *services.Logger
}

// NewMonetarySystemSuggestionHandler creates the handler; logger may be nil.
func NewMonetarySystemSuggestionHandler(svc *services.MonetarySystemSuggestionService, logger *services.Logger) *MonetarySystemSuggestionHandler {
	return &MonetarySystemSuggestionHandler{svc: svc, logger: logger}
}

// MonetarySystemSuggestionsResponse is the monetary systems proposed.
type MonetarySystemSuggestionsResponse struct {
	Suggestions []services.MonetarySystemSuggestion `json:"suggestions"`
}

// Suggestions proposes a monetary system for each item with none.
//
//	@Summary		Suggest monetary systems
//	@Description	Proposes a monetary system for each collection item (coin or banknote, not the wishlist) with none: the one of its Numista type when the app keeps the type (source numista; no Numista request is made), or else the only one its country used in its year (source country): among the collection's other items, then the euro (a face value in euros, or a member of the euro area since it joined) and Portugal's escudo (1911–2001). Items with no clue are left out. Nothing is saved: apply them with the monetarySystem bulk action.
//	@Tags			Coins
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	MonetarySystemSuggestionsResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/monetary-system-suggestions [get]
func (h *MonetarySystemSuggestionHandler) Suggestions(c *gin.Context) {
	suggestions, err := h.svc.Suggestions(c.GetUint("userId"))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("coins", "Monetary system suggestions failed: %v", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not suggest monetary systems"})
		return
	}
	c.JSON(http.StatusOK, MonetarySystemSuggestionsResponse{Suggestions: suggestions})
}
