package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

func TestNumistaPhotoCredit(t *testing.T) {
	page := "https://en.numista.com/catalogue/pieces2933.html"
	for _, tc := range []struct {
		photo models.NumistaCatalogPhoto
		want  string
	}{
		{models.NumistaCatalogPhoto{Copyright: "Jane Doe", License: "CC BY-NC"}, "© Jane Doe (CC BY-NC) – " + page},
		{models.NumistaCatalogPhoto{Copyright: "© Banco de Portugal"}, "© Banco de Portugal – " + page},
		{models.NumistaCatalogPhoto{}, "© Numista – " + page},
	} {
		if got := numistaPhotoCredit(tc.photo, page); got != tc.want {
			t.Errorf("credit = %q, want %q", got, tc.want)
		}
	}
}

func TestNumistaPhotoOf_TheSideAtFullSize(t *testing.T) {
	photos := []models.NumistaCatalogPhoto{
		{Side: "obverse", Thumbnail: "https://en.numista.com/catalogue/photos/a-180.jpg"},
		{Side: "reverse", Thumbnail: "https://en.numista.com/catalogue/photos/b-180.jpg", Picture: "https://en.numista.com/catalogue/photos/b-original.jpg"},
	}
	if _, ok := numistaPhotoOf(photos, models.ImageTypeObverse); ok {
		t.Error("a thumbnail alone is not taken")
	}
	if photo, ok := numistaPhotoOf(photos, models.ImageTypeReverse); !ok || photo.Picture != photos[1].Picture {
		t.Errorf("reverse = %+v %v", photo, ok)
	}
}

func TestCompletePhotos_PreviewAddsNothing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, db := setupOfficialPhotos(t)
	requests := stubPhotoSource(t, http.StatusOK, "image/jpeg", makeSyntheticJPEG(64, 64))
	year := 2022
	coin := models.Coin{Name: "2 euro 2022 D – Bundesländer, Thuringia", Country: "Alemanha", Denomination: "2 euro", Year: &year, UserID: 1}
	db.Create(&coin)
	router := gin.New()
	group := router.Group("/api")
	group.Use(coinTestAuthMiddleware())
	group.POST("/coins/:id/complete-photos", handler.Complete)

	w := coinRequest(router, http.MethodPost, fmt.Sprintf("/api/coins/%d/complete-photos", coin.ID), map[string]any{"preview": true, "numista": true})
	var got CompletePhotosResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", w.Code, w.Body.String())
	}
	if len(got.Candidates) != 2 || got.Candidates[0].Side != "obverse" || got.Candidates[1].Side != "reverse" || len(got.Images) != 0 {
		t.Fatalf("candidates = %+v", got.Candidates)
	}
	for _, candidate := range got.Candidates {
		if candidate.Source != "official" || candidate.Origin != "ecb" || !strings.HasPrefix(candidate.ImageURL, "https://www.ecb.europa.eu/") || !strings.HasPrefix(candidate.Credit, "© European Central Bank – ") {
			t.Fatalf("candidate = %+v", candidate)
		}
	}
	if len(*requests) != 0 || len(coinImages(t, db, coin.ID)) != 0 {
		t.Fatalf("a preview downloads and adds nothing: %d downloads", len(*requests))
	}
	if w := coinRequest(router, http.MethodPost, "/api/coins/999/complete-photos", map[string]any{"preview": true}); w.Code != http.StatusNotFound {
		t.Fatalf("another coin: %d", w.Code)
	}
}

type fixedCommonsClient struct{ body string }

func (f fixedCommonsClient) SearchFiles(context.Context, string, int) ([]byte, error) {
	return []byte(f.body), nil
}

// With commons, the preview lists Commons photos of the coin's country, face
// value and year for the sides still without one, after the others, credited.
func TestCompletePhotos_PreviewWithCommons(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, db := setupOfficialPhotos(t)
	cache := services.NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)
	handler.photos = services.NewCoinPhotoSearchService(nil, fixedCommonsClient{`{"query": {"pages": [
		{"title": "File:50 Pfennig (1950) - Rückseite.jpg", "index": 1, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/d/d1/Rs.jpg",
			"descriptionurl": "https://commons.wikimedia.org/wiki/File:Rs.jpg",
			"extmetadata": {"Categories": {"value": "Pfennig coins of West Germany"}, "Artist": {"value": "Jane"}, "LicenseShortName": {"value": "CC BY-SA 4.0"}}}]},
		{"title": "File:50 Pfennig (1950) - Vorderseite.jpg", "index": 2, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/b/b1/Vs.jpg",
			"extmetadata": {"Categories": {"value": "Pfennig coins of West Germany"}}}]},
		{"title": "File:Germany 50 Pfennig 1950.jpg", "index": 3, "imageinfo": [{"mime": "image/jpeg", "url": "https://upload.wikimedia.org/wikipedia/commons/e/e1/Both.jpg",
			"extmetadata": {"Categories": {"value": "Coins of Germany"}}}]}
	]}}`}, cache)
	year := 1950
	coin := models.Coin{Name: "50 pfennig 1950 J – Alemanha", Country: "Alemanha", Denomination: "50 Pfennig", Year: &year, UserID: 1}
	db.Create(&coin)
	db.Create(&models.CoinImage{CoinID: coin.ID, FilePath: "a.jpg", ImageType: models.ImageTypeObverse})
	router := gin.New()
	group := router.Group("/api")
	group.Use(coinTestAuthMiddleware())
	group.POST("/coins/:id/complete-photos", handler.Complete)
	path := fmt.Sprintf("/api/coins/%d/complete-photos", coin.ID)

	w := coinRequest(router, http.MethodPost, path, map[string]any{"preview": true, "commons": true, "country": "Germany"})
	var got CompletePhotosResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", w.Code, w.Body.String())
	}
	// The obverse is there: its Commons photo is left out.
	if len(got.Candidates) != 2 {
		t.Fatalf("candidates = %+v", got.Candidates)
	}
	reverse, unnamed := got.Candidates[0], got.Candidates[1]
	if reverse.Side != "reverse" || reverse.Source != "commons" || reverse.Origin != "wikimedia" || reverse.Title != "50 Pfennig (1950) - Rückseite" ||
		reverse.Credit != "© Jane (CC BY-SA 4.0) – https://commons.wikimedia.org/wiki/File:Rs.jpg" {
		t.Fatalf("reverse = %+v", reverse)
	}
	if unnamed.Side != "" || unnamed.Credit != "© Wikimedia Commons" {
		t.Fatalf("unnamed = %+v", unnamed)
	}

	// Without commons, none.
	w = coinRequest(router, http.MethodPost, path, map[string]any{"preview": true})
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got.Candidates) != 0 {
		t.Fatalf("without commons: %s", w.Body.String())
	}
}
