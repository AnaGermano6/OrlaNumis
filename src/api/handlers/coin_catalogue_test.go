package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

// catalogueECB serves the ECB's 2022 page of €2 commemoratives, and no other year.
type catalogueECB struct{ page []byte }

func (e catalogueECB) CommemorativePage(_ context.Context, year int) ([]byte, error) {
	if year == 2022 {
		return e.page, nil
	}
	return nil, errors.New("ecb page: status 404")
}

// The catalogue lists a country's €2 commemoratives, its coin of a joint
// issue included, marking the one the user has.
func TestCoinCatalogue_CountryAndCountries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	if err := db.AutoMigrate(&models.NumistaCacheEntry{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../services/testdata/ecb_comm_2022.html")
	if err != nil {
		t.Fatal(err)
	}
	year := 2022
	for _, coin := range []models.Coin{
		{Name: "2 euro 2022 – Travessia aérea do Atlântico Sul por Gago Coutinho e Sacadura Cabral", Denomination: "2 euro", Country: "Portugal", Year: &year},
		{Name: "1 euro 2022 – Portugal", Denomination: "1 euro", Country: "Portugal", Year: &year},
		// Wanted, not had.
		{Name: "2 euro 2022 – 35 years of the Erasmus programme", Denomination: "2 euro", Country: "Portugal", Year: &year, IsWishlist: true},
	} {
		coin.UserID, coin.Category, coin.Material = 1, models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	cache := services.NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)
	ecb := services.NewEcbCoinPhotoService(catalogueECB{page: page}, cache)
	handler := NewCoinCatalogueHandler(services.NewCoinReleasesService(ecb), repository.NewCoinRepository(db), services.NewCoinPhotoSearchService(nil, nil, nil).WithECB(ecb))
	group := router.Group("/api/catalogue-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/countries", handler.Countries)
	group.GET("", handler.Country)

	w := coinRequest(router, http.MethodGet, "/api/catalogue-test?country=pt", nil)
	var portugal CoinCatalogueResponse
	if err := json.Unmarshal(w.Body.Bytes(), &portugal); err != nil || w.Code != http.StatusOK || portugal.Country != "PT" {
		t.Fatalf("Portugal: %d %s", w.Code, w.Body.String())
	}
	owned, wishlist := map[string]bool{}, map[string]bool{}
	for _, coin := range portugal.Coins {
		owned[coin.Title], wishlist[coin.Title] = coin.Owned, coin.Wishlist
	}
	if !wishlist["35 years of the Erasmus programme"] || len(wishlist) != 2 || wishlist["The 100th anniversary of the crossing the South Atlantic Ocean by air, achieved in 1922 by Gago Coutinho and Sacadura Cabral"] {
		t.Fatalf("wishlist = %v", wishlist)
	}
	if len(portugal.Coins) != 2 || !owned["The 100th anniversary of the crossing the South Atlantic Ocean by air, achieved in 1922 by Gago Coutinho and Sacadura Cabral"] {
		t.Fatalf("Portugal's coins = %+v", portugal.Coins)
	}
	for title, has := range owned {
		if strings.Contains(title, "Erasmus") && has {
			t.Fatalf("the Erasmus coin is not the user's")
		}
	}

	w = coinRequest(router, http.MethodGet, "/api/catalogue-test/countries", nil)
	var countries CoinCatalogueCountriesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &countries); err != nil || w.Code != http.StatusOK {
		t.Fatalf("countries: %d %s", w.Code, w.Body.String())
	}
	var pt *CatalogueCountry
	for i := range countries.Countries {
		if countries.Countries[i].Country == "PT" {
			pt = &countries.Countries[i]
		}
	}
	if pt == nil || pt.Commemoratives != 2 || pt.OwnedCommemoratives != 1 || pt.Collector != 0 || len(countries.Countries) < 10 {
		t.Fatalf("countries = %+v", countries.Countries)
	}
	// The year's €2 commemoratives, of every country, and the one the collection has.
	commemoratives := 0
	for _, country := range countries.Countries {
		if country.Currency == "" {
			commemoratives += country.Commemoratives
		}
	}
	if len(countries.CommemorativeYears) != 1 || countries.CommemorativeYears[0] != (CatalogueYear{Year: 2022, Total: commemoratives, Owned: 1}) {
		t.Fatalf("years = %+v", countries.CommemorativeYears)
	}
	// Portugal's circulation coins: the 1 euro of 2022 is one of that year's eight.
	var circulation []services.EuroCirculationYear
	for _, entry := range countries.Circulation {
		if entry.Country == "PT" {
			circulation = entry.Years
		}
	}
	if len(circulation) < 20 || circulation[0].Year != 2002 || circulation[20] != (services.EuroCirculationYear{Year: 2022, Total: 8, Owned: 1}) {
		t.Fatalf("Portugal's circulation = %+v", circulation)
	}
	// And each country's: Portugal's two of 2022, one of them the collection's.
	if len(pt.CommemorativeYears) != 1 || pt.CommemorativeYears[0] != (CatalogueYear{Year: 2022, Total: 2, Owned: 1}) {
		t.Fatalf("Portugal's years = %+v", pt.CommemorativeYears)
	}

	if w := coinRequest(router, http.MethodGet, "/api/catalogue-test?country=GB", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("a country outside the catalogue: %d", w.Code)
	}
	if w := coinRequest(router, http.MethodGet, "/api/catalogue-test?country=PT&currency=USD", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("a currency outside the catalogue: %d", w.Code)
	}
	// Portugal in escudos is apart from Portugal in euros; this catalogue has none.
	w = coinRequest(router, http.MethodGet, "/api/catalogue-test?country=PT&currency=pte", nil)
	var escudos CoinCatalogueResponse
	if err := json.Unmarshal(w.Body.Bytes(), &escudos); err != nil || w.Code != http.StatusOK || len(escudos.Coins) != 0 {
		t.Fatalf("Portugal in escudos: %d %s", w.Code, w.Body.String())
	}
}

