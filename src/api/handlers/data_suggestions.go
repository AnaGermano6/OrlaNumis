package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// DataSuggestionHandler helps fill what the collection's items lack, in
// Saúde › Completar dados: face values, countries, materials and places on
// the map of mints from the cached Numista types, the items to give a grade
// or photos to, and values from Numista's prices.
type DataSuggestionHandler struct {
	svc    *services.DataSuggestionService
	values *services.ValueSuggestionService
	logger *services.Logger
}

// NewDataSuggestionHandler creates the handler; logger may be nil.
func NewDataSuggestionHandler(svc *services.DataSuggestionService, values *services.ValueSuggestionService, logger *services.Logger) *DataSuggestionHandler {
	return &DataSuggestionHandler{svc: svc, values: values, logger: logger}
}

// PhotoSuggestionsResponse lists the items to add photos to.
type PhotoSuggestionsResponse struct {
	Items []services.PhotoSuggestion `json:"items"`
}

// ValueSuggestionsRequest names the items to ask Numista about, or to give
// Numista's price; with undoKey (the same for every request of one change),
// an application can be undone (POST /coins/value-suggestions/undo).
type ValueSuggestionsRequest struct {
	CoinIDs []uint `json:"coinIds" binding:"required,min=1,max=200"`
	UndoKey string `json:"undoKey,omitempty" binding:"max=64" example:"k1"`
}

// ValueUndoResponse tells how many items got their values back.
type ValueUndoResponse struct {
	Restored int `json:"restored" example:"8"`
}

