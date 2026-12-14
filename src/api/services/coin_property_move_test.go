package services

import (
	"errors"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// Renaming "Other" to "Commemorative" moves the coins of every user, the
// wishlist's too, without touching their update time; the new name must be
// one the coins may have.
func TestMoveCoinProperty_MovesEveryUsersCoins(t *testing.T) {
	db := setupTestDB(t)
	settings := NewSettingsService(repository.NewSettingsRepository(db))
	svc := NewCoinService(repository.NewCoinRepository(db)).WithSettingsSupport(settings)

	old := time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC)
	coins := []models.Coin{
		{Name: "A", UserID: 1, Category: "Other", Era: models.EraModern},
		{Name: "B", UserID: 2, Category: "Other", IsWishlist: true},
		{Name: "C", UserID: 1, Category: "Modern", Era: models.EraModern},
	}
	for i := range coins {
		if err := db.Create(&coins[i]).Error; err != nil {
			t.Fatal(err)
		}
		db.Model(&coins[i]).UpdateColumn("updated_at", old)
	}

	if _, err := svc.MoveCoinProperty("category", "Other", "Commemorative"); !errors.Is(err, ErrCoinInvalidCategory) {
		t.Fatalf("an option not saved yet: %v", err)
	}
	if err := settings.SetSetting(SettingCoinCategories, "Modern\nCommemorative"); err != nil {
		t.Fatal(err)
	}
	moved, err := svc.MoveCoinProperty("category", "Other", "Commemorative")
	if err != nil || moved != 2 {
		t.Fatalf("moved %d, %v", moved, err)
	}
	var a models.Coin
	db.First(&a, coins[0].ID)
	if a.Category != "Commemorative" || !a.UpdatedAt.Equal(old) {
		t.Fatalf("coin A = %q, updated %v", a.Category, a.UpdatedAt)
	}

	categories, themes, eras, err := svc.CoinPropertyUsage()
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 2 || categories[0] != (repository.PropertyCount{Value: "Commemorative", Count: 2}) || categories[1] != (repository.PropertyCount{Value: "Modern", Count: 1}) {
		t.Fatalf("categories = %v", categories)
	}
	if len(themes) != 1 || themes[0] != (repository.PropertyCount{Value: "", Count: 3}) {
		t.Fatalf("themes = %v", themes)
	}
	if len(eras) != 2 || eras[0] != (repository.PropertyCount{Value: "modern", Count: 2}) || eras[1] != (repository.PropertyCount{Value: "", Count: 1}) {
		t.Fatalf("eras = %v", eras)
	}

	// An era may be left unset; an unknown property is refused.
	if moved, err := svc.MoveCoinProperty("era", "modern", ""); err != nil || moved != 2 {
		t.Fatalf("era moved %d, %v", moved, err)
	}
	if _, err := svc.MoveCoinProperty("material", "Gold", "Silver"); !errors.Is(err, ErrCoinPropertyUnknown) {
		t.Fatalf("material: %v", err)
	}
}

// A theme must be one of the configured ones; renaming one moves its coins.
func TestCoinTheme_ValidatedAndMoved(t *testing.T) {
	db := setupTestDB(t)
	settings := NewSettingsService(repository.NewSettingsRepository(db))
	svc := NewCoinService(repository.NewCoinRepository(db)).WithSettingsSupport(settings)

	if err := svc.CreateCoin(&models.Coin{Name: "A", UserID: 1, Theme: "Space"}); !errors.Is(err, ErrCoinInvalidTheme) {
		t.Fatalf("a theme not in the list: %v", err)
	}
	coin := &models.Coin{Name: "B", UserID: 1, Theme: " sport "}
	if err := svc.CreateCoin(coin); err != nil || coin.Theme != "sport" {
		t.Fatalf("a default theme in another case: %v, %q", err, coin.Theme)
	}
	if err := svc.UpdateCoinWithFields(coin, &models.Coin{Theme: ""}, []string{"Theme"}, 1, "manual"); err != nil {
		t.Fatalf("clearing the theme: %v", err)
	}
	var saved models.Coin
	db.First(&saved, coin.ID)
	if saved.Theme != "" {
		t.Fatalf("theme = %q, want none", saved.Theme)
	}

	if err := settings.SetSetting(SettingCoinThemes, "Sport\nFootball"); err != nil {
		t.Fatal(err)
	}
	db.Model(&saved).UpdateColumn("theme", "Sport")
	if moved, err := svc.MoveCoinProperty("theme", "Sport", "Football"); err != nil || moved != 1 {
		t.Fatalf("moved %d, %v", moved, err)
	}
}
