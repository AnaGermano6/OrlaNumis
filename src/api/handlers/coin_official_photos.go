package handlers

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// OfficialPhotoHandler gives a coin being added its official images, so they
// need not be picked by hand: the European Central Bank's images of a euro
// coin's national side (obverse) and common side (reverse), or the photos a
// national mint (Portugal's INCM, the Monnaie de Paris, the Münze
// Österreich) has of a collector coin.
type OfficialPhotoHandler struct {
	coins  *repository.CoinRepository
	images *ImageHandler
	photos *services.CoinPhotoSearchService
	logger *services.Logger
	// One coin at a time, so the same image is never added twice.
	mu sync.Mutex
	// The ECB's images of the euro coins' sides, the same for many coins,
	// downloaded once instead of once per coin.
	commonSides map[string]officialPhotoFile
	// catalog gives a coin's Numista type photos, for the sides no official
	// source has (see Complete); nil leaves them out.
	catalog *services.NumistaCatalogService
}

// WithCatalog lets Complete add the Numista catalogue's photos.
func (h *OfficialPhotoHandler) WithCatalog(catalog *services.NumistaCatalogService) *OfficialPhotoHandler {
	h.catalog = catalog
	return h
}

// officialSharedImages is where the ECB keeps the sides every coin of a
// denomination (and country) shares; at most officialSharedLimit are kept.
const (
	officialSharedImages = "https://www.ecb.europa.eu/euro/coins/common/shared/img/"
	officialSharedLimit  = 256
)

type officialPhotoFile struct {
	data []byte
	ext  string
}

// NewOfficialPhotoHandler creates the handler.
func NewOfficialPhotoHandler(coins *repository.CoinRepository, images *ImageHandler, photos *services.CoinPhotoSearchService, logger *services.Logger) *OfficialPhotoHandler {
	return &OfficialPhotoHandler{coins: coins, images: images, photos: photos, logger: logger}
}

// OfficialPhotosRequest names the sides to fill.
type OfficialPhotosRequest struct {
	Sides []string `json:"sides" binding:"required,min=1,max=2,dive,oneof=obverse reverse" example:"obverse,reverse"`
}

// OfficialPhotosResponse lists the images added.
type OfficialPhotosResponse struct {
	Images []models.CoinImage `json:"images"`
}

// Add gives a coin the official images of the sides asked for.
//
//	@Summary		Add a coin's official images
//	@Description	Adds a coin's official images to the sides asked for that have no image yet: the European Central Bank's images of a euro coin's national side (obverse) and common side (reverse), or, for a Portuguese, French or Austrian collector coin, the photos of its mint (INCM, Monnaie de Paris, Münze Österreich). Their credit is appended to the coin's notes. A coin neither has an image of (older collector coins, other currencies) gets none.
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Coin ID"
//	@Param			body	body		OfficialPhotosRequest	true	"Sides to fill"
//	@Success		200		{object}	OfficialPhotosResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/{id}/official-photos [post]
func (h *OfficialPhotoHandler) Add(c *gin.Context) {
	userID := c.GetUint("userId")
	coinID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coin ID"})
		return
	}
	var req OfficialPhotosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sides must list obverse and/or reverse"})
		return
	}
	sides := make([]models.ImageType, 0, len(req.Sides))
	for _, side := range req.Sides {
		sides = append(sides, models.ImageType(side))
	}
	images, found := h.Attach(c.Request.Context(), uint(coinID), userID, sides)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coin not found"})
		return
	}
	c.JSON(http.StatusOK, OfficialPhotosResponse{Images: images})
}

