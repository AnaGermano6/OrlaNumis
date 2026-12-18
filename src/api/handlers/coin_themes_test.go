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

// The gallery's theme filter: the themes of the collection's coins or
// banknotes, the list of one theme, and the statistics' theme counts.
func TestCoinThemesAndThemeFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	createTestUser(t, db, 2, "other")
	for _, coin := range []models.Coin{
		{UserID: 1, Name: "2 euro Taça", Kind: models.CoinKindCoin, Theme: "Sport"},
		{UserID: 1, Name: "2 euro Lince", Kind: models.CoinKindCoin, Theme: "Fauna"},
		{UserID: 1, Name: "2 euro Jogos", Kind: models.CoinKindCoin, Theme: "Sport"},
		{UserID: 1, Name: "1 euro", Kind: models.CoinKindCoin},
		{UserID: 1, Name: "500 escudos", Kind: models.CoinKindBanknote, Theme: "People"},
		{UserID: 1, Name: "Desejada", Kind: models.CoinKindCoin, Theme: "Art", IsWishlist: true},
		{UserID: 2, Name: "De outro", Kind: models.CoinKindCoin, Theme: "Art"},
	} {
		coin.Category, coin.Material = models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	coinRepo := repository.NewCoinRepository(db)
	group := router.Group("/api/themes-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/themes", NewCoinCountryHandler(coinRepo, nil).Themes)
	group.GET("/coins", NewCoinHandler(coinRepo, services.NewCoinService(coinRepo), services.NewLogger(10)).List)

	themes := func(query string) []repository.ThemeCount {
		w := coinRequest(router, http.MethodGet, "/api/themes-test/themes"+query, nil)
		var got []repository.ThemeCount
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("themes %q: %d %s", query, w.Code, w.Body.String())
		}
		return got
	}
	if got, want := themes("?kind=coin"), []repository.ThemeCount{{Theme: "Sport", Count: 2}, {Theme: "Fauna", Count: 1}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("coin themes = %+v, want %+v", got, want)
	}
	if got, want := themes("?kind=banknote"), []repository.ThemeCount{{Theme: "People", Count: 1}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("banknote themes = %+v, want %+v", got, want)
	}

	w := coinRequest(router, http.MethodGet, "/api/themes-test/coins?kind=coin&wishlist=false&theme=Sport&sort=name&order=asc", nil)
	var list struct {
		Coins []models.Coin `json:"coins"`
		Total int64         `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != http.StatusOK {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	if list.Total != 2 || list.Coins[0].Name != "2 euro Jogos" || list.Coins[1].Theme != "Sport" {
		t.Fatalf("sport coins = %d %+v", list.Total, list.Coins)
	}

	stats, err := coinRepo.GetStats(1, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []repository.ThemeCount{
		{Theme: "Sport", Count: 2, Coins: 2}, {Theme: "Fauna", Count: 1, Coins: 1}, {Theme: "People", Count: 1, Banknotes: 1},
	}
	if !reflect.DeepEqual(stats.ByTheme, want) {
		t.Fatalf("stats by theme = %+v, want %+v", stats.ByTheme, want)
	}
	cells, err := coinRepo.GetDistribution(1, "")
	if err != nil || len(cells) != 0 {
		t.Fatalf("no coin has an era: %+v %v", cells, err)
	}
}
