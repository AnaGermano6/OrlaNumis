package handlers

import (
	"net/http"

	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// MintSuggestionHandler proposes a mint for the coins of the collection that
// have none.
type MintSuggestionHandler struct {
	svc    *services.MintSuggestionService
	logger *services.Logger
}

// NewMintSuggestionHandler creates the handler; logger may be nil.
func NewMintSuggestionHandler(svc *services.MintSuggestionService, logger *services.Logger) *MintSuggestionHandler {
	return &MintSuggestionHandler{svc: svc, logger: logger}
}

// MintSuggestionsResponse is the mints proposed.
type MintSuggestionsResponse struct {
	Suggestions []services.MintSuggestion `json:"suggestions"`
}

// Suggestions proposes a mint for each coin with none.
//
//	@Summary		Suggest mints
//	@Description	Proposes a mint for each collection coin (not a banknote, nor the wishlist) with none, from what the app keeps of its Numista type (no Numista request is made): the mint every issue of the coin's year names, by its mint mark ("INCM"; "B" on a Swiss coin; the initials of one of the type's mints, "FM") or in Numista's note on it (source issues), or else the type's only mint (source type). A year with an issue that names no mint, or another, says nothing. The mint is written the way the collection writes it; onMap tells whether it is on the map of mints. Nothing is saved: apply them with the mint bulk action.
//	@Tags			Coins
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	MintSuggestionsResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/mint-suggestions [get]
func (h *MintSuggestionHandler) Suggestions(c *gin.Context) {
	suggestions, err := h.svc.Suggestions(c.GetUint("userId"))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("coins", "Mint suggestions failed: %v", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not suggest mints"})
		return
	}
	c.JSON(http.StatusOK, MintSuggestionsResponse{Suggestions: suggestions})
}
