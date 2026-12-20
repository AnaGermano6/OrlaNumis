package handlers

import (
	"errors"
	"net/http"

	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// BulkActionRequest is the request body for bulk coin actions.
type BulkActionRequest struct {
	CoinIDs []uint `json:"coinIds" binding:"required"`
	Action  string `json:"action" binding:"required"`
	SetID   *uint  `json:"setId"`
	// Value is the grade, theme, rarity, presentation, monetary system, mint,
	// face value, country or material of those actions ("" takes it away),
	// and "true" or "false" for the trade action.
	Value *string `json:"value"`
	// UndoKey, on the set and value actions, keeps what the change replaces
	// so POST /coins/bulk/undo can put it back; the requests of one change
	// (more than 200 coins, or several values at once) carry the same key.
	UndoKey string `json:"undoKey"`
}

// BulkUndoRequest names the bulk change to undo.
type BulkUndoRequest struct {
	UndoKey string `json:"undoKey" binding:"required"`
}

// BulkHandler handles bulk operations on coins.
type BulkHandler struct {
	coinRepo    *repository.CoinRepository
	setRepo     *repository.SetRepository
	coinService *services.CoinService
	undo        *services.BulkUndoService
}

// WithUndo lets the set and value actions be undone.
func (h *BulkHandler) WithUndo(undo *services.BulkUndoService) *BulkHandler {
	h.undo = undo
	return h
}

// tracked runs change, keeping what it replaces under the request's undo
// key when there is one.
func (h *BulkHandler) tracked(userID uint, req BulkActionRequest, field string, setID uint, change func() (int64, error)) (int64, bool, error) {
	if h.undo == nil || req.UndoKey == "" {
		affected, err := change()
		return affected, false, err
	}
	return h.undo.Track(userID, req.UndoKey, field, setID, req.CoinIDs, change)
}

func (h *BulkHandler) WithCoinService(coinService *services.CoinService) *BulkHandler {
	h.coinService = coinService
	return h
}

// NewBulkHandler creates a new BulkHandler.
func NewBulkHandler(coinRepo *repository.CoinRepository, setRepo *repository.SetRepository) *BulkHandler {
	return &BulkHandler{coinRepo: coinRepo, setRepo: setRepo}
}

// BulkAction performs a bulk operation on the selected coins.
//
//	@Summary		Bulk coin action
//	@Description	Performs a bulk action on selected coins: set (add them to a set), delete, export, grade (give them one grade: UNC, AU, XF, VF, F, VG, G, BNC, PRF or P, "" for none), theme (one of Admin › Propriedades' themes, "" for none), rarity (common, uncommon, scarce, rare, very_rare or extremely_rare, "" for none), presentation (loose, coincard, capsule, flip, proof_set, blister or slab, "" for none), monetarySystem (as a coin stores it, "Escudo (1911-2001)", at most 120 characters; "" for none), mint (as a coin stores it, "Imprensa Nacional - Casa da Moeda", at most 200 characters, each coin linked to the mint location it names; "" for none), denomination (the face value, "2 Euro", at most 200 characters; "" for none), country (at most 120 characters; "" for none), material ("Copper-nickel", at most 20 characters; "" for none) or trade ("true" offers the collection's ones to trade, all their copies on the trade list; "false" stops offering them). With an undoKey, the set and value actions answer undoable: true when the change can be undone with POST /coins/bulk/undo (for 10 minutes, while it is the user's last bulk change).
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			body	body		BulkActionRequest	true	"Bulk action request"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/bulk [post]
func (h *BulkHandler) BulkAction(c *gin.Context) {
	userID := c.GetUint("userId")

	var req BulkActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "coinIds and action are required"})
		return
	}

	if len(req.CoinIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No coins selected"})
		return
	}
	if len(req.CoinIDs) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Maximum 200 coins per bulk operation"})
		return
	}

	switch req.Action {
	case "delete":
		var affected int64
		var err error
		if h.coinService != nil {
			affected, err = h.coinService.BulkDeleteCoins(req.CoinIDs, userID)
		} else {
			affected, err = h.coinRepo.BulkDelete(req.CoinIDs, userID)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete coins"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Coins deleted", "affected": affected})

	case "set":
		if req.SetID == nil || *req.SetID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "setId is required for set action"})
			return
		}
		setID := *req.SetID
		affected, undoable, err := h.tracked(userID, req, "set", setID, func() (int64, error) {
			return h.setRepo.BulkAddCoinsToSet(req.CoinIDs, setID, userID)
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Set applied", "affected": affected, "undoable": undoable})

	case "export":
		coins, err := h.coinRepo.GetByIDs(req.CoinIDs, userID)
		if err != nil || len(coins) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "No matching coins found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"coins": coins, "total": len(coins)})

	case "grade", "theme", "rarity", "presentation", "monetarySystem", "mint", "denomination", "country", "material", "trade":
		if req.Value == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "value is required for the " + req.Action + " action"})
			return
		}
		if h.coinService == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Bulk edits are not available"})
			return
		}
		var update func([]uint, uint, string) (int64, error)
		field := req.Action
		switch req.Action {
		case "grade":
			update = h.coinService.BulkSetGrade
		case "theme":
			update = h.coinService.BulkSetTheme
		case "rarity":
			update = h.coinService.BulkSetRarity
		case "presentation":
			update = h.coinService.BulkSetPresentation
		case "monetarySystem":
			update, field = h.coinService.BulkSetMonetarySystem, "monetary_system"
		case "mint":
			update = h.coinService.BulkSetMint
		case "denomination":
			update = h.coinService.BulkSetDenomination
		case "country":
			update = h.coinService.BulkSetCountry
		case "material":
			update = h.coinService.BulkSetMaterial
		default:
			field = "for_trade"
			if *req.Value != "true" && *req.Value != "false" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "value must be true or false for the trade action"})
				return
			}
			update = func(ids []uint, user uint, value string) (int64, error) {
				return h.coinService.BulkSetForTrade(ids, user, value == "true")
			}
		}
		affected, undoable, err := h.tracked(userID, req, field, 0, func() (int64, error) {
			return update(req.CoinIDs, userID, *req.Value)
		})
		switch {
		case errors.Is(err, services.ErrCoinInvalidGrade), errors.Is(err, services.ErrCoinInvalidTheme),
			errors.Is(err, services.ErrCoinInvalidRarity), errors.Is(err, services.ErrCoinInvalidPresentation),
			errors.Is(err, services.ErrCoinInvalidMonetarySystem), errors.Is(err, services.ErrCoinInvalidMint),
			errors.Is(err, services.ErrCoinInvalidDenomination), errors.Is(err, services.ErrCoinInvalidCountry),
			errors.Is(err, services.ErrCoinInvalidMaterial):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case err != nil:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update coins"})
		default:
			c.JSON(http.StatusOK, gin.H{"message": "Coins updated", "affected": affected, "undoable": undoable})
		}

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action. Must be: set, delete, export, grade, theme, rarity, presentation, monetarySystem, mint, denomination, country, material or trade"})
	}
}

// UndoBulkAction puts back what the user's last bulk change replaced.
//
//	@Summary		Undo a bulk change
//	@Description	Puts back what the user's last bulk change (a set or value action sent with this undoKey) replaced: the coins' grades, themes, rarities, presentations, monetary systems, mints, face values, countries, materials or trade-list places, or takes them out of the set they were added to. Only the last change, within 10 minutes, once; 410 when it is no longer there.
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			body	body		BulkUndoRequest	true	"The change's undo key"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		400		{object}	ErrorResponse
//	@Failure		410		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/bulk/undo [post]
func (h *BulkHandler) UndoBulkAction(c *gin.Context) {
	var req BulkUndoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "undoKey is required"})
		return
	}
	if h.undo == nil {
		c.JSON(http.StatusGone, gin.H{"error": "Nothing to undo"})
		return
	}
	affected, err := h.undo.Undo(c.GetUint("userId"), req.UndoKey)
	switch {
	case errors.Is(err, services.ErrNothingToUndo):
		c.JSON(http.StatusGone, gin.H{"error": "Nothing to undo: the change is no longer the last one, or is too old"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to undo the change"})
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Change undone", "affected": affected})
	}
}
