package handlers

import (
	"errors"
	"net/http"

	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// CoinPropertiesHandler shows how many coins use each category, theme and era, and
// moves them when an admin renames or takes out an option.
type CoinPropertiesHandler struct {
	svc *services.CoinService
}

// NewCoinPropertiesHandler creates the handler.
func NewCoinPropertiesHandler(svc *services.CoinService) *CoinPropertiesHandler {
	return &CoinPropertiesHandler{svc: svc}
}

// CoinPropertyUsageResponse counts the coins by category, theme and era.
type CoinPropertyUsageResponse struct {
	Categories []repository.PropertyCount `json:"categories"`
	Themes     []repository.PropertyCount `json:"themes"`
	Eras       []repository.PropertyCount `json:"eras"`
}

// CoinPropertyMoveRequest moves the coins of one category or era to another.
type CoinPropertyMoveRequest struct {
	Property string `json:"property" binding:"required" enums:"category,theme,era" example:"theme"`
	From     string `json:"from" example:"Sport"`
	// To is empty to leave the theme or era unset.
	To string `json:"to" example:"Sports"`
}

// CoinPropertyMoveResponse says how many coins were moved.
type CoinPropertyMoveResponse struct {
	Moved int64 `json:"moved" example:"3"`
}

// Usage counts the coins by category and era.
//
//	@Summary		Coins by category, theme and era
//	@Description	Counts the coins of every user, the wishlist's too, by category, by theme and by era, the most used first, so Admin › Propriedades can show which options are in use. Admin only.
//	@Tags			Admin
//	@Produce		json
//	@Success		200	{object}	CoinPropertyUsageResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/admin/coin-properties/usage [get]
func (h *CoinPropertiesHandler) Usage(c *gin.Context) {
	categories, themes, eras, err := h.svc.CoinPropertyUsage()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Could not count the coins", err)
		return
	}
	c.JSON(http.StatusOK, CoinPropertyUsageResponse{Categories: categories, Themes: themes, Eras: eras})
}

// Move gives the coins of one category or era another.
//
//	@Summary		Move coins to another category, theme or era
//	@Description	Gives every coin of every user that has the category, theme or era "from" the value "to", after the option was renamed or taken out of the list (save the list first: "to" must be an option a coin may have, or empty to leave it unset). The coins' update time is left alone. Admin only.
//	@Tags			Admin
//	@Accept			json
//	@Produce		json
//	@Param			body	body		CoinPropertyMoveRequest	true	"What to move"
//	@Success		200		{object}	CoinPropertyMoveResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/admin/coin-properties/move [post]
func (h *CoinPropertiesHandler) Move(c *gin.Context) {
	var req CoinPropertyMoveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	moved, err := h.svc.MoveCoinProperty(req.Property, req.From, req.To)
	if errors.Is(err, services.ErrCoinPropertyUnknown) || errors.Is(err, services.ErrCoinInvalidCategory) ||
		errors.Is(err, services.ErrCoinInvalidTheme) || errors.Is(err, services.ErrCoinInvalidEra) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Could not move the coins", err)
		return
	}
	c.JSON(http.StatusOK, CoinPropertyMoveResponse{Moved: moved})
}