// A user hides a coin of the catalogue, or joins it to another, which is
// then the user's when the user has either; shown again, it is as it was.
func TestCoinCatalogue_HideAndJoin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	if err := db.AutoMigrate(&models.NumistaCacheEntry{}, &models.CatalogueOverride{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../services/testdata/ecb_comm_2022.html")
	if err != nil {
		t.Fatal(err)
	}
	year := 2022
	coin := models.Coin{
		Name: "2 euro 2022 – Travessia aérea do Atlântico Sul por Gago Coutinho e Sacadura Cabral", Denomination: "2 euro", Country: "Portugal", Year: &year,
		UserID: 1, Category: models.CategoryModern, Material: models.MaterialOther,
	}
	if err := db.Create(&coin).Error; err != nil {
		t.Fatal(err)
	}
	cache := services.NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)
	ecb := services.NewEcbCoinPhotoService(catalogueECB{page: page}, cache)
	handler := NewCoinCatalogueHandler(services.NewCoinReleasesService(ecb), repository.NewCoinRepository(db), services.NewCoinPhotoSearchService(nil, nil, nil).WithECB(ecb)).
		WithOverrides(repository.NewCatalogueOverrideRepository(db))
	group := router.Group("/api/catalogue-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/countries", handler.Countries)
	group.GET("", handler.Country)
	group.PUT("/overrides", handler.SetOverride)
	group.DELETE("/overrides", handler.DeleteOverride)
	portugal := func() CoinCatalogueResponse {
		t.Helper()
		w := coinRequest(router, http.MethodGet, "/api/catalogue-test?country=PT", nil)
		var response CoinCatalogueResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusOK {
			t.Fatalf("Portugal: %d %s", w.Code, w.Body.String())
		}
		return response
	}
	ptCommemoratives := func() (int, int) {
		t.Helper()
		w := coinRequest(router, http.MethodGet, "/api/catalogue-test/countries", nil)
		var countries CoinCatalogueCountriesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &countries); err != nil || w.Code != http.StatusOK {
			t.Fatalf("countries: %d %s", w.Code, w.Body.String())
		}
		for _, country := range countries.Countries {
			if country.Country == "PT" {
				return country.Commemoratives, country.OwnedCommemoratives
			}
		}
		return 0, 0
	}

	before := portugal()
	if len(before.Coins) != 2 || len(before.Hidden) != 0 {
		t.Fatalf("Portugal = %+v", before)
	}
	var gago, erasmus services.CoinRelease
	for _, coin := range before.Coins {
		if coin.ID == "" {
			t.Fatalf("a coin without an id: %+v", coin)
		}
		if strings.Contains(coin.Title, "Erasmus") {
			erasmus = coin
		} else {
			gago = coin
		}
	}
	if !gago.Owned || erasmus.Owned {
		t.Fatalf("Gago Coutinho = %+v, Erasmus = %+v", gago, erasmus)
	}

	// Hidden.
	if w := coinRequest(router, http.MethodPut, "/api/catalogue-test/overrides", CatalogueOverrideRequest{ID: erasmus.ID}); w.Code != http.StatusNoContent {
		t.Fatalf("hide: %d %s", w.Code, w.Body.String())
	}
	after := portugal()
	if len(after.Coins) != 1 || after.Coins[0].ID != gago.ID || len(after.Hidden) != 1 || after.Hidden[0].ID != erasmus.ID || after.Hidden[0].SameAs != "" {
		t.Fatalf("Portugal with Erasmus hidden = %+v", after)
	}
	if total, owned := ptCommemoratives(); total != 1 || owned != 1 {
		t.Fatalf("PT counts %d, %d owned", total, owned)
	}

	// Gago Coutinho joined to Erasmus, in place of Erasmus hidden: Erasmus is the user's.
	if w := coinRequest(router, http.MethodPut, "/api/catalogue-test/overrides", CatalogueOverrideRequest{ID: gago.ID, SameAs: erasmus.ID}); w.Code != http.StatusNoContent {
		t.Fatalf("join: %d %s", w.Code, w.Body.String())
	}
	if w := coinRequest(router, http.MethodDelete, "/api/catalogue-test/overrides?id="+url.QueryEscape(erasmus.ID), nil); w.Code != http.StatusNoContent {
		t.Fatalf("show Erasmus: %d %s", w.Code, w.Body.String())
	}
	after = portugal()
	if len(after.Coins) != 1 || after.Coins[0].ID != erasmus.ID || !after.Coins[0].Owned || len(after.Hidden) != 1 || after.Hidden[0].SameAs != erasmus.ID {
		t.Fatalf("Portugal with Gago Coutinho joined = %+v", after)
	}
	if total, owned := ptCommemoratives(); total != 1 || owned != 1 {
		t.Fatalf("PT counts %d, %d owned", total, owned)
	}

	// Not a coin of the catalogue, itself, another country's.
	w := coinRequest(router, http.MethodGet, "/api/catalogue-test?country=FR", nil)
	var france CoinCatalogueResponse
	if err := json.Unmarshal(w.Body.Bytes(), &france); err != nil || len(france.Coins) == 0 {
		t.Fatalf("France: %d %s", w.Code, w.Body.String())
	}
	for _, request := range []CatalogueOverrideRequest{
		{ID: "https://example.test/not-a-coin.jpg"},
		{ID: gago.ID, SameAs: gago.ID},
		{ID: gago.ID, SameAs: france.Coins[0].ID},
		{},
	} {
		if w := coinRequest(router, http.MethodPut, "/api/catalogue-test/overrides", request); w.Code != http.StatusBadRequest {
			t.Fatalf("%+v: %d", request, w.Code)
		}
	}

	if w := coinRequest(router, http.MethodDelete, "/api/catalogue-test/overrides?id="+url.QueryEscape(gago.ID), nil); w.Code != http.StatusNoContent {
		t.Fatalf("show Gago Coutinho: %d %s", w.Code, w.Body.String())
	}
	if after := portugal(); len(after.Coins) != 2 || len(after.Hidden) != 0 {
		t.Fatalf("Portugal shown again = %+v", after)
	}
	if w := coinRequest(router, http.MethodDelete, "/api/catalogue-test/overrides", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("no id: %d", w.Code)
	}
}

