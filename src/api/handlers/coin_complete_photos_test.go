package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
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