// Attach adds the coin's official images for the given sides it has no image
// of and returns them; found is false when the user has no such coin.
func (h *OfficialPhotoHandler) Attach(ctx context.Context, coinID, userID uint, sides []models.ImageType) (added []models.CoinImage, found bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	coin, err := h.coins.FindByID(coinID, userID)
	if err != nil {
		return nil, false
	}
	added = []models.CoinImage{}
	if coin.Year == nil {
		return added, true
	}
	obverse, reverse := h.photos.OfficialPhotos(ctx, services.CoinPhotoQueryFor(coin))
	var credits []string
	for _, side := range []models.ImageType{models.ImageTypeObverse, models.ImageTypeReverse} {
		photo := obverse
		if side == models.ImageTypeReverse {
			photo = reverse
		}
		if photo == nil || !containsSide(sides, side) || hasImageOf(coin.Images, side) {
			continue
		}
		// The obverse leads; the reverse only when the coin has nothing else.
		primary := len(coin.Images) == 0 && len(added) == 0
		if image := h.save(ctx, coin, photo.ImageURL, side, primary); image != nil {
			added = append(added, *image)
			credits = append(credits, officialPhotoCredit(photo.Author, photo.PageURL))
		}
	}
	h.recordCredits(coin, credits)
	return added, true
}

func containsSide(sides []models.ImageType, side models.ImageType) bool {
	for _, wanted := range sides {
		if wanted == side {
			return true
		}
	}
	return false
}

func hasImageOf(images []models.CoinImage, side models.ImageType) bool {
	for _, image := range images {
		if image.ImageType == side {
			return true
		}
	}
	return false
}

func officialPhotoCredit(author, page string) string {
	credit := "© " + author
	if page != "" {
		credit += " – " + page
	}
	return credit
}

// recordCredits appends the photos' credits to the coin's notes, once each.
func (h *OfficialPhotoHandler) recordCredits(coin *models.Coin, credits []string) {
	if len(credits) == 0 {
		return
	}
	notes := strings.TrimRight(coin.Notes, "\n")
	for _, credit := range credits {
		if strings.Contains(notes, credit) {
			continue
		}
		if notes != "" {
			notes += "\n"
		}
		notes += credit
	}
	if len(notes) <= maxCoinNotesLength {
		if err := h.images.repo.UpdateCoinNotes(coin.ID, notes); err != nil {
			h.logger.Warn("images", "Could not record photo credit for coin %d: %v", coin.ID, err)
		}
	}
}

// save downloads an image and stores it as one side of the coin.
func (h *OfficialPhotoHandler) save(ctx context.Context, coin *models.Coin, rawURL string, side models.ImageType, primary bool) *models.CoinImage {
	source, ok := importablePhotoURL(rawURL)
	if !ok {
		return nil
	}
	file, cached := h.commonSides[source.String()]
	if !cached {
		data, ext, _, err := h.images.downloadPhoto(ctx, source)
		if err != nil {
			h.logger.Warn("images", "Official photo for coin %d from %s failed: %v", coin.ID, source.Host, err)
			return nil
		}
		file = officialPhotoFile{data: data, ext: ext}
		if strings.HasPrefix(source.String(), officialSharedImages) && len(h.commonSides) < officialSharedLimit {
			if h.commonSides == nil {
				h.commonSides = map[string]officialPhotoFile{}
			}
			h.commonSides[source.String()] = file
		}
	}
	image, err := h.images.svc.UploadImage(coin.ID, coin.UserID, file.data, file.ext, string(side), primary)
	if err != nil {
		h.logger.Error("images", "Saving official photo for coin %d failed: %v", coin.ID, err)
		return nil
	}
	h.logger.Info("images", "Added the official %s image to coin %d", side, coin.ID)
	return image
}

// Where Complete found a photo.
const (
	photoSourceOfficial = "official"
	photoSourceNumista  = "numista"
	photoSourceCommons  = "commons"
)

// CompletePhotosRequest tells whether to take the Numista catalogue's photos
// too, and whether to add the photos or only show them.
type CompletePhotosRequest struct {
	// Numista also adds the Numista catalogue's photos of the coin's type
	// for the sides no official source has.
	Numista bool `json:"numista" example:"true"`
	// Preview lists the photos that would be added (candidates), adding
	// none: each can then be added with POST /coins/{id}/images/import.
	Preview bool `json:"preview" example:"false"`
	// Commons, with preview, also lists Wikimedia Commons photos for the
	// sides still without one: of the item's country, face value and year,
	// to be chosen one by one. Country is the item's country in English, as
	// Commons names its categories ("Germany"); without it, the item's own.
	Commons bool   `json:"commons" example:"true"`
	Country string `json:"country,omitempty" example:"Germany"`
}

