package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/briandenicola/ancient-coins-api/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupBulkRouter(t *testing.T) (*gin.Engine, func(id uint) models.Coin, []uint) {
	t.Helper()
	router, load, ids, _ := setupBulkRouterDB(t)
	return router, load, ids
}

func setupBulkRouterDB(t *testing.T) (*gin.Engine, func(id uint) models.Coin, []uint, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := setupCoinHandlerTestDB(t)
	createTestUser(t, db, 1, "bulk-owner")
	createTestUser(t, db, 2, "bulk-other")
	coinRepo := repository.NewCoinRepository(db)
	settingsSvc := services.NewSettingsService(repository.NewSettingsRepository(db))
	coinSvc := services.NewCoinService(coinRepo).WithSettingsSupport(settingsSvc)
	setRepo := repository.NewSetRepository(db)
	handler := NewBulkHandler(coinRepo, setRepo).WithCoinService(coinSvc).WithUndo(services.NewBulkUndoService(coinRepo, setRepo))
	r := gin.New()
	protected := r.Group("/api")
	protected.Use(coinTestAuthMiddleware())
	protected.POST("/coins/bulk", handler.BulkAction)
	protected.POST("/coins/bulk/undo", handler.UndoBulkAction)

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
	return r, load, ids, db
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

// One monetary system for the selected items, written as a coin stores it.
func TestBulkAction_MonetarySystem(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": "monetarySystem", "value": "  Escudo   (1911-2001) "})
	if code != http.StatusOK || resp["affected"] != float64(3) {
		t.Fatalf("monetary system: %d %v", code, resp)
	}
	if got := load(ids[0]).MonetarySystem; got != "Escudo (1911-2001)" {
		t.Errorf("monetary system %q", got)
	}
	if got := load(ids[3]).MonetarySystem; got != "" {
		t.Errorf("another user's coin got %q", got)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "monetarySystem", "value": ""}); code != http.StatusOK || load(ids[0]).MonetarySystem != "" {
		t.Fatalf("no monetary system: %d %v", code, resp)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "monetarySystem", "value": strings.Repeat("x", 121)}); code != http.StatusBadRequest {
		t.Fatalf("too long: %d %v", code, resp)
	}
}

