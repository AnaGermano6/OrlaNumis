package repository

import (
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// Each face value ends up written the way most of a user's items write it,
// coins and banknotes alike, its first letter a capital; "de euro" stays,
// and other users are their own.
func TestUnifyDenominationSpellings(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	old := time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC)
	add := func(userID uint, kind, denomination string, wishlist bool) uint {
		coin := models.Coin{Name: denomination, UserID: userID, Kind: kind, Denomination: denomination, IsWishlist: wishlist}
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
		db.Model(&coin).UpdateColumn("updated_at", old)
		return coin.ID
	}
	var euro uint
	for range 3 {
		euro = add(1, "coin", "2 euro", false)
	}
	euros := add(1, "coin", "2 Euros", false)
	wish := add(1, "coin", " 2 EURO ", true)
	cents := add(1, "coin", "10 cêntimos", false)
	andorra := add(1, "coin", "10 cêntimos de euro", false)
	add(1, "coin", "1 Florim", false)
	florim := add(1, "coin", "1 florim", false)
	add(1, "coin", "2½ euro", false)
	half := add(1, "coin", "2,5 euro", false)
	other := add(2, "coin", "2 Euros", false)
	escudos := add(1, "coin", "100 escudos", false)
	add(1, "coin", "100 escudos", false)
	note := add(1, "banknote", "100 Escudos", false)
	dollar := add(1, "banknote", "1 Dólar", false)

	changed, err := repo.UnifyDenominationSpellings()
	if err != nil {
		t.Fatal(err)
	}
	// 2 euro ×5, 10 cêntimos, 10 cêntimos de euro, 1 florim, 2½ and 2,5
	// euro, 100 escudos ×2; "1 Florim", the other user's "2 Euros", the "100
	// Escudos" banknote and "1 Dólar" are written that way already.
	if changed != 12 {
		t.Fatalf("changed %d items, want 12", changed)
	}
	written := func(id uint) string {
		var coin models.Coin
		db.First(&coin, id)
		if !coin.UpdatedAt.Equal(old) {
			t.Fatalf("item %d update time changed to %v", id, coin.UpdatedAt)
		}
		return coin.Denomination
	}
	for id, want := range map[uint]string{
		euro: "2 Euro", euros: "2 Euro", wish: "2 Euro", cents: "10 Cêntimos", andorra: "10 Cêntimos de euro",
		florim: "1 Florim", half: "2,5 Euro", other: "2 Euros", escudos: "100 Escudos", note: "100 Escudos", dollar: "1 Dólar",
	} {
		if got := written(id); got != want {
			t.Errorf("item %d is %q, want %q", id, got, want)
		}
	}
}

// The first letter is a capital, whatever comes before it.
func TestCapitalizeDenomination(t *testing.T) {
	for in, want := range map[string]string{
		"2 euro": "2 Euro", "½ rúpia": "½ Rúpia", "écu": "Écu", "10 cêntimos de euro": "10 Cêntimos de euro", "": "", "100": "100",
	} {
		if got := capitalizeDenomination(in); got != want {
			t.Errorf("capitalizeDenomination(%q) = %q, want %q", in, got, want)
		}
	}
}

// A tie keeps the spelling with fewer capitals, then the shorter.
func TestPreferredSpelling(t *testing.T) {
	if !preferredSpelling("1 florim", 1, "1 Florim", 1) || preferredSpelling("1 Florim", 1, "1 florim", 1) {
		t.Fatal("fewer capitals first")
	}
	if preferredSpelling("2,5 euro", 1, "2½ euro", 1) == preferredSpelling("2½ euro", 1, "2,5 euro", 1) {
		t.Fatal("a tie is decided one way")
	}
	if !preferredSpelling("2 Euros", 5, "2 euro", 1) {
		t.Fatal("the most written first")
	}
}