// PhotoCandidate is a photo Complete would add to one side of a coin.
type PhotoCandidate struct {
	// Side is the side the photo shows; "" for a Commons photo whose title
	// names none (or both): its side is the user's to choose.
	Side string `json:"side" enums:"obverse,reverse," example:"obverse"`
	// Source is official, numista or commons; Origin who has the photo, as
	// GET /coin-photos/search names it (ecb, incm, mdp, moe, cfn, numista,
	// wikimedia).
	Source    string `json:"source" enums:"official,numista,commons" example:"official"`
	Origin    string `json:"origin" example:"ecb"`
	ImageURL  string `json:"imageUrl" example:"https://www.ecb.europa.eu/euro/coins/comm/html/img/pt2021.jpg"`
	Thumbnail string `json:"thumbnail,omitempty"`
	// Credit is the line to keep in the coin's notes (the import's credit).
	Credit string `json:"credit" example:"© European Central Bank – https://www.ecb.europa.eu/euro/coins/comm/html/index.en.html"`
	// Title is a Commons photo's file name, to tell what it shows.
	Title string `json:"title,omitempty" example:"50 Pfennig 1950 J obverse"`
}

// CompletePhotosResponse lists the images added and where each came from,
// or, for a preview, the photos that would be added.
type CompletePhotosResponse struct {
	Images []models.CoinImage `json:"images"`
	// Sources are where each image came from: official or numista.
	Sources []string `json:"sources" example:"official,numista"`
	// Refused tells that the Numista catalogue did not give its photos (e.g.
	// bot protection): they cannot be added from here.
	Refused    bool             `json:"refused"`
	Candidates []PhotoCandidate `json:"candidates"`
}

// Complete gives a coin photos of the sides it has none of.
//
//	@Summary		Complete a coin's photos
//	@Description	Adds photos of the sides (obverse, reverse) a collection item has none of: the official ones first (the ECB's images of euro coins, a national mint's photos of its collector coins, as POST /coins/{id}/official-photos does), then, with numista, the Numista catalogue's photos of the item's Numista type, each credited in the item's notes (author, licence, Numista page). The type's details come from what the app keeps when it can (else one Numista request). refused tells that the Numista catalogue did not give its photos. With preview, nothing is added: candidates lists the photos that would be, with their credit, to add the ones chosen with POST /coins/{id}/images/import; with commons too, up to 4 Wikimedia Commons photos of the item's country, face value and year for the sides still without one (side "" when the file's title names none), to be chosen one by one.
//	@Tags			Coins
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Coin ID"
//	@Param			body	body		CompletePhotosRequest	true	"Whether to take Numista's photos too"
//	@Success		200		{object}	CompletePhotosResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Security		BearerAuth
//	@Router			/coins/{id}/complete-photos [post]
func (h *OfficialPhotoHandler) Complete(c *gin.Context) {
	userID := c.GetUint("userId")
	coinID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coin ID"})
		return
	}
	var req CompletePhotosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}
	if req.Preview {
		candidates, found := h.candidates(c.Request.Context(), uint(coinID), userID, req)
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Coin not found"})
			return
		}
		c.JSON(http.StatusOK, CompletePhotosResponse{Images: []models.CoinImage{}, Sources: []string{}, Candidates: candidates})
		return
	}
	sides := []models.ImageType{models.ImageTypeObverse, models.ImageTypeReverse}
	official, found := h.Attach(c.Request.Context(), uint(coinID), userID, sides)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coin not found"})
		return
	}
	response := CompletePhotosResponse{Images: official, Sources: []string{}, Candidates: []PhotoCandidate{}}
	for range official {
		response.Sources = append(response.Sources, photoSourceOfficial)
	}
	if req.Numista {
		added, refused := h.attachNumista(c.Request.Context(), uint(coinID), userID)
		response.Images = append(response.Images, added...)
		for range added {
			response.Sources = append(response.Sources, photoSourceNumista)
		}
		response.Refused = refused
	}
	c.JSON(http.StatusOK, response)
}