// The euro grid: each country's circulation coins series by series and its
// €2 commemoratives, marking those the collection has; mintages only of a
// euro country's coin of one of the eight values.
func TestCoinCatalogue_EuroGrid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db := setupCoinHandlerRouter(t)
	createTestUser(t, db, 1, "collector")
	if err := db.AutoMigrate(&models.NumistaCacheEntry{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../services/testdata/ecb_comm_2022.html")
	if err != nil {
		t.Fatal(err)
	}
	year := 2022
	for _, coin := range []models.Coin{
		{Name: "2 euro 2022 – Travessia aérea do Atlântico Sul por Gago Coutinho e Sacadura Cabral", Denomination: "2 euro", Country: "Portugal", Year: &year},
		{Name: "1 euro 2022 – Portugal", Denomination: "1 euro", Country: "Portugal", Year: &year},
		// Wanted, not had.
		{Name: "2 euro 2022 – 35 years of the Erasmus programme", Denomination: "2 euro", Country: "Portugal", Year: &year, IsWishlist: true},
	} {
		coin.UserID, coin.Category, coin.Material = 1, models.CategoryModern, models.MaterialOther
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	cache := services.NewNumistaResponseCache(repository.NewNumistaCacheRepository(db), nil, nil)
	ecb := services.NewEcbCoinPhotoService(catalogueECB{page: page}, cache)
	handler := NewCoinCatalogueHandler(services.NewCoinReleasesService(ecb), repository.NewCoinRepository(db), services.NewCoinPhotoSearchService(nil, nil, nil).WithECB(ecb))
	group := router.Group("/api/euro-grid-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("", handler.EuroGrid)
	group.GET("/mintages", handler.EuroGridMintages)

	w := coinRequest(router, http.MethodGet, "/api/euro-grid-test", nil)
	var grid EuroGridResponse
	if err := json.Unmarshal(w.Body.Bytes(), &grid); err != nil || w.Code != http.StatusOK {
		t.Fatalf("grid: %d %s", w.Code, w.Body.String())
	}
	if len(grid.Values) != 8 || grid.Values[0] != "2euro" || len(grid.CommonSides) != 2 || len(grid.Countries) < 24 {
		t.Fatalf("grid = %d values, %d common sides, %d countries", len(grid.Values), len(grid.CommonSides), len(grid.Countries))
	}
	var portugal *EuroGridCountry
	for i := range grid.Countries {
		if grid.Countries[i].Country == "PT" {
			portugal = &grid.Countries[i]
		}
	}
	if portugal == nil || len(portugal.Series) != 1 || portugal.Series[0].Coins[1].Value != "1euro" || len(portugal.Series[0].Coins[1].OwnedYears) != 1 || portugal.Series[0].Coins[1].ImageURL == "" {
		t.Fatalf("Portugal's circulation = %+v", portugal)
	}
	// Its two €2 commemoratives of 2022, the joint issue's included; one
	// had, the other on the wishlist with its coin.
	owned, wished := 0, 0
	for _, coin := range portugal.Commemoratives {
		if coin.FaceValue != 2 || coin.Country != "PT" || coin.ImageURL == "" {
			t.Fatalf("a commemorative = %+v", coin)
		}
		if coin.Owned {
			owned++
		}
		if coin.Wishlist {
			wished++
			if !strings.Contains(coin.Title, "Erasmus") || coin.WishlistCoinID == 0 || coin.Owned {
				t.Fatalf("the wishlist's coin = %+v", coin)
			}
		}
	}
	if len(portugal.Commemoratives) != 2 || owned != 1 || wished != 1 {
		t.Fatalf("Portugal's commemoratives = %+v", portugal.Commemoratives)
	}

	// Without Numista: said so; a coin outside the grid is refused.
	w = coinRequest(router, http.MethodGet, "/api/euro-grid-test/mintages?country=pt&value=1euro&from=2002", nil)
	var mintages services.EuroGridMintages
	if err := json.Unmarshal(w.Body.Bytes(), &mintages); err != nil || w.Code != http.StatusOK || mintages.Status != models.NumistaDataStatusUnconfigured {
		t.Fatalf("mintages: %d %s", w.Code, w.Body.String())
	}
	for _, query := range []string{"country=GB&value=1euro&from=2002", "country=PT&value=3euro&from=2002", "country=PT&value=1euro", "country=PT&value=1euro&from=2010&to=2009"} {
		if w := coinRequest(router, http.MethodGet, "/api/euro-grid-test/mintages?"+query, nil); w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", query, w.Code)
		}
	}
}