// An item that is saved takes the spelling the user's other items (coins
// and banknotes alike) already have, its first letter a capital, whichever
// way it is saved; one none of them has is kept as typed, a capital first,
// and editing an item follows the others.
func TestSavedItemsTakeTheWrittenDenomination(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	seed := func(userID uint, kind, denomination string) *models.Coin {
		coin := &models.Coin{Name: denomination, UserID: userID, Kind: kind, Denomination: denomination}
		if err := db.Create(coin).Error; err != nil {
			t.Fatal(err)
		}
		return coin
	}
	for range 3 {
		seed(1, "coin", "2 euro")
	}
	seed(1, "coin", "2 Euros")
	seed(1, "coin", "10 cêntimos")
	seed(1, "banknote", "5 Euros")
	seed(2, "coin", "2 Euros")
	saved := func(id uint) string {
		var coin models.Coin
		if err := db.First(&coin, id).Error; err != nil {
			t.Fatal(err)
		}
		return coin.Denomination
	}
	check := func(what string, id uint, want string) {
		t.Helper()
		if got := saved(id); got != want {
			t.Errorf("%s: saved %q, want %q", what, got, want)
		}
	}

	created := func(userID uint, kind, denomination string) uint {
		coin := &models.Coin{Name: "new", UserID: userID, Kind: kind, Denomination: denomination}
		if err := repo.Create(coin); err != nil {
			t.Fatal(err)
		}
		return coin.ID
	}
	check("added", created(1, "coin", " 2 EUROS "), "2 Euro")
	check("added without a kind", created(1, "", "2 euros"), "2 Euro")
	check("a coin like a banknote", created(1, "coin", "5 euro"), "5 Euros")
	check("a banknote like the coins", created(1, "banknote", "10 CÊNTIMOS"), "10 Cêntimos")
	check("another user", created(2, "coin", "2 euro"), "2 Euros")
	check("de euro stays", created(1, "coin", "10 cêntimos de euro"), "10 Cêntimos de euro")
	alone := created(1, "coin", "  3   euro ")
	check("a new face value", alone, "3 Euro")

	// Editing: the form saves the fields it sends.
	edited := seed(1, "coin", "2 euro")
	if err := repo.Update(edited, &models.Coin{Denomination: "2 EURO"}, "Denomination"); err != nil {
		t.Fatal(err)
	}
	check("edited", edited.ID, "2 Euro")
	var only models.Coin
	db.First(&only, alone)
	if err := repo.Update(&only, &models.Coin{Denomination: "3 euros"}, "Denomination"); err != nil {
		t.Fatal(err)
	}
	check("the only one of its face value", alone, "3 Euros")
	if err := repo.Update(edited, &models.Coin{Name: "renamed"}); err != nil {
		t.Fatal(err)
	}
	check("a patch without the face value", edited.ID, "2 Euro")

	patched := seed(1, "coin", "x")
	if err := repo.UpdateFields(patched, map[string]interface{}{"denomination": "2 EUROS"}); err != nil {
		t.Fatal(err)
	}
	check("UpdateFields", patched.ID, "2 Euro")
	if err := repo.UpdateField(patched, "denomination", "5 euro"); err != nil {
		t.Fatal(err)
	}
	check("UpdateField", patched.ID, "5 Euros")
	if err := repo.UpdateCoinFields(1, map[uint]map[string]any{patched.ID: {"denomination": "2 Euro"}}); err != nil {
		t.Fatal(err)
	}
	check("UpdateCoinFields", patched.ID, "2 Euro")

	imported := &models.Coin{Name: "imported", UserID: 1, Denomination: "2 EUROS"}
	if err := NewUserRepository(db).CreateCoin(imported); err != nil {
		t.Fatal(err)
	}
	check("a backup import", imported.ID, "2 Euro")
}

// A draft promoted from Quick Capture takes the spelling too.
func TestPromotedDraftTakesTheWrittenDenomination(t *testing.T) {
	db := newQuickCaptureRepositoryTestDB(t)
	for range 2 {
		if err := db.Create(&models.Coin{Name: "seed", UserID: 7, Denomination: "2 euro"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	draft := models.QuickCaptureDraft{UserID: 7, WorkingTitle: "Promote", Status: models.QuickCaptureDraftStatusActive}
	if err := db.Create(&draft).Error; err != nil {
		t.Fatal(err)
	}
	_, created, err := NewQuickCaptureRepository(db).PromoteDraftTransaction(draft.ID, 7, &models.Coin{UserID: 7, Name: "Promoted", Denomination: "2 Euros"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Denomination != "2 Euro" {
		t.Fatalf("promoted draft saved %q, want %q", created.Denomination, "2 Euro")
	}
}