// candidates are the photos Complete would add to the sides the coin has no
// image of: the official ones, then, with numista, the Numista catalogue's
// for the sides still without one, then, with commons, Wikimedia Commons
// photos for those still without one. found is false when the user has no
// such coin.
func (h *OfficialPhotoHandler) candidates(ctx context.Context, coinID, userID uint, req CompletePhotosRequest) (candidates []PhotoCandidate, found bool) {
	numista := req.Numista
	coin, err := h.coins.FindByID(coinID, userID)
	if err != nil {
		return nil, false
	}
	candidates = []PhotoCandidate{}
	covered := map[models.ImageType]bool{}
	for _, side := range []models.ImageType{models.ImageTypeObverse, models.ImageTypeReverse} {
		covered[side] = hasImageOf(coin.Images, side)
	}
	if coin.Year != nil {
		obverse, reverse := h.photos.OfficialPhotos(ctx, services.CoinPhotoQueryFor(coin))
		for side, photo := range map[models.ImageType]*models.CoinPhotoCandidate{models.ImageTypeObverse: obverse, models.ImageTypeReverse: reverse} {
			if photo == nil || covered[side] {
				continue
			}
			if _, ok := importablePhotoURL(photo.ImageURL); !ok {
				continue
			}
			covered[side] = true
			candidates = append(candidates, PhotoCandidate{
				Side: string(side), Source: photoSourceOfficial, Origin: photo.Source,
				ImageURL: photo.ImageURL, Thumbnail: photo.Thumbnail, Credit: officialPhotoCredit(photo.Author, photo.PageURL),
			})
		}
	}
	typeID := services.NumistaTypeIDForCoin(coin)
	if numista && h.catalog != nil && typeID > 0 && (!covered[models.ImageTypeObverse] || !covered[models.ImageTypeReverse]) {
		pageURL, _ := models.CanonicalNumistaURL(typeID)
		photos := h.catalog.Photos(ctx, typeID, "pt")
		for _, side := range []models.ImageType{models.ImageTypeObverse, models.ImageTypeReverse} {
			photo, ok := numistaPhotoOf(photos, side)
			if covered[side] || !ok {
				continue
			}
			if source, ok := importablePhotoURL(photo.Picture); !ok || source.Hostname() != "en.numista.com" {
				continue
			}
			candidates = append(candidates, PhotoCandidate{
				Side: string(side), Source: photoSourceNumista, Origin: "numista",
				ImageURL: photo.Picture, Thumbnail: photo.Thumbnail, Credit: numistaPhotoCredit(photo, pageURL),
			})
		}
	}
	if req.Commons && h.photos != nil && (!covered[models.ImageTypeObverse] || !covered[models.ImageTypeReverse]) {
		query := services.CoinPhotoQueryFor(coin)
		if country := strings.TrimSpace(req.Country); country != "" {
			query.Country = country
		}
		query.Banknote = coin.Kind == models.CoinKindBanknote
		for _, photo := range h.photos.CommonsPhotos(ctx, query) {
			// A photo of a side the coin has, or the official or Numista one: left out.
			if (photo.Side != "" && covered[models.ImageType(photo.Side)]) || !importableCommons(photo.ImageURL) {
				continue
			}
			candidates = append(candidates, PhotoCandidate{
				Side: photo.Side, Source: photoSourceCommons, Origin: photo.Source,
				ImageURL: photo.ImageURL, Thumbnail: photo.Thumbnail, Title: photo.Title,
				Credit: commonsPhotoCredit(photo),
			})
		}
	}
	// The official and Numista photos, then Commons'; the obverse first.
	sort.SliceStable(candidates, func(a, b int) bool {
		commonsA, commonsB := candidates[a].Source == photoSourceCommons, candidates[b].Source == photoSourceCommons
		if commonsA != commonsB {
			return commonsB
		}
		return candidates[a].Side == string(models.ImageTypeObverse) && candidates[b].Side != string(models.ImageTypeObverse)
	})
	return candidates, true
}

