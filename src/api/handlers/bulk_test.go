package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
)

func setupBulkRouter(t *testing.T) (*gin.Engine, func(id uint) models.Coin, []uint) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := setupCoinHandlerTestDB(t)
	createTestUser(t, db, 1, "bulk-owner")
	createTestUser(t, db, 2, "bulk-other")
	coinRepo := repository.NewCoinRepository(db)
	settingsSvc := services.NewSettingsService(repository.NewSettingsRepository(db))
	coinSvc := services.NewCoinService(coinRepo).WithSettingsSupport(settingsSvc)
	handler := NewBulkHandler(coinRepo, repository.NewSetRepository(db)).WithCoinService(coinSvc)
	r := gin.New()
	protected := r.Group("/api")
	protected.Use(coinTestAuthMiddleware())
	protected.POST("/coins/bulk", handler.BulkAction)

	var ids []uint
	for _, coin := range []models.Coin{
		{Name: "graded", UserID: 1, Grade: "VF"},
		{Name: "ungraded", UserID: 1},
		{Name: "banknote", UserID: 1, Kind: models.CoinKindBanknote},
		{Name: "another user's", UserID: 2},
	} {
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
		ids = append(ids, coin.ID)
	}
	load := func(id uint) models.Coin {
		var coin models.Coin
		if err := db.First(&coin, id).Error; err != nil {
			t.Fatal(err)
		}
		return coin
	}
	return r, load, ids
}

func postBulk(t *testing.T, router *gin.Engine, body map[string]any) (int, map[string]any) {
	t.Helper()
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/coins/bulk", bytes.NewReader(payload))
	req.Header.Set("Authorization", authHeader(1))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

// Several coins and banknotes get one grade at once; one that has it already,
// or is another user's, is not counted or changed.
func TestBulkAction_Grade(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": "grade", "value": "VF"})
	if code != http.StatusOK || resp["affected"] != float64(2) {
		t.Fatalf("grade: %d %v", code, resp)
	}
	for _, id := range ids[:3] {
		if got := load(id).Grade; got != "VF" {
			t.Errorf("coin %d: grade %q", id, got)
		}
	}
	if got := load(ids[3]).Grade; got != "" {
		t.Errorf("another user's coin got grade %q", got)
	}
	code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "grade", "value": ""})
	if code != http.StatusOK || resp["affected"] != float64(1) || load(ids[0]).Grade != "" {
		t.Fatalf("no grade: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "grade", "value": "Mint State 70"}); code != http.StatusBadRequest {
		t.Fatalf("a grade the app does not know: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "grade"}); code != http.StatusBadRequest {
		t.Fatalf("no value: %d %v", code, resp)
	}
}

// The theme is one of Admin › Propriedades', saved as written there.
func TestBulkAction_Theme(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "theme", "value": "fauna"})
	if code != http.StatusOK || resp["affected"] != float64(2) {
		t.Fatalf("theme: %d %v", code, resp)
	}
	if got := load(ids[1]).Theme; got != "Fauna" {
		t.Errorf("theme saved %q, want Fauna", got)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "theme", "value": "Dinosaurs"}); code != http.StatusBadRequest {
		t.Fatalf("a theme not configured: %d %v", code, resp)
	}
}

// The rarity and the presentation are the forms' own; "" takes them away.
func TestBulkAction_RarityAndPresentation(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": "rarity", "value": "scarce"})
	if code != http.StatusOK || resp["affected"] != float64(3) {
		t.Fatalf("rarity: %d %v", code, resp)
	}
	if got := load(ids[2]).Rarity; got != "scarce" {
		t.Errorf("the banknote's rarity %q", got)
	}
	if got := load(ids[3]).Rarity; got != "" {
		t.Errorf("another user's coin got rarity %q", got)
	}
	code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "presentation", "value": "coincard"})
	if code != http.StatusOK || resp["affected"] != float64(2) || load(ids[0]).Presentation != "coincard" {
		t.Fatalf("presentation: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "presentation", "value": ""}); code != http.StatusOK || load(ids[0]).Presentation != "" {
		t.Fatalf("no presentation: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "rarity", "value": "legendary"}); code != http.StatusBadRequest {
		t.Fatalf("a rarity the app does not know: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "presentation", "value": "box"}); code != http.StatusBadRequest {
		t.Fatalf("a presentation the app does not know: %d %v", code, resp)
	}
}

// Offering coins to trade, and no longer: the user's own collection coins.
func TestBulkAction_Trade(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": "trade", "value": "true"})
	if code != http.StatusOK || resp["affected"] != float64(3) {
		t.Fatalf("trade: %d %v", code, resp)
	}
	if !load(ids[0]).ForTrade || !load(ids[2]).ForTrade {
		t.Error("not offered to trade")
	}
	if load(ids[3]).ForTrade {
		t.Error("another user's coin offered to trade")
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "trade", "value": "false"}); code != http.StatusOK || resp["affected"] != float64(1) || load(ids[0]).ForTrade {
		t.Fatalf("no longer to trade: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "trade", "value": "yes"}); code != http.StatusBadRequest {
		t.Fatalf("a value neither true nor false: %d %v", code, resp)
	}
}