func (h *DataSuggestionHandler) fail(c *gin.Context, what string, err error) {
	if h.logger != nil {
		h.logger.Error("coins", "%s failed: %v", what, err)
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": what + " failed"})
}

// Suggestions proposes what the collection's items lack.
//
//	@Summary		Suggest missing data
//	@Description	Proposes, for the collection items (coins and banknotes, not the wishlist) that lack field, what the app keeps of their Numista type says (no Numista request is made): its face value (denomination), its issuer (country), a coin's material from its composition (material), or, for a coin whose mint names no place on the map of mints, the place its type tells for sure, as GET /coins/mint-suggestions does (mintLocation; value is the mint written as the collection writes it, written the mint the coin has). For grade it lists every item without one, with no value: the user picks it. unresolved counts the items lacking field with no proposal. Nothing is saved: apply them with the denomination, country, material, mint or grade bulk actions.
//	@Tags			Coins
//	@Produce		json
//	@Param			field	query		string	true	"What to propose"	Enums(denomination, country, material, mintLocation, grade)
//	@Security		BearerAuth
//	@Success		200	{object}	services.DataSuggestions
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/data-suggestions [get]
func (h *DataSuggestionHandler) Suggestions(c *gin.Context) {
	result, err := h.svc.Suggestions(c.GetUint("userId"), c.Query("field"))
	if errors.Is(err, services.ErrUnknownDataField) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		h.fail(c, "Data suggestions", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Photos lists the items to add photos to.
//
//	@Summary		List items lacking photos
//	@Description	Lists the collection items (coins and banknotes, not the wishlist) with no photo (kind none) or one only (oneSide), by country and name, with the sides they have a photo of and whether they have a Numista type. Add photos with POST /coins/{id}/complete-photos.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	true	"Which items"	Enums(none, oneSide)
//	@Security		BearerAuth
//	@Success		200	{object}	PhotoSuggestionsResponse
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/photo-suggestions [get]
func (h *DataSuggestionHandler) Photos(c *gin.Context) {
	items, err := h.svc.Photos(c.GetUint("userId"), c.Query("kind"))
	if errors.Is(err, services.ErrUnknownPhotoKind) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		h.fail(c, "Photo suggestions", err)
		return
	}
	c.JSON(http.StatusOK, PhotoSuggestionsResponse{Items: items})
}

// Coherence lists what does not agree in the collection's items.
//
//	@Summary		Check the collection's coherence
//	@Description	Lists the collection items (coins and banknotes, not the wishlist) in which something surely does not agree, by country and name, each with what: a year after next year (futureYear); a euro item dated before 1999 (euroBefore1999); bought more than a year before its year (boughtBeforeMade) or on a day still to come (boughtInFuture); a name whose year or face value, right at its start, is not the item's (nameYear, nameValue); a year outside its Numista type's issues as the app keeps them (typeYears: a type with an undated issue or dated in another calendar is not checked, nor a year after its last issue the app keeps that Numista may not list yet); another item of its Numista type with another face value or country (sameTypeValue, sameTypeCountry, with that item). found is what the item says, expected the other side. checked counts the items checked. No Numista request is made and nothing is changed: each item is corrected on its own page.
//	@Tags			Coins
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	services.CoherenceChecks
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/coherence-checks [get]
func (h *DataSuggestionHandler) Coherence(c *gin.Context) {
	result, err := h.svc.Coherence(c.GetUint("userId"), time.Now())
	if err != nil {
		h.fail(c, "Coherence checks", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Values proposes the collection's values from Numista's prices.
//
//	@Summary		Suggest values
//	@Description	Lists the collection items with no value (kind missing) or one last set more than 180 days ago (stale) that have a Numista type and a grade Numista prices, each with Numista's price for its grade in the collection's currency when the app keeps a recent one (status price; noPrice when Numista has none for its grade; unknown when Numista must be asked, see POST /coins/value-suggestions/fetch). No Numista request is made. withoutGrade and unlinked count the items left out; quotaPaused tells that no price is asked for until next month.
//	@Tags			Coins
//	@Produce		json
//	@Param			kind	query		string	true	"Which items"	Enums(missing, stale)
//	@Security		BearerAuth
//	@Success		200	{object}	services.ValueSuggestions
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/value-suggestions [get]
func (h *DataSuggestionHandler) Values(c *gin.Context) {
	result, err := h.values.Suggestions(c.GetUint("userId"), c.Query("kind"))
	if errors.Is(err, services.ErrUnknownValueKind) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		h.fail(c, "Value suggestions", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// FetchValues asks Numista the prices of some items.
//
//	@Summary		Ask Numista for prices
//	@Description	Asks Numista the prices of up to 10 of the given collection items whose recent prices the app does not keep (up to two Numista requests each: the type's issues and the issue's prices), so GET /coins/value-suggestions can propose them; call it again for the rest. It stops when this month's requests are nearly spent (status quota_limited), as the daily update of values does, or when Numista cannot be asked (unconfigured, unauthorized, unavailable).
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			body	body		ValueSuggestionsRequest	true	"The items"
//	@Security		BearerAuth
//	@Success		200	{object}	services.ValueFetchResult
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/value-suggestions/fetch [post]
func (h *DataSuggestionHandler) FetchValues(c *gin.Context) {
	var req ValueSuggestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "coinIds must list 1 to 200 items"})
		return
	}
	result, err := h.values.Fetch(c.Request.Context(), c.GetUint("userId"), req.CoinIDs)
	if err != nil {
		h.fail(c, "Asking Numista for prices", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// ApplyValues gives items Numista's price for their grade.
//
//	@Summary		Apply Numista's prices
//	@Description	Makes Numista's price for their grade, as the app keeps it, the current value of the given collection items: a new value goes to the item's value history (the one it replaces is kept there); the same value is marked recent (confirmed). Items with no price kept are skipped. The daily update of values does not check them again for 30 days. With undoKey, undoable tells whether POST /coins/value-suggestions/undo can put the values back.
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			body	body		ValueSuggestionsRequest	true	"The items"
//	@Security		BearerAuth
//	@Success		200	{object}	services.ValueApplyResult
//	@Failure		400	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/value-suggestions/apply [post]
func (h *DataSuggestionHandler) ApplyValues(c *gin.Context) {
	var req ValueSuggestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "coinIds must list 1 to 200 items"})
		return
	}
	result, err := h.values.Apply(c.GetUint("userId"), req.CoinIDs, req.UndoKey)
	if err != nil {
		h.fail(c, "Applying Numista's prices", err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// UndoValues puts back the values the last application of prices replaced.
//
//	@Summary		Undo applied prices
//	@Description	Puts back what the user's last POST /coins/value-suggestions/apply of undoKey replaced: each item's value and its date, its value history (the entries it added are taken away) and the daily update's last check of it. Only the last application can be undone, once, within 10 minutes; kept in memory, a restart forgets it (410).
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			body	body		BulkUndoRequest	true	"The application's undo key"
//	@Security		BearerAuth
//	@Success		200	{object}	ValueUndoResponse
//	@Failure		400	{object}	ErrorResponse
//	@Failure		410	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/coins/value-suggestions/undo [post]
func (h *DataSuggestionHandler) UndoValues(c *gin.Context) {
	var req BulkUndoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "undoKey is required"})
		return
	}
	restored, err := h.values.UndoApply(c.GetUint("userId"), req.UndoKey)
	switch {
	case errors.Is(err, services.ErrNothingToUndo):
		c.JSON(http.StatusGone, gin.H{"error": "Nothing to undo: the change is no longer the last one, or is too old"})
	case err != nil:
		h.fail(c, "Undoing the prices", err)
	default:
		c.JSON(http.StatusOK, ValueUndoResponse{Restored: restored})
	}
}
