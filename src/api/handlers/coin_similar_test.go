package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
)

func TestCoinHandler_SimilarAndNumistaTypes(t *testing.T) {
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	createTestUser(t, db, 2, "someone else")
	year := func(y int) *int { return &y }
	coins := []models.Coin{
		{Name: "2 euro 2026 – Rotary", Country: "Portugal", Denomination: "2 euro", Year: year(2026), UserID: 1, Quantity: 2},
		{Name: "2 euro 2026 – Rotary (wished)", Country: "Portugal", Denomination: "2 euro", Year: year(2026), UserID: 1, IsWishlist: true},
		{Name: "2 euro 2026 – Rotary", Country: "Portugal", Denomination: "2 euro", Year: year(2026), UserID: 2},
		{Name: "1000 escudos", Kind: models.CoinKindBanknote, Country: "Portugal", SerialNumber: "CH 1", UserID: 1},
	}
	for i := range coins {
		coins[i].Category, coins[i].Material = models.CategoryModern, models.MaterialOther
		if coins[i].Kind == "" {
			coins[i].Kind = models.CoinKindCoin
		}
		if err := db.Create(&coins[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	for coin, number := range map[int]string{0: "700", 1: "700", 2: "700", 3: "900"} {
		if err := db.Create(&models.CoinReference{CoinID: coins[coin].ID, Catalog: "Numista", Number: number}).Error; err != nil {
			t.Fatal(err)
		}
	}
	handler := NewCoinHandler(repository.NewCoinRepository(db), services.NewCoinService(repository.NewCoinRepository(db)), services.NewLogger(10))
	group := router.Group("/api/similar-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/similar", handler.Similar)
	group.GET("/numista-types", handler.NumistaTypes)

	w := coinRequest(router, http.MethodGet, "/api/similar-test/similar?numistaTypeId=700&year=2026", nil)
	var similar SimilarCoinsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &similar); err != nil || w.Code != http.StatusOK {
		t.Fatalf("similar: %d %s", w.Code, w.Body.String())
	}
	// The user's own, the collection's first; not another user's, nor a banknote.
	if len(similar.Matches) != 2 || similar.Matches[0].ID != coins[0].ID || similar.Matches[0].Quantity != 2 || !similar.Matches[1].IsWishlist || similar.Matches[0].Reason != services.SimilarNumista {
		t.Fatalf("matches = %+v", similar.Matches)
	}
	w = coinRequest(router, http.MethodGet, "/api/similar-test/similar?kind=banknote&serialNumber=ch-1", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &similar); err != nil || len(similar.Matches) != 1 || similar.Matches[0].Reason != services.SimilarSerial {
		t.Fatalf("banknote: %d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{"/api/similar-test/similar?kind=medal", "/api/similar-test/similar?year=abc", "/api/similar-test/similar?numistaTypeId=-1"} {
		if w := coinRequest(router, http.MethodGet, path, nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", path, w.Code)
		}
	}

	w = coinRequest(router, http.MethodGet, "/api/similar-test/numista-types", nil)
	var types NumistaTypesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &types); err != nil || w.Code != http.StatusOK {
		t.Fatalf("numista types: %d %s", w.Code, w.Body.String())
	}
	// Its one wishlist item, for the catalogue's heart to take off.
	if len(types.Types) != 1 || types.Types[0].ID != 700 || types.Types[0].Collection != 2 || types.Types[0].Wishlist != 1 || types.Types[0].WishlistCoinID != coins[1].ID {
		t.Fatalf("types = %+v", types.Types)
	}
	// A second wishlist item of the type: no single one to take off.
	second := models.Coin{Name: "2 euro 2026 – Rotary (again)", Kind: models.CoinKindCoin, Category: models.CategoryModern, Material: models.MaterialOther, UserID: 1, IsWishlist: true}
	if err := db.Create(&second).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.CoinReference{CoinID: second.ID, Catalog: "Numista", Number: "700"}).Error; err != nil {
		t.Fatal(err)
	}
	w = coinRequest(router, http.MethodGet, "/api/similar-test/numista-types", nil)
	types = NumistaTypesResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &types); err != nil || len(types.Types) != 1 || types.Types[0].Wishlist != 2 || types.Types[0].WishlistCoinID != 0 {
		t.Fatalf("two wished: %d %s", w.Code, w.Body.String())
	}
	w = coinRequest(router, http.MethodGet, "/api/similar-test/numista-types?kind=banknote", nil)
	if err := json.Unmarshal(w.Body.Bytes(), &types); err != nil || len(types.Types) != 1 || types.Types[0].ID != 900 {
		t.Fatalf("banknote types: %d %s", w.Code, w.Body.String())
	}
}
