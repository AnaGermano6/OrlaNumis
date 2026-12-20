package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

func TestDataSuggestions_CoherenceEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupCoinHandlerTestDB(t)
	createTestUser(t, db, 1, "collector")
	year := 2999
	db.Create(&models.Coin{Name: "2 euro 2999 – Portugal", Denomination: "2 Euro", Country: "Portugal", Year: &year, UserID: 1})
	handler := NewDataSuggestionHandler(services.NewDataSuggestionService(repository.NewCoinRepository(db), nil), nil, nil)
	router := gin.New()
	group := router.Group("/api")
	group.Use(coinTestAuthMiddleware())
	group.GET("/coins/coherence-checks", handler.Coherence)

	w := coinRequest(router, http.MethodGet, "/api/coins/coherence-checks", nil)
	var got services.CoherenceChecks
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if got.Checked != 1 || len(got.Items) != 1 || got.Items[0].Issues[0].Code != services.CoherenceFutureYear {
		t.Fatalf("got %+v", got)
	}
}