// attachNumista adds the Numista catalogue's photos of the coin's type for
// the sides it has no image of; refused is true when Numista did not give
// them.
func (h *OfficialPhotoHandler) attachNumista(ctx context.Context, coinID, userID uint) (added []models.CoinImage, refused bool) {
	added = []models.CoinImage{}
	if h.catalog == nil {
		return added, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	coin, err := h.coins.FindByID(coinID, userID)
	if err != nil {
		return added, false
	}
	typeID := services.NumistaTypeIDForCoin(coin)
	if typeID == 0 {
		return added, false
	}
	pageURL, _ := models.CanonicalNumistaURL(typeID)
	photos := h.catalog.Photos(ctx, typeID, "pt")
	var credits []string
	for _, side := range []models.ImageType{models.ImageTypeObverse, models.ImageTypeReverse} {
		if hasImageOf(coin.Images, side) {
			continue
		}
		photo, ok := numistaPhotoOf(photos, side)
		if !ok {
			continue
		}
		source, ok := importablePhotoURL(photo.Picture)
		if !ok || source.Hostname() != "en.numista.com" {
			continue
		}
		data, ext, status, err := h.images.downloadPhoto(ctx, source)
		if err != nil {
			h.logger.Warn("images", "Numista photo for coin %d failed: %v", coin.ID, err)
			if status == http.StatusForbidden || status == http.StatusTooManyRequests {
				// Numista refuses: its other photo would be refused too.
				return added, true
			}
			continue
		}
		primary := len(coin.Images) == 0 && len(added) == 0
		image, err := h.images.svc.UploadImage(coin.ID, coin.UserID, data, ext, string(side), primary)
		if err != nil {
			h.logger.Error("images", "Saving the Numista photo for coin %d failed: %v", coin.ID, err)
			continue
		}
		added = append(added, *image)
		credits = append(credits, numistaPhotoCredit(photo, pageURL))
	}
	h.recordCredits(coin, credits)
	return added, false
}

// numistaPhotoOf is the type's photo of side, at its full size.
func numistaPhotoOf(photos []models.NumistaCatalogPhoto, side models.ImageType) (models.NumistaCatalogPhoto, bool) {
	for _, photo := range photos {
		if photo.Side == string(side) && photo.Picture != "" {
			return photo, true
		}
	}
	return models.NumistaCatalogPhoto{}, false
}

// numistaPhotoCredit names a Numista photo's author and licence, and the
// type's page: "© Jane Doe (CC BY-NC) – https://en.numista.com/…".
// importableCommons tells a Commons photo the import takes.
func importableCommons(rawURL string) bool {
	_, ok := importablePhotoURL(rawURL)
	return ok
}

// commonsPhotoCredit is a Commons photo's line in the item's notes: its
// author, licence and page.
func commonsPhotoCredit(photo models.CoinPhotoCandidate) string {
	author := strings.TrimSpace(photo.Author)
	if author == "" {
		author = "Wikimedia Commons"
	}
	credit := "© " + author
	if license := strings.TrimSpace(photo.License); license != "" {
		credit += " (" + license + ")"
	}
	if photo.PageURL != "" {
		credit += " – " + photo.PageURL
	}
	return credit
}

func numistaPhotoCredit(photo models.NumistaCatalogPhoto, page string) string {
	author := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(photo.Copyright), "©"))
	if author == "" {
		author = "Numista"
	}
	credit := "© " + author
	if license := strings.TrimSpace(photo.License); license != "" {
		credit += " (" + license + ")"
	}
	if page != "" {
		credit += " – " + page
	}
	return credit
}