// Face values, countries and materials, from Saúde › Completar dados: set at
// once, and undone.
func TestBulkAction_DenominationCountryMaterial(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	for _, step := range []struct{ action, value, want string }{
		{"denomination", "  2.5   Escudos ", "2.5 Escudos"},
		{"country", " Angola ", "Angola"},
		{"material", "Copper-nickel", "Copper-nickel"},
	} {
		code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": step.action, "value": step.value, "undoKey": "fill-" + step.action})
		if code != http.StatusOK || resp["affected"] != float64(3) || resp["undoable"] != true {
			t.Fatalf("%s: %d %v", step.action, code, resp)
		}
		coin := load(ids[1])
		got := map[string]string{"denomination": coin.Denomination, "country": coin.Country, "material": string(coin.Material)}[step.action]
		if got != step.want {
			t.Errorf("%s = %q", step.action, got)
		}
		if other := load(ids[3]); other.Denomination != "" || other.Country != "" || other.Material == "Copper-nickel" {
			t.Errorf("another user's coin changed: %+v", other)
		}
	}
	// The last change, undone: the coins' material is back.
	if code, resp := postUndo(t, router, "fill-material"); code != http.StatusOK || load(ids[1]).Material != models.MaterialOther {
		t.Fatalf("undo: %d %v, material %q", code, resp, load(ids[1]).Material)
	}
	for _, tooLong := range []struct {
		action string
		size   int
	}{{"denomination", 201}, {"country", 121}, {"material", 21}} {
		if code, resp := postBulk(t, router, map[string]any{"coinIds": ids, "action": tooLong.action, "value": strings.Repeat("x", tooLong.size)}); code != http.StatusBadRequest {
			t.Fatalf("%s too long: %d %v", tooLong.action, code, resp)
		}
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

func postUndo(t *testing.T, router *gin.Engine, key string) (int, map[string]any) {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{"undoKey": key})
	req := httptest.NewRequest(http.MethodPost, "/api/coins/bulk/undo", bytes.NewReader(payload))
	req.Header.Set("Authorization", authHeader(1))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

// The last bulk change puts back what each coin had, once; one sent in
// several requests with one key is undone whole.
func TestBulkUndo_PutsBackWhatTheLastChangeReplaced(t *testing.T) {
	router, load, ids := setupBulkRouter(t)
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "grade", "value": "XF", "undoKey": "k1"})
	if code != http.StatusOK || resp["undoable"] != true {
		t.Fatalf("first request: %d %v", code, resp)
	}
	// The same change, its second batch.
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids, "action": "grade", "value": "XF", "undoKey": "k1"}); code != http.StatusOK || resp["undoable"] != true {
		t.Fatalf("second request: %d %v", code, resp)
	}
	if load(ids[0]).Grade != "XF" || load(ids[2]).Grade != "XF" || load(ids[3]).Grade != "" {
		t.Fatal("not graded")
	}
	code, resp = postUndo(t, router, "k1")
	if code != http.StatusOK || resp["affected"] != float64(3) {
		t.Fatalf("undo: %d %v", code, resp)
	}
	if load(ids[0]).Grade != "VF" || load(ids[1]).Grade != "" || load(ids[2]).Grade != "" {
		t.Errorf("grades %q %q %q", load(ids[0]).Grade, load(ids[1]).Grade, load(ids[2]).Grade)
	}
	if code, _ = postUndo(t, router, "k1"); code != http.StatusGone {
		t.Errorf("a second undo: %d", code)
	}

	// Only the last change can be undone; one that changed nothing cannot.
	postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "trade", "value": "true", "undoKey": "k2"})
	postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "monetarySystem", "value": "Euro", "undoKey": "k3"})
	if code, _ = postUndo(t, router, "k2"); code != http.StatusGone {
		t.Errorf("an older change undone: %d", code)
	}
	if code, resp = postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "monetarySystem", "value": "Euro", "undoKey": "k4"}); resp["undoable"] != false {
		t.Errorf("nothing changed, yet undoable: %d %v", code, resp)
	}
	if code, _ = postUndo(t, router, "k3"); code != http.StatusOK || load(ids[0]).MonetarySystem != "" || !load(ids[0]).ForTrade {
		t.Errorf("monetary system undo: %d %q", code, load(ids[0]).MonetarySystem)
	}

	// The trade list, and no key: nothing kept.
	postBulk(t, router, map[string]any{"coinIds": ids[:2], "action": "trade", "value": "false", "undoKey": "k5"})
	if code, _ = postUndo(t, router, "k5"); code != http.StatusOK || !load(ids[0]).ForTrade || !load(ids[1]).ForTrade {
		t.Errorf("trade undo: %d", code)
	}
	if _, resp = postBulk(t, router, map[string]any{"coinIds": ids[:1], "action": "rarity", "value": "rare"}); resp["undoable"] != false {
		t.Errorf("undoable with no key: %v", resp)
	}
}

// Adding to a set is undone by taking out only the coins it added.
func TestBulkUndo_TakesOutOfTheSetOnlyThoseAdded(t *testing.T) {
	router, _, ids, db := setupBulkRouterDB(t)
	set := models.CoinSet{Name: "Euros", UserID: 1, SetType: models.CoinSetTypeStandard}
	if err := db.Create(&set).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.CoinSetMembership{SetID: set.ID, CoinID: ids[0]}).Error; err != nil {
		t.Fatal(err)
	}
	code, resp := postBulk(t, router, map[string]any{"coinIds": ids[:3], "action": "set", "setId": set.ID, "undoKey": "s1"})
	if code != http.StatusOK || resp["undoable"] != true {
		t.Fatalf("set: %d %v", code, resp)
	}
	if code, resp = postUndo(t, router, "s1"); code != http.StatusOK || resp["affected"] != float64(2) {
		t.Fatalf("undo: %d %v", code, resp)
	}
	var members []uint
	db.Model(&models.CoinSetMembership{}).Where("set_id = ?", set.ID).Pluck("coin_id", &members)
	if len(members) != 1 || members[0] != ids[0] {
		t.Errorf("members %v", members)
	}
}
