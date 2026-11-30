package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// The catalogue's saved searches: saved once, listed by category, each
// user's own, and forgotten again.
func TestCatalogSavedSearches(t *testing.T) {
	router, db := setupCoinHandlerRouter(t)
	if err := db.AutoMigrate(&models.CatalogSavedSearch{}); err != nil {
		t.Fatal(err)
	}
	createTestUser(t, db, 1, "collector")
	createTestUser(t, db, 2, "other")
	handler := NewCatalogSavedSearchHandler(repository.NewCatalogSavedSearchRepository(db))
	group := router.Group("/api/saved-test")
	group.Use(coinTestAuthMiddleware())
	group.GET("/searches", handler.List)
	group.POST("/searches", handler.Create)
	group.DELETE("/searches/:id", handler.Delete)
	year := func(v int) *int { return &v }
	send := func(method, path string, userID uint, body any) (int, []byte) {
		payload, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(payload))
		req.Header.Set("Authorization", authHeader(userID))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}

	code, body := send(http.MethodPost, "/api/saved-test/searches", 1, CatalogSavedSearchRequest{IssuerCode: "portugal", IssuerName: "Portugal", Query: "  100   escudos ", YearFrom: year(1970), YearTo: year(1990)})
	var saved models.CatalogSavedSearch
	if err := json.Unmarshal(body, &saved); err != nil || code != http.StatusCreated || saved.Query != "100 escudos" || saved.Category != models.CoinKindCoin {
		t.Fatalf("save: %d %s", code, body)
	}
	// The same search again: the one saved, not a second.
	code, body = send(http.MethodPost, "/api/saved-test/searches", 1, CatalogSavedSearchRequest{IssuerCode: "portugal", IssuerName: "Portugal", Query: "100 Escudos", YearFrom: year(1970), YearTo: year(1990)})
	var again models.CatalogSavedSearch
	if err := json.Unmarshal(body, &again); err != nil || code != http.StatusOK || again.ID != saved.ID {
		t.Fatalf("again: %d %s", code, body)
	}
	if code, body = send(http.MethodPost, "/api/saved-test/searches", 1, CatalogSavedSearchRequest{Category: "banknote", Query: "Bordalo", Souvenir: true}); code != http.StatusCreated {
		t.Fatalf("banknote: %d %s", code, body)
	}
	for _, request := range []CatalogSavedSearchRequest{
		{},
		{Category: "medal", Query: "x"},
		{Query: "x", YearFrom: year(1990), YearTo: year(1970)},
		{Query: "x", YearFrom: year(0)},
	} {
		if code, body := send(http.MethodPost, "/api/saved-test/searches", 1, request); code != http.StatusBadRequest {
			t.Errorf("%+v: %d %s", request, code, body)
		}
	}

	list := func(userID uint, query string) []models.CatalogSavedSearch {
		code, body := send(http.MethodGet, "/api/saved-test/searches"+query, userID, nil)
		var response CatalogSavedSearchesResponse
		if err := json.Unmarshal(body, &response); err != nil || code != http.StatusOK {
			t.Fatalf("list %q: %d %s", query, code, body)
		}
		return response.Searches
	}
	if coins := list(1, ""); len(coins) != 1 || coins[0].ID != saved.ID {
		t.Fatalf("coin searches = %+v", coins)
	}
	if notes := list(1, "?category=banknote"); len(notes) != 1 || !notes[0].Souvenir || notes[0].Query != "Bordalo" {
		t.Fatalf("banknote searches = %+v", notes)
	}
	if others := list(2, ""); len(others) != 0 {
		t.Fatalf("another user's = %+v", others)
	}

	// Only its owner forgets it.
	path := fmt.Sprintf("/api/saved-test/searches/%d", saved.ID)
	if code, _ := send(http.MethodDelete, path, 2, nil); code != http.StatusNotFound {
		t.Fatalf("another user's delete: %d", code)
	}
	if code, _ := send(http.MethodDelete, path, 1, nil); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	if coins := list(1, ""); len(coins) != 0 {
		t.Fatalf("after delete = %+v", coins)
	}
}
