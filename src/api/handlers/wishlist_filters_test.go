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

func TestWishlistFiltersAndYearFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	createTestUser(t, db, 2, "other")
	year := func(v int) *int { return &v }
	for _, coin := range []models.Coin{
		{UserID: 1, Name: "7½ euro 2024", Country: "Portugal", Year: year(2024), IsWishlist: true},
		{UserID: 1, Name: "2 euro 2024", Country: "France", Year: year(2024), IsWishlist: true},
		{UserID: 1, Name: "2 euro 2012", Country: "Portugal", Year: year(2012), IsWishlist: true},
		{UserID: 1, Name: "Sem país nem ano", IsWishlist: true},
		{UserID: 1, Name: "Na coleção", Country: "Spain", Year: year(1999)},
		{UserID: 2, Name: "De outro", Country: "Italy", Year: year(2001), IsWishlist: true},
	} {
		coin.Kind, coin.Category, coin.Material = models.CoinKindCoin, models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	coinRepo := repository.NewCoinRepository(db)
	group := router.Group("/api/wishlist-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/filters", NewCoinCountryHandler(coinRepo, nil).WishlistFilters)
	group.GET("/coins", NewCoinHandler(coinRepo, services.NewCoinService(coinRepo), services.NewLogger(10)).List)

	// The wishlist's countries and years, each with its items; not the collection's, nor another user's.
	w := coinRequest(router, http.MethodGet, "/api/wishlist-test/filters", nil)
	var filters repository.WishlistFilters
	if err := json.Unmarshal(w.Body.Bytes(), &filters); err != nil || w.Code != http.StatusOK {
		t.Fatalf("filters: %d %s", w.Code, w.Body.String())
	}
	want := repository.WishlistFilters{
		Total:     4,
		Countries: []repository.CountryCount{{Country: "France", Count: 1}, {Country: "Portugal", Count: 2}},
		Years:     []repository.YearCount{{Year: 2024, Count: 2}, {Year: 2012, Count: 1}},
		Coins:     4,
	}
	if !reflect.DeepEqual(filters, want) {
		t.Fatalf("filters = %+v, want %+v", filters, want)
	}

	// The list by year, alone or with a country.
	names := func(query string) []string {
		w := coinRequest(router, http.MethodGet, "/api/wishlist-test/coins?wishlist=true&sort=name&order=asc"+query, nil)
		var got struct {
			Coins []models.Coin `json:"coins"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("list %q: %d %s", query, w.Code, w.Body.String())
		}
		list := []string{}
		for _, coin := range got.Coins {
			list = append(list, coin.Name)
		}
		return list
	}
	if got := names("&year=2024"); !reflect.DeepEqual(got, []string{"2 euro 2024", "7½ euro 2024"}) {
		t.Fatalf("year 2024 = %v", got)
	}
	if got := names("&year=2024&country=Portugal"); !reflect.DeepEqual(got, []string{"7½ euro 2024"}) {
		t.Fatalf("2024 in Portugal = %v", got)
	}
	if w := coinRequest(router, http.MethodGet, "/api/wishlist-test/coins?year=dois", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("a year that is not a number: %d", w.Code)
	}
}

// The wishlist's coins apart from its banknotes: each kind's countries and
// years, and how many of each the whole wishlist has.
func TestWishlistFiltersByKind(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	year := func(v int) *int { return &v }
	for _, coin := range []models.Coin{
		{UserID: 1, Name: "2 euro 2024", Kind: models.CoinKindCoin, Country: "France", Year: year(2024), IsWishlist: true},
		{UserID: 1, Name: "1 euro 2010", Kind: models.CoinKindCoin, Country: "Portugal", Year: year(2010), IsWishlist: true},
		{UserID: 1, Name: "1000 escudos", Kind: models.CoinKindBanknote, Country: "Portugal", Year: year(1996), IsWishlist: true},
		{UserID: 1, Name: "Na coleção", Kind: models.CoinKindBanknote, Country: "Spain", Year: year(1999)},
	} {
		coin.Category, coin.Material = models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	group := router.Group("/api/wishlist-kind-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/filters", NewCoinCountryHandler(repository.NewCoinRepository(db), nil).WishlistFilters)

	get := func(query string) repository.WishlistFilters {
		w := coinRequest(router, http.MethodGet, "/api/wishlist-kind-test/filters"+query, nil)
		var filters repository.WishlistFilters
		if err := json.Unmarshal(w.Body.Bytes(), &filters); err != nil || w.Code != http.StatusOK {
			t.Fatalf("filters%s: %d %s", query, w.Code, w.Body.String())
		}
		return filters
	}
	notes := get("?kind=banknote")
	want := repository.WishlistFilters{
		Total:     1,
		Countries: []repository.CountryCount{{Country: "Portugal", Count: 1}},
		Years:     []repository.YearCount{{Year: 1996, Count: 1}},
		Coins:     2,
		Banknotes: 1,
	}
	if !reflect.DeepEqual(notes, want) {
		t.Fatalf("banknotes = %+v, want %+v", notes, want)
	}
	if coins := get("?kind=coin"); coins.Total != 2 || len(coins.Countries) != 2 || coins.Coins != 2 || coins.Banknotes != 1 {
		t.Fatalf("coins = %+v", coins)
	}
	if w := coinRequest(router, http.MethodGet, "/api/wishlist-kind-test/filters?kind=medal", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind = %d", w.Code)
	}
}
