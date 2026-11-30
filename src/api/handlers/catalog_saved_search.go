package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/gin-gonic/gin"
)

// maxCatalogSavedSearches is how many catalogue searches a user can keep.
const maxCatalogSavedSearches = 100

// CatalogSavedSearchHandler keeps the user's saved searches of the Numista catalogue.
type CatalogSavedSearchHandler struct {
	repo *repository.CatalogSavedSearchRepository
	now  func() time.Time
}

// NewCatalogSavedSearchHandler creates a new CatalogSavedSearchHandler.
func NewCatalogSavedSearchHandler(repo *repository.CatalogSavedSearchRepository) *CatalogSavedSearchHandler {
	return &CatalogSavedSearchHandler{repo: repo, now: time.Now}
}

// CatalogSavedSearchRequest is a catalogue search to save.
type CatalogSavedSearchRequest struct {
	Category   string `json:"category" enums:"coin,banknote"`
	IssuerCode string `json:"issuerCode"`
	IssuerName string `json:"issuerName"`
	Query      string `json:"query"`
	YearFrom   *int   `json:"yearFrom"`
	YearTo     *int   `json:"yearTo"`
	Souvenir   bool   `json:"souvenir"`
}

// CatalogSavedSearchesResponse lists the user's saved catalogue searches.
type CatalogSavedSearchesResponse struct {
	Searches []models.CatalogSavedSearch `json:"searches"`
}

func catalogSearchCategory(value string) (string, bool) {
	switch strings.TrimSpace(value) {
	case "", models.CoinKindCoin:
		return models.CoinKindCoin, true
	case models.CoinKindBanknote:
		return models.CoinKindBanknote, true
	}
	return "", false
}

// List returns the user's saved catalogue searches of coins or of banknotes.
//
//	@Summary		List saved catalogue searches
//	@Description	Returns the Numista catalogue searches the user saved, of coins or of banknotes, the latest first.
//	@Tags			Numista
//	@Produce		json
//	@Param			category	query		string	false	"Coins or banknotes"	Enums(coin, banknote)	default(coin)
//	@Success		200			{object}	CatalogSavedSearchesResponse
//	@Failure		400			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/numista/catalog/saved-searches [get]
func (h *CatalogSavedSearchHandler) List(c *gin.Context) {
	category, ok := catalogSearchCategory(c.Query("category"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category must be 'coin' or 'banknote'"})
		return
	}
	searches, err := h.repo.List(c.GetUint("userId"), category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list saved searches"})
		return
	}
	c.JSON(http.StatusOK, CatalogSavedSearchesResponse{Searches: searches})
}

// Create saves a catalogue search; the same search saved before is returned as it is.
//
//	@Summary		Save a catalogue search
//	@Description	Saves a Numista catalogue search (country, words, years; the 0 euro notes for banknotes) to run again. A search the user saved already is returned with 200 instead of being saved twice; a user keeps up to 100.
//	@Tags			Numista
//	@Accept			json
//	@Produce		json
//	@Param			search	body		CatalogSavedSearchRequest	true	"The search"
//	@Success		200		{object}	models.CatalogSavedSearch	"Saved before"
//	@Success		201		{object}	models.CatalogSavedSearch
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/numista/catalog/saved-searches [post]
func (h *CatalogSavedSearchHandler) Create(c *gin.Context) {
	var request CatalogSavedSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid search"})
		return
	}
	category, ok := catalogSearchCategory(request.Category)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category must be 'coin' or 'banknote'"})
		return
	}
	search := models.CatalogSavedSearch{
		UserID:     c.GetUint("userId"),
		Category:   category,
		IssuerCode: strings.TrimSpace(request.IssuerCode),
		IssuerName: strings.TrimSpace(request.IssuerName),
		Query:      strings.Join(strings.Fields(request.Query), " "),
		YearFrom:   request.YearFrom,
		YearTo:     request.YearTo,
		Souvenir:   request.Souvenir && category == models.CoinKindBanknote,
		CreatedAt:  h.now(),
	}
	if search.IssuerCode == "" {
		search.IssuerName = ""
	}
	if message := invalidSavedSearch(search); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}
	same, err := h.repo.Same(search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the search"})
		return
	}
	if same != nil {
		c.JSON(http.StatusOK, same)
		return
	}
	count, err := h.repo.SavedTotal(search.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the search"})
		return
	}
	if count >= maxCatalogSavedSearches {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Too many saved searches; delete some first"})
		return
	}
	if err := h.repo.Create(&search); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save the search"})
		return
	}
	c.JSON(http.StatusCreated, search)
}

// invalidSavedSearch says what is wrong with a search to save, or "".
func invalidSavedSearch(search models.CatalogSavedSearch) string {
	switch {
	case search.IssuerCode == "" && search.Query == "" && !search.Souvenir:
		return "A search needs a country or words"
	case utf8.RuneCountInString(search.IssuerCode) > 120 || utf8.RuneCountInString(search.IssuerName) > 200 || utf8.RuneCountInString(search.Query) > 200:
		return "The search is too long"
	case !validSearchYear(search.YearFrom) || !validSearchYear(search.YearTo):
		return "Years must be between -5000 and 3000, and not 0"
	case search.YearFrom != nil && search.YearTo != nil && *search.YearFrom > *search.YearTo:
		return "The first year must not be after the last"
	}
	return ""
}

func validSearchYear(year *int) bool {
	return year == nil || (*year != 0 && *year >= -5000 && *year <= 3000)
}

// Delete forgets one of the user's saved catalogue searches.
//
//	@Summary		Delete a saved catalogue search
//	@Tags			Numista
//	@Param			id	path	int	true	"Saved search ID"
//	@Success		204
//	@Failure		400	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/numista/catalog/saved-searches/{id} [delete]
func (h *CatalogSavedSearchHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid search ID"})
		return
	}
	deleted, err := h.repo.Delete(c.GetUint("userId"), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete the search"})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "Search not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
