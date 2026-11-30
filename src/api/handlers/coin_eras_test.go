package handlers

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// The gallery's era filter: the eras of the collection's coins or banknotes,
// and the list of one era.
func TestCoinErasAndEraFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	createTestUser(t, db, 2, "other")
	for _, coin := range []models.Coin{
		{UserID: 1, Name: "2 euro", Kind: models.CoinKindCoin, Era: models.EraModern},
		{UserID: 1, Name: "Denário", Kind: models.CoinKindCoin, Era: models.EraAncient},
		{UserID: 1, Name: "Asse", Kind: models.CoinKindCoin, Era: models.EraAncient},
		{UserID: 1, Name: "1000 escudos", Kind: models.CoinKindBanknote, Era: models.EraModern},
		{UserID: 1, Name: "Desejada", Kind: models.CoinKindCoin, Era: models.EraMedieval, IsWishlist: true},
		{UserID: 2, Name: "De outro", Kind: models.CoinKindCoin, Era: models.EraMedieval},
	} {
		coin.Category, coin.Material = models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	coinRepo := repository.NewCoinRepository(db)
	group := router.Group("/api/eras-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/eras", NewCoinCountryHandler(coinRepo, nil).Eras)
	group.GET("/coins", NewCoinHandler(coinRepo, services.NewCoinService(coinRepo), services.NewLogger(10)).List)

	eras := func(query string) []repository.EraCount {
		w := coinRequest(router, http.MethodGet, "/api/eras-test/eras"+query, nil)
		var got []repository.EraCount
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("eras %q: %d %s", query, w.Code, w.Body.String())
		}
		return got
	}
	if got, want := eras("?kind=coin"), []repository.EraCount{{Era: "ancient", Count: 2}, {Era: "modern", Count: 1}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("coin eras = %+v, want %+v", got, want)
	}
	if got, want := eras("?kind=banknote"), []repository.EraCount{{Era: "modern", Count: 1}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("banknote eras = %+v, want %+v", got, want)
	}
	if w := coinRequest(router, http.MethodGet, "/api/eras-test/eras?kind=medal", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind = %d", w.Code)
	}

	w := coinRequest(router, http.MethodGet, "/api/eras-test/coins?kind=coin&wishlist=false&era=ancient&sort=name&order=asc", nil)
	var list struct {
		Coins []models.Coin `json:"coins"`
		Total int64         `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != http.StatusOK {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if list.Total != 2 || list.Coins[0].Name != "Asse" || list.Coins[1].Name != "Denário" {
		t.Fatalf("ancient coins = %d %+v", list.Total, list.Coins)
	}
}
