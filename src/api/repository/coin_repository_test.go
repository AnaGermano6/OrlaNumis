package repository

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var coinRepositoryTestDBCounter uint64

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:coin_repository_%d_%d?mode=memory&cache=shared&_pragma=busy_timeout(5000)", time.Now().UnixNano(), atomic.AddUint64(&coinRepositoryTestDBCounter, 1))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	err = db.AutoMigrate(
		&models.User{}, &models.Coin{}, &models.CoinImage{}, &models.CoinReference{},
		&models.CoinJournal{},
		&models.CoinValueHistory{},
		&models.AvailabilityResult{},
		&models.ValuationRun{}, &models.ValuationResult{},
		&models.CoinSet{}, &models.CoinSetMembership{}, &models.CoinSetTarget{},
		&models.QuickCaptureDraft{}, &models.QuickCaptureDraftImage{}, &models.QuickCaptureDraftReference{}, &models.DraftLifecycleEvent{},
		&models.MintLocation{},
	)
	if err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func TestCoinRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	coin := &models.Coin{
		Name:     "Test Denarius",
		Category: models.CategoryModern,
		Material: models.MaterialSilver,
		UserID:   1,
	}

	if err := repo.Create(coin); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if coin.ID == 0 {
		t.Fatal("expected coin ID to be set")
	}

	found, err := repo.FindByID(coin.ID, 1)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Name != "Test Denarius" {
		t.Errorf("expected name 'Test Denarius', got %q", found.Name)
	}
	if found.Category != models.CategoryModern {
		t.Errorf("expected category Roman, got %q", found.Category)
	}
}

func TestCoinRepository_FindByID_WrongUser(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	coin := &models.Coin{Name: "Private Coin", Category: models.CategoryOther, UserID: 1}
	repo.Create(coin)

	_, err := repo.FindByID(coin.ID, 999)
	if err == nil {
		t.Fatal("expected error when fetching coin with wrong user ID")
	}
}

func TestCoinRepository_FindWishlistByReferenceURLIsOwnerScoped(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	sourceURL := "https://dealer.example/coin/123"
	for _, coin := range []*models.Coin{
		{Name: "Owner one", Category: models.CategoryModern, ReferenceURL: sourceURL, IsWishlist: true, UserID: 1},
		{Name: "Owner two", Category: models.CategoryModern, ReferenceURL: sourceURL, IsWishlist: true, UserID: 2},
		{Name: "Collection coin", Category: models.CategoryModern, ReferenceURL: sourceURL, UserID: 3},
	} {
		if err := repo.Create(coin); err != nil {
			t.Fatal(err)
		}
	}

	found, err := repo.FindWishlistByReferenceURL(2, sourceURL)
	if err != nil {
		t.Fatal(err)
	}
	if found.UserID != 2 || !found.IsWishlist {
		t.Fatalf("owner-scoped result=%#v", found)
	}
	if _, err := repo.FindWishlistByReferenceURL(3, sourceURL); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("collection coin matched wishlist lookup: %v", err)
	}
}

func TestCoinRepository_WithTx(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	err := db.Transaction(func(tx *gorm.DB) error {
		txRepo := repo.WithTx(tx)
		coin := &models.Coin{
			Name:     "TX Coin",
			Category: models.CategoryModern,
			UserID:   1,
		}
		if err := txRepo.Create(coin); err != nil {
			return err
		}

		// Should be visible within the transaction
		found, err := txRepo.FindByID(coin.ID, 1)
		if err != nil {
			return err
		}
		if found.Name != "TX Coin" {
			t.Errorf("expected 'TX Coin', got %q", found.Name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("transaction failed: %v", err)
	}

	// Should also be visible after commit
	var count int64
	db.Model(&models.Coin{}).Where("name = ?", "TX Coin").Count(&count)
	if count != 1 {
		t.Error("expected coin to persist after transaction commit")
	}
}

func TestCoinRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	coin := &models.Coin{Name: "To Delete", Category: models.CategoryModern, UserID: 1}
	repo.Create(coin)

	// Add related data
	db.Create(&models.CoinImage{CoinID: coin.ID, FilePath: "img.jpg"})
	db.Create(&models.CoinJournal{CoinID: coin.ID, UserID: 1, Entry: "test"})

	rows, err := repo.Delete(coin.ID, 1)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if rows != 1 {
		t.Errorf("expected 1 row affected, got %d", rows)
	}

	var coinCount, imgCount, journalCount int64
	db.Model(&models.Coin{}).Where("id = ?", coin.ID).Count(&coinCount)
	db.Model(&models.CoinImage{}).Where("coin_id = ?", coin.ID).Count(&imgCount)
	db.Model(&models.CoinJournal{}).Where("coin_id = ?", coin.ID).Count(&journalCount)

	if coinCount != 0 {
		t.Error("coin should be deleted")
	}
	if imgCount != 0 {
		t.Error("coin image should be deleted")
	}
	if journalCount != 0 {
		t.Error("journal entry should be deleted")
	}
}

// SQLite enforces the foreign keys of images and catalogue references (the app
// turns them on), so a coin that has them must still delete, alone or in bulk.
func TestCoinRepository_DeleteCoinWithReferencesAndImagesUnderForeignKeys(t *testing.T) {
	db := setupTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// One connection, so the pragma applies to every statement below.
	sqlDB.SetMaxOpenConns(1)
	if err := db.Exec("PRAGMA foreign_keys=ON").Error; err != nil {
		t.Fatal(err)
	}
	repo := NewCoinRepository(db)
	db.Create(&models.User{Username: "fk-owner"})
	newCoin := func(name string) *models.Coin {
		coin := &models.Coin{Name: name, Category: models.CategoryModern, UserID: 1}
		if err := repo.Create(coin); err != nil {
			t.Fatalf("create: %v", err)
		}
		db.Create(&models.CoinReference{CoinID: coin.ID, Catalog: "KM", Number: "84"})
		db.Create(&models.CoinImage{CoinID: coin.ID, FilePath: name + ".jpg"})
		return coin
	}

	single := newCoin("single")
	if rows, err := repo.Delete(single.ID, 1); err != nil || rows != 1 {
		t.Fatalf("Delete: rows=%d err=%v", rows, err)
	}
	// Another user's coin is left alone, references included.
	other := newCoin("other")
	if rows, err := repo.Delete(other.ID, 2); err != nil || rows != 0 {
		t.Fatalf("Delete by non-owner: rows=%d err=%v", rows, err)
	}
	first, second := newCoin("first"), newCoin("second")
	if rows, err := repo.BulkDelete([]uint{first.ID, second.ID}, 1); err != nil || rows != 2 {
		t.Fatalf("BulkDelete: rows=%d err=%v", rows, err)
	}

	var coins, refs, images int64
	db.Model(&models.Coin{}).Count(&coins)
	db.Model(&models.CoinReference{}).Count(&refs)
	db.Model(&models.CoinImage{}).Count(&images)
	if coins != 1 || refs != 1 || images != 1 {
		t.Fatalf("left coins=%d references=%d images=%d, want only the other user's coin", coins, refs, images)
	}
}

func TestCoinRepository_CoinExists(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	coin := &models.Coin{Name: "Exists Test", Category: models.CategoryModern, UserID: 1}
	repo.Create(coin)

	exists, err := repo.CoinExists(coin.ID, 1)
	if err != nil {
		t.Fatalf("CoinExists failed: %v", err)
	}
	if !exists {
		t.Error("expected coin to exist")
	}

	exists, err = repo.CoinExists(coin.ID, 999)
	if err != nil {
		t.Fatalf("CoinExists failed: %v", err)
	}
	if exists {
		t.Error("expected coin to not exist for wrong user")
	}
}

func TestCoinRepository_Scopes_OwnedBy(t *testing.T) {
	db := setupTestDB(t)

	// Create coins for two users
	db.Create(&models.Coin{Name: "User1 Coin A", Category: models.CategoryModern, UserID: 1})
	db.Create(&models.Coin{Name: "User1 Coin B", Category: models.CategoryOther, UserID: 1})
	db.Create(&models.Coin{Name: "User2 Coin", Category: models.CategoryModern, UserID: 2})

	var coins []models.Coin
	db.Scopes(OwnedBy(1)).Find(&coins)
	if len(coins) != 2 {
		t.Errorf("expected 2 coins for user 1, got %d", len(coins))
	}

	db.Scopes(OwnedBy(2)).Find(&coins)
	if len(coins) != 1 {
		t.Errorf("expected 1 coin for user 2, got %d", len(coins))
	}
}

func TestCoinRepository_Scopes_ActiveCollection(t *testing.T) {
	db := setupTestDB(t)

	db.Create(&models.Coin{Name: "Active", Category: models.CategoryModern, UserID: 1, IsWishlist: false})
	db.Create(&models.Coin{Name: "Wishlist", Category: models.CategoryModern, UserID: 1, IsWishlist: true})

	var coins []models.Coin
	db.Scopes(ActiveCollection(1)).Find(&coins)
	if len(coins) != 1 {
		t.Fatalf("expected 1 active coin, got %d", len(coins))
	}
	if coins[0].Name != "Active" {
		t.Errorf("expected 'Active', got %q", coins[0].Name)
	}
}

func TestCoinRepository_QuickCaptureDraftsExcludedAndPromotedCoinAppearsOnce(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	userID := uint(1)

	active := models.Coin{Name: "Active normal coin", Category: models.CategoryModern, Material: models.MaterialSilver, UserID: userID, IsWishlist: false}
	wishlist := models.Coin{Name: "Wishlist coin", Category: models.CategoryOther, Material: models.MaterialGold, UserID: userID, IsWishlist: true}
	promoted := models.Coin{Name: "Promoted Quick Capture coin", Category: models.CategoryModern, Material: models.MaterialSilver, UserID: userID, IsWishlist: false}
	for _, coin := range []*models.Coin{&active, &wishlist, &promoted} {
		if err := db.Create(coin).Error; err != nil {
			t.Fatalf("seed coin: %v", err)
		}
	}
	promotedCoinID := promoted.ID
	drafts := []models.QuickCaptureDraft{
		{UserID: userID, WorkingTitle: "Sparse active draft", Status: models.QuickCaptureDraftStatusActive},
		{UserID: userID, WorkingTitle: "Promoted draft", Status: models.QuickCaptureDraftStatusPromoted, PromotedCoinID: &promotedCoinID},
	}
	for i := range drafts {
		if err := db.Create(&drafts[i]).Error; err != nil {
			t.Fatalf("seed draft: %v", err)
		}
	}

	activeFilter := false
	coins, total, err := repo.List(userID, CoinListFilters{Wishlist: &activeFilter, Page: 1, Limit: 50, SortField: "name", SortOrder: "asc"})
	if err != nil {
		t.Fatalf("list active coins: %v", err)
	}
	if total != 2 || len(coins) != 2 {
		t.Fatalf("expected only active normal/promoted coins, total=%d len=%d coins=%+v", total, len(coins), coins)
	}
	names := map[string]int{}
	for _, coin := range coins {
		names[coin.Name]++
	}
	if names["Sparse active draft"] != 0 || names["Promoted draft"] != 0 {
		t.Fatalf("quick-capture draft rows leaked into normal coin list: %v", names)
	}
	if names["Promoted Quick Capture coin"] != 1 {
		t.Fatalf("promoted normal coin should appear exactly once, got names=%v", names)
	}
}

func ptrFloat(v float64) *float64 { return &v }

func ptrTime(v time.Time) *time.Time { return &v }

func assertFloatNear(t *testing.T, got float64, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.0001 {
		t.Fatalf("expected %.4f, got %.4f", want, got)
	}
}

func TestCoinRepository_List_RandomSort(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)

	// Insert 10 coins for the same user.
	for i := 1; i <= 10; i++ {
		if err := repo.Create(&models.Coin{
			Name:     "Coin",
			Category: models.CategoryModern,
			UserID:   1,
		}); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	listIDs := func(filters CoinListFilters) []uint {
		coins, _, err := repo.List(1, filters)
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		ids := make([]uint, len(coins))
		for i, c := range coins {
			ids[i] = c.ID
		}
		return ids
	}

	// Baseline: created_at desc (newest first) — should be 10, 9, 8, ... 1.
	desc := listIDs(CoinListFilters{SortField: "created_at", SortOrder: "desc", Page: 1, Limit: 50})

	// Same seed twice must yield the same order (deterministic).
	seed := 12345
	a := listIDs(CoinListFilters{SortField: "random", Seed: &seed, Page: 1, Limit: 50})
	b := listIDs(CoinListFilters{SortField: "random", Seed: &seed, Page: 1, Limit: 50})
	if len(a) != 10 || len(b) != 10 {
		t.Fatalf("expected 10 coins, got %d and %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("random sort not deterministic for same seed at index %d: %v vs %v", i, a, b)
		}
	}

	// Random ordering must NOT equal the natural insertion / created_at order.
	differs := false
	for i := range a {
		if a[i] != desc[i] {
			differs = true
			break
		}
	}
	if !differs {
		t.Fatalf("random sort produced the same order as created_at desc; the seed has no effect: %v", a)
	}

	// A different seed should produce a different ordering than the first seed.
	seed2 := 99999
	c := listIDs(CoinListFilters{SortField: "random", Seed: &seed2, Page: 1, Limit: 50})
	differs = false
	for i := range a {
		if a[i] != c[i] {
			differs = true
			break
		}
	}
	if !differs {
		t.Fatalf("different seeds produced identical ordering; seed has no effect: %v", a)
	}
}

// TestCoinRepository_Update_PreservesSets tests regression where updating a coin
// with Sets relation must NOT corrupt existing memberships by recreating them
// without AddedAt (violating NOT NULL constraint).
func TestCoinRepository_Update_PreservesSets(t *testing.T) {
	db := setupTestDB(t)
	coinRepo := NewCoinRepository(db)
	setRepo := NewSetRepository(db)

	// Create a coin
	coin := &models.Coin{
		Name:     "Test Aureus",
		Category: models.CategoryModern,
		Material: models.MaterialGold,
		UserID:   1,
	}
	if err := coinRepo.Create(coin); err != nil {
		t.Fatalf("Create coin failed: %v", err)
	}

	// Create a set
	set := &models.CoinSet{
		UserID:  1,
		Name:    "Roman Gold",
		SetType: models.CoinSetTypeOpen,
	}
	if err := setRepo.Create(set); err != nil {
		t.Fatalf("Create set failed: %v", err)
	}

	// Add coin to set via SetRepository (correct path with AddedAt)
	if err := setRepo.AddCoinToSet(coin.ID, set.ID, 1, ""); err != nil {
		t.Fatalf("AddCoinToSet failed: %v", err)
	}

	// Verify membership was created with AddedAt
	var membership models.CoinSetMembership
	if err := db.Where("coin_id = ? AND set_id = ?", coin.ID, set.ID).First(&membership).Error; err != nil {
		t.Fatalf("membership not found: %v", err)
	}
	if membership.AddedAt.IsZero() {
		t.Fatal("membership.AddedAt is zero; should be set by AddCoinToSet")
	}
	originalAddedAt := membership.AddedAt

	// Now update the coin via CoinRepository
	updates := &models.Coin{
		Name: "Updated Aureus",
	}
	if err := coinRepo.Update(coin, updates); err != nil {
		t.Fatalf("Update coin failed: %v", err)
	}

	// Verify coin was updated
	if coin.Name != "Updated Aureus" {
		t.Errorf("expected updated name 'Updated Aureus', got %q", coin.Name)
	}

	// Critical: verify membership still exists with the same AddedAt
	var updatedMembership models.CoinSetMembership
	if err := db.Where("coin_id = ? AND set_id = ?", coin.ID, set.ID).First(&updatedMembership).Error; err != nil {
		t.Fatalf("membership disappeared after coin update: %v", err)
	}
	if updatedMembership.AddedAt.IsZero() {
		t.Fatal("membership.AddedAt is zero after update; Omit('Sets') failed")
	}
	if !updatedMembership.AddedAt.Equal(originalAddedAt) {
		t.Errorf("membership.AddedAt changed from %v to %v; should be preserved", originalAddedAt, updatedMembership.AddedAt)
	}
}

// TestCoinRepository_Update_WithSetsField tests that passing coin.Sets in an update
// does NOT modify memberships due to Omit("Sets") in Update method.
func TestCoinRepository_Update_WithSetsField(t *testing.T) {
	db := setupTestDB(t)
	coinRepo := NewCoinRepository(db)
	setRepo := NewSetRepository(db)

	// Create coin and two sets
	coin := &models.Coin{
		Name:     "Test Solidus",
		Category: models.CategoryOther,
		UserID:   1,
	}
	if err := coinRepo.Create(coin); err != nil {
		t.Fatalf("Create coin failed: %v", err)
	}

	set1 := &models.CoinSet{UserID: 1, Name: "Byzantine Core", SetType: models.CoinSetTypeOpen}
	set2 := &models.CoinSet{UserID: 1, Name: "High Grade", SetType: models.CoinSetTypeOpen}
	if err := setRepo.Create(set1); err != nil {
		t.Fatalf("Create set1 failed: %v", err)
	}
	if err := setRepo.Create(set2); err != nil {
		t.Fatalf("Create set2 failed: %v", err)
	}

	// Add coin to set1 only
	if err := setRepo.AddCoinToSet(coin.ID, set1.ID, 1, "initial"); err != nil {
		t.Fatalf("AddCoinToSet failed: %v", err)
	}

	var count int64
	db.Model(&models.CoinSetMembership{}).Where("coin_id = ?", coin.ID).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 membership before update, got %d", count)
	}

	// Attempt to update coin with coin.Sets = [set2] (should be ignored by Omit)
	updates := &models.Coin{
		Name: "Updated Solidus",
		Sets: []models.CoinSet{*set2},
	}
	if err := coinRepo.Update(coin, updates); err != nil {
		t.Fatalf("Update coin failed: %v", err)
	}

	// Verify name was updated but Sets relationship was NOT replaced
	if coin.Name != "Updated Solidus" {
		t.Errorf("expected name 'Updated Solidus', got %q", coin.Name)
	}

	// Should still have exactly 1 membership (set1), not replaced by set2
	db.Model(&models.CoinSetMembership{}).Where("coin_id = ?", coin.ID).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 membership after update (should be ignored), got %d", count)
	}

	var membership models.CoinSetMembership
	if err := db.Where("coin_id = ? AND set_id = ?", coin.ID, set1.ID).First(&membership).Error; err != nil {
		t.Fatal("original membership (set1) disappeared; Omit('Sets') failed")
	}
	if membership.AddedAt.IsZero() {
		t.Fatal("membership.AddedAt is zero; should be preserved")
	}

	// Verify set2 was NOT added
	var set2Count int64
	db.Model(&models.CoinSetMembership{}).Where("coin_id = ? AND set_id = ?", coin.ID, set2.ID).Count(&set2Count)
	if set2Count != 0 {
		t.Error("set2 was added despite Omit('Sets'); update should not touch Sets")
	}
}

func TestCoinRepository_Update_PreservesLoadedAssociations(t *testing.T) {
	db := setupTestDB(t)
	coinRepo := NewCoinRepository(db)
	setRepo := NewSetRepository(db)

	coin := &models.Coin{
		Name:     "Associated Coin",
		Category: models.CategoryModern,
		Material: models.MaterialSilver,
		UserID:   1,
	}
	if err := coinRepo.Create(coin); err != nil {
		t.Fatalf("Create coin failed: %v", err)
	}
	if err := db.Create(&models.CoinImage{CoinID: coin.ID, FilePath: "coins/original.jpg", ImageType: models.ImageTypeObverse, IsPrimary: true}).Error; err != nil {
		t.Fatalf("Create image failed: %v", err)
	}
	if err := db.Create(&models.CoinReference{CoinID: coin.ID, Catalog: "RIC", Volume: "I", Number: "1"}).Error; err != nil {
		t.Fatalf("Create reference failed: %v", err)
	}
	set := &models.CoinSet{UserID: 1, Name: "Roman Core", SetType: models.CoinSetTypeOpen}
	if err := setRepo.Create(set); err != nil {
		t.Fatalf("Create set failed: %v", err)
	}
	if err := setRepo.AddCoinToSet(coin.ID, set.ID, 1, "original"); err != nil {
		t.Fatalf("AddCoinToSet failed: %v", err)
	}

	loaded, err := coinRepo.FindByID(coin.ID, 1)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if len(loaded.Images) != 1 || len(loaded.References) != 1 || len(loaded.Sets) != 1 {
		t.Fatalf("expected loaded associations before update, got images=%d refs=%d sets=%d", len(loaded.Images), len(loaded.References), len(loaded.Sets))
	}

	incomingSet := models.CoinSet{ID: set.ID + 100, UserID: 1, Name: "Incoming Set", SetType: models.CoinSetTypeOpen}
	updates := &models.Coin{
		Name: "Updated Associated Coin",
		Images: []models.CoinImage{
			{ID: loaded.Images[0].ID + 100, CoinID: loaded.ID, FilePath: "coins/incoming.jpg", ImageType: models.ImageTypeReverse},
		},
		References: []models.CoinReference{
			{ID: loaded.References[0].ID + 100, CoinID: loaded.ID, Catalog: "RIC", Volume: "II", Number: "2"},
		},
		Sets: []models.CoinSet{incomingSet},
	}
	if err := coinRepo.Update(loaded, updates); err != nil {
		t.Fatalf("Update coin failed: %v", err)
	}

	var found models.Coin
	if err := db.Preload("Images").Preload("References").Preload("Sets").First(&found, coin.ID).Error; err != nil {
		t.Fatalf("coin not found after update: %v", err)
	}
	if found.Name != "Updated Associated Coin" {
		t.Fatalf("expected name update, got %q", found.Name)
	}
	if len(found.Images) != 1 || found.Images[0].FilePath != "coins/original.jpg" {
		t.Fatalf("expected original image to remain, got %#v", found.Images)
	}
	if len(found.References) != 1 || found.References[0].Number != "1" {
		t.Fatalf("expected original reference to remain, got %#v", found.References)
	}
	if len(found.Sets) != 1 || found.Sets[0].ID != set.ID {
		t.Fatalf("expected original set to remain, got %#v", found.Sets)
	}
	var incomingImageCount int64
	if err := db.Model(&models.CoinImage{}).Where("file_path = ?", "coins/incoming.jpg").Count(&incomingImageCount).Error; err != nil {
		t.Fatalf("failed to count incoming image: %v", err)
	}
	if incomingImageCount != 0 {
		t.Fatal("incoming image association was persisted by scalar update")
	}
}

func TestCoinRepository_Update_WithSelectedFieldsPersistsExplicitZeroValues(t *testing.T) {
	db := setupTestDB(t)
	coinRepo := NewCoinRepository(db)

	purchasePrice := 125.0
	currentValue := 175.0
	weight := 3.5
	diameter := 18.0
	coin := &models.Coin{
		Name:             "Zero Value Coin",
		Category:         models.CategoryModern,
		Material:         models.MaterialSilver,
		UserID:           1,
		Notes:            "clear me",
		ReferenceURL:     "https://example.test/ref",
		ReferenceText:    "clear reference text",
		PurchaseLocation: "Old dealer",
		IsWishlist:       true,
		PurchasePrice:    &purchasePrice,
		CurrentValue:     &currentValue,
		WeightGrams:      &weight,
		DiameterMm:       &diameter,
	}
	if err := coinRepo.Create(coin); err != nil {
		t.Fatalf("Create coin failed: %v", err)
	}

	zero := 0.0
	updates := &models.Coin{
		Notes:            "",
		ReferenceURL:     "",
		ReferenceText:    "",
		PurchaseLocation: "",
		IsWishlist:       false,
		PurchasePrice:    &zero,
		CurrentValue:     &zero,
		WeightGrams:      &zero,
		DiameterMm:       &zero,
	}
	if err := coinRepo.Update(
		coin,
		updates,
		"Notes",
		"ReferenceURL",
		"ReferenceText",
		"PurchaseLocation",
		"IsWishlist",
		"PurchasePrice",
		"CurrentValue",
		"WeightGrams",
		"DiameterMm",
	); err != nil {
		t.Fatalf("Update coin failed: %v", err)
	}

	var found models.Coin
	if err := db.First(&found, coin.ID).Error; err != nil {
		t.Fatalf("coin not found after update: %v", err)
	}
	if found.Notes != "" || found.ReferenceURL != "" || found.ReferenceText != "" || found.PurchaseLocation != "" {
		t.Fatalf("expected empty string clears to persist, got notes=%q refURL=%q refText=%q purchaseLocation=%q",
			found.Notes, found.ReferenceURL, found.ReferenceText, found.PurchaseLocation)
	}
	if found.IsWishlist {
		t.Fatal("expected the false boolean to persist, got wishlist=true")
	}
	if found.PurchasePrice == nil || *found.PurchasePrice != 0 ||
		found.CurrentValue == nil || *found.CurrentValue != 0 ||
		found.WeightGrams == nil || *found.WeightGrams != 0 ||
		found.DiameterMm == nil || *found.DiameterMm != 0 {
		t.Fatalf("expected explicit numeric zeros to persist, got purchase=%v current=%v weight=%v diameter=%v",
			found.PurchasePrice, found.CurrentValue, found.WeightGrams, found.DiameterMm)
	}
	if found.Name != "Zero Value Coin" || found.Category != models.CategoryModern || found.Material != models.MaterialSilver {
		t.Fatalf("omitted fields changed unexpectedly: name=%q category=%q material=%q", found.Name, found.Category, found.Material)
	}
}

func TestCoinRepository_Update_WithSelectedFieldsPersistsNilNullableScalars(t *testing.T) {
	db := setupTestDB(t)
	coinRepo := NewCoinRepository(db)

	purchasePrice := 125.0
	currentValue := 175.0
	weight := 3.5
	diameter := 18.0
	purchaseDate := time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC)
	coin := &models.Coin{
		Name:          "Nil Nullable Coin",
		Category:      models.CategoryModern,
		Material:      models.MaterialSilver,
		UserID:        1,
		PurchasePrice: &purchasePrice,
		CurrentValue:  &currentValue,
		WeightGrams:   &weight,
		DiameterMm:    &diameter,
		PurchaseDate:  &purchaseDate,
	}
	if err := coinRepo.Create(coin); err != nil {
		t.Fatalf("Create coin failed: %v", err)
	}

	updates := &models.Coin{}
	if err := coinRepo.Update(
		coin,
		updates,
		"PurchasePrice",
		"CurrentValue",
		"PurchaseDate",
		"WeightGrams",
		"DiameterMm",
	); err != nil {
		t.Fatalf("Update coin failed: %v", err)
	}

	var found models.Coin
	if err := db.First(&found, coin.ID).Error; err != nil {
		t.Fatalf("coin not found after update: %v", err)
	}
	if found.PurchasePrice != nil || found.CurrentValue != nil || found.PurchaseDate != nil ||
		found.WeightGrams != nil || found.DiameterMm != nil {
		t.Fatalf("expected selected nil nullable scalars to persist, got purchase=%v current=%v purchaseDate=%v weight=%v diameter=%v",
			found.PurchasePrice, found.CurrentValue, found.PurchaseDate, found.WeightGrams, found.DiameterMm)
	}
	if found.Name != "Nil Nullable Coin" || found.Category != models.CategoryModern || found.Material != models.MaterialSilver {
		t.Fatalf("omitted fields changed unexpectedly: name=%q category=%q material=%q", found.Name, found.Category, found.Material)
	}
}

func TestCoinRepository_UpdateHelpers_WithLoadedSetsDoNotSyncMemberships(t *testing.T) {
	tests := []struct {
		name   string
		update func(repo *CoinRepository, coin *models.Coin) error
		assert func(t *testing.T, db *gorm.DB, coinID uint)
	}{
		{
			name: "UpdateField",
			update: func(repo *CoinRepository, coin *models.Coin) error {
				return repo.UpdateField(coin, "name", "Updated Field Coin")
			},
			assert: func(t *testing.T, db *gorm.DB, coinID uint) {
				t.Helper()
				var found models.Coin
				if err := db.First(&found, coinID).Error; err != nil {
					t.Fatalf("coin not found: %v", err)
				}
				if found.Name != "Updated Field Coin" {
					t.Fatalf("expected updated name, got %q", found.Name)
				}
			},
		},
		{
			name: "UpdateFields",
			update: func(repo *CoinRepository, coin *models.Coin) error {
				return repo.UpdateFields(coin, map[string]interface{}{"name": "Updated Fields Coin"})
			},
			assert: func(t *testing.T, db *gorm.DB, coinID uint) {
				t.Helper()
				var found models.Coin
				if err := db.First(&found, coinID).Error; err != nil {
					t.Fatalf("coin not found: %v", err)
				}
				if found.Name != "Updated Fields Coin" {
					t.Fatalf("expected updated name, got %q", found.Name)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			coinRepo := NewCoinRepository(db)
			setRepo := NewSetRepository(db)

			coin := &models.Coin{
				Name:     "Loaded Set Coin",
				Category: models.CategoryModern,
				UserID:   1,
			}
			if err := coinRepo.Create(coin); err != nil {
				t.Fatalf("Create coin failed: %v", err)
			}

			set := &models.CoinSet{UserID: 1, Name: "Loaded Set", SetType: models.CoinSetTypeOpen}
			if err := setRepo.Create(set); err != nil {
				t.Fatalf("Create set failed: %v", err)
			}
			if err := setRepo.AddCoinToSet(coin.ID, set.ID, 1, ""); err != nil {
				t.Fatalf("AddCoinToSet failed: %v", err)
			}

			loaded, err := coinRepo.FindByID(coin.ID, 1)
			if err != nil {
				t.Fatalf("FindByID failed: %v", err)
			}
			if len(loaded.Sets) != 1 {
				t.Fatalf("expected preloaded set, got %d", len(loaded.Sets))
			}

			var originalMembership models.CoinSetMembership
			if err := db.Where("coin_id = ? AND set_id = ?", coin.ID, set.ID).First(&originalMembership).Error; err != nil {
				t.Fatalf("membership not found: %v", err)
			}

			if err := tt.update(coinRepo, loaded); err != nil {
				t.Fatalf("%s failed: %v", tt.name, err)
			}
			tt.assert(t, db, coin.ID)

			var memberships []models.CoinSetMembership
			if err := db.Where("coin_id = ?", coin.ID).Find(&memberships).Error; err != nil {
				t.Fatalf("failed to query memberships: %v", err)
			}
			if len(memberships) != 1 {
				t.Fatalf("expected exactly 1 membership after %s, got %d", tt.name, len(memberships))
			}
			if memberships[0].SetID != set.ID {
				t.Fatalf("expected original membership to remain, got set ID %d", memberships[0].SetID)
			}
			if memberships[0].AddedAt.IsZero() {
				t.Fatal("membership AddedAt should remain populated")
			}
			if !memberships[0].AddedAt.Equal(originalMembership.AddedAt) {
				t.Fatalf("membership AddedAt changed from %v to %v", originalMembership.AddedAt, memberships[0].AddedAt)
			}
		})
	}
}

func TestCoinRepository_WishlistCoinsWithReferences(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	coins := []models.Coin{
		{Name: "Wanted", UserID: 1, IsWishlist: true, References: []models.CoinReference{{Catalog: "Numista", Number: "9002"}}},
		{Name: "Had", UserID: 1},
		{Name: "Wanted note", UserID: 1, IsWishlist: true, Kind: models.CoinKindBanknote},
		{Name: "Someone else's", UserID: 2, IsWishlist: true},
	}
	if err := db.Create(&coins).Error; err != nil {
		t.Fatalf("create coins: %v", err)
	}

	got, err := repo.WishlistCoinsWithReferences(1, models.CoinKindCoin)
	if err != nil {
		t.Fatalf("WishlistCoinsWithReferences failed: %v", err)
	}
	if len(got) != 1 || got[0].Name != "Wanted" || len(got[0].References) != 1 || got[0].References[0].Number != "9002" {
		t.Fatalf("wishlist = %+v", got)
	}
}

// The gallery's face value filter: the face values of the collection with
// their counts, by unit and amount, and the coins of one of them.
func TestCoinRepository_ListLackingAlphabetically(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "1 lev", Country: "Bulgária"},
		{Name: "5 francos", Country: "Bélgica"},
		{Name: "1 rand", Country: "África do Sul"},
		{Name: "Ébano", Country: "Áustria"},
		{Name: "10 schilling", Country: "Áustria"},
		{Name: "2 euro", Country: "Alemanha"},
		{Name: "Sem país"},
		{Name: "Graded", Country: "Angola", Grade: "VF"},
	} {
		coin.UserID = 1
		coin.Category = models.CategoryModern
		if err := repo.Create(&coin); err != nil {
			t.Fatal(err)
		}
	}
	coins, err := repo.ListLacking(1, LackingGrade)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, coin := range coins {
		got = append(got, coin.Country+"/"+coin.Name)
	}
	want := []string{"/Sem país", "África do Sul/1 rand", "Alemanha/2 euro", "Áustria/10 schilling", "Áustria/Ébano", "Bélgica/5 francos", "Bulgária/1 lev"}
	if !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
}

func TestCoinRepository_DenominationCountsAndFilter(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "Malta", Denomination: "2 euro", UserID: 1},
		{Name: "Espanha", Denomination: " 2 euro ", UserID: 1},
		{Name: "Escudo", Denomination: "1 escudo", UserID: 1},
		{Name: "Wanted", Denomination: "5 euro", UserID: 1, IsWishlist: true},
		{Name: "No value", UserID: 1},
		{Name: "Another user's", Denomination: "10 euro", UserID: 2},
	} {
		coin.Category = models.CategoryModern
		if err := repo.Create(&coin); err != nil {
			t.Fatal(err)
		}
	}

	counts, err := repo.DenominationCounts(1, "")
	if err != nil {
		t.Fatal(err)
	}
	// Saved a capital first.
	if fmt.Sprint(counts) != "[{1 Escudo 1} {2 Euro 2}]" {
		t.Fatalf("counts = %v", counts)
	}
	coins, total, err := repo.List(1, CoinListFilters{Denomination: "2 euro", Page: 1, Limit: 50})
	if err != nil || total != 2 || len(coins) != 2 {
		t.Fatalf("2 euro coins = %d of %d, %v", len(coins), total, err)
	}
}

// A face value written in more than one way (by items saved before each
// face value was kept in one spelling) is one choice in the filter, named
// as most of its coins write it, and the choice keeps all of them.
func TestCoinRepository_DenominationWrittenInMoreThanOneWay(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "Malta", Denomination: "2 euro", UserID: 1},
		{Name: "Atenas", Denomination: "2 euro", UserID: 1},
		{Name: "Grécia 2002", Denomination: "2 Euros", UserID: 1},
		{Name: "Florim", Denomination: "1 Florim", UserID: 1},
		{Name: "florim", Denomination: "1 florim", UserID: 1},
		{Name: "Cêntimos", Denomination: "10 cêntimos", UserID: 1},
		{Name: "Cêntimos de euro", Denomination: "10 cêntimos de euro", UserID: 1},
		{Name: "Escudo", Denomination: "1 escudo", UserID: 1},
		{Name: "Wanted", Denomination: "2 EUROS", UserID: 1, IsWishlist: true},
		{Name: "Another user's", Denomination: "2 Euro", UserID: 2},
	} {
		coin.Category = models.CategoryModern
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}

	counts, err := repo.DenominationCounts(1, "")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(counts) != "[{10 cêntimos 2} {1 escudo 1} {2 euro 3} {1 Florim 2}]" {
		t.Fatalf("counts = %v", counts)
	}
	collection := false
	for denomination, want := range map[string]int64{"2 euro": 3, "2 Euros": 3, "1 Florim": 2, "10 cêntimos": 2, "1 escudo": 1} {
		coins, total, err := repo.List(1, CoinListFilters{Denomination: denomination, Wishlist: &collection, Page: 1, Limit: 50})
		if err != nil || total != want || int64(len(coins)) != want {
			t.Errorf("%s coins = %d of %d, want %d, %v", denomination, len(coins), total, want, err)
		}
	}
}

// The filter lists each unit's face values together, the units
// alphabetically and each one's by amount, however the amount is written.
func TestMergeDenominations_ByUnitAndAmount(t *testing.T) {
	var written []DenominationCount
	for _, denomination := range []string{
		"20 Euro", "10 Euro", "2½ Euro", "1 Euro", "5 Euro", "2 Euro",
		"10.000 Reis", "100 Reis", "1 Dólar", "¼ Dólar",
		"10 Escudos", "2.5 Escudos", "1 Escudo", "1/2 Penny", "Sovereign",
		"5 Pence", "1 Penny", "2 Groszy", "1 Grosz", "5 Dólares",
	} {
		written = append(written, DenominationCount{Denomination: denomination, Count: 1})
	}
	var got []string
	for _, count := range mergeDenominations(written) {
		got = append(got, count.Denomination)
	}
	want := "[¼ Dólar 1 Dólar 5 Dólares 1 Escudo 2.5 Escudos 10 Escudos 1 Euro 2 Euro 2½ Euro 5 Euro 10 Euro 20 Euro 1 Grosz 2 Groszy 1/2 Penny 1 Penny 5 Pence 100 Reis 10.000 Reis Sovereign]"
	if fmt.Sprint(got) != want {
		t.Fatalf("order = %v\nwant    %s", got, want)
	}
}

func TestDenominationKey(t *testing.T) {
	for _, same := range [][2]string{
		{"2 euro", "2 Euros"},
		{"1 Florim", "1 florim"},
		{"10 cêntimos", "10 centimos de euro"},
		{"20 cent", "20 cents of euro"},
		{"2½ euro", "2.5 euros"},
		{"2,5 escudos", "2.5 escudos"},
		{"½ rúpia", "0.5 rupias"},
		// Irregular plurals.
		{"2 Pence", "2 penny"},
		{"2 Pence novos", "2 Penny novo"},
		{"5 Groszy", "5 grosz"},
		{"5 Dólares", "5 dólar"},
		{"5 Reais", "5 real"},
		{"10 Agorot", "10 agora"},
		{"5 Lei", "5 leu"},
	} {
		if denominationKey(same[0]) != denominationKey(same[1]) {
			t.Errorf("%q and %q differ: %q, %q", same[0], same[1], denominationKey(same[0]), denominationKey(same[1]))
		}
	}
	for _, other := range [][2]string{
		{"2 euro", "20 euro"},
		{"2 euro", "2 escudos"},
		{"10 cêntimos", "10 centavos"},
		{"1 penny", "1 penny novo"},
		{"10 Reis", "10 Reais"},
	} {
		if denominationKey(other[0]) == denominationKey(other[1]) {
			t.Errorf("%q and %q are one: %q", other[0], other[1], denominationKey(other[0]))
		}
	}
}

// The statistics' eras, split into coins and banknotes, and the gallery's
// era filter: each kind's eras with their counts, and the items of one.
func TestCoinRepository_EraCountsAndFilter(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "Euro", Era: models.EraModern, UserID: 1},
		{Name: "Escudo", Era: models.EraModern, UserID: 1},
		{Name: "Denário", Era: models.EraAncient, UserID: 1},
		{Name: "Nota", Era: models.EraModern, UserID: 1, Kind: models.CoinKindBanknote},
		{Name: "Sem época", UserID: 1},
		{Name: "Wanted", Era: models.EraMedieval, UserID: 1, IsWishlist: true},
		{Name: "Another user's", Era: models.EraMedieval, UserID: 2},
	} {
		coin.Category = models.CategoryModern
		if err := repo.Create(&coin); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := repo.GetStats(1, "")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(stats.ByEra) != "[{modern 3 2 1} {ancient 1 1 0}]" {
		t.Fatalf("byEra = %v", stats.ByEra)
	}
	coinEras, err := repo.EraCounts(1, models.CoinKindCoin)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(coinEras) != "[{modern 2 0 0} {ancient 1 0 0}]" {
		t.Fatalf("coin eras = %v", coinEras)
	}
	noteEras, err := repo.EraCounts(1, models.CoinKindBanknote)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(noteEras) != "[{modern 1 0 0}]" {
		t.Fatalf("banknote eras = %v", noteEras)
	}
	coins, total, err := repo.List(1, CoinListFilters{Kind: models.CoinKindCoin, Era: string(models.EraModern), Page: 1, Limit: 50})
	if err != nil || total != 2 || len(coins) != 2 {
		t.Fatalf("modern coins = %d of %d, %v", len(coins), total, err)
	}
}

// The statistics count the coins of each period of each country, and the heat
// map crosses each period with the themes.
func TestCoinRepository_PeriodStatsAndDistribution(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "a", UserID: 1, Country: "Portugal", Period: "União Europeia (Euro)", Theme: "Sport"},
		{Name: "b", UserID: 1, Country: "Portugal", Period: "União Europeia (Euro)", Theme: "Sport"},
		{Name: "c", UserID: 1, Country: "Portugal", Period: "República Portuguesa 1986–2001"},
		{Name: "d", UserID: 1, Country: "Espanha", Period: "Rei Juan Carlos I", Theme: "Art"},
		{Name: "no period", UserID: 1, Country: "França", Theme: "Art"},
		{Name: "wish", UserID: 1, Country: "Portugal", Period: "União Europeia (Euro)", Theme: "Sport", IsWishlist: true},
		{Name: "other user", UserID: 2, Country: "Portugal", Period: "União Europeia (Euro)", Theme: "Sport"},
	} {
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	stats, err := repo.GetStats(1, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []CountryPeriodCount{
		{"Portugal", "União Europeia (Euro)", 2},
		{"Espanha", "Rei Juan Carlos I", 1},
		{"Portugal", "República Portuguesa 1986–2001", 1},
	}
	if !reflect.DeepEqual(stats.ByPeriod, want) {
		t.Fatalf("by period %+v, want %+v", stats.ByPeriod, want)
	}
	cells, err := repo.GetPeriodDistribution(1, "")
	if err != nil {
		t.Fatal(err)
	}
	wantCells := []DistributionCell{
		{Period: "Rei Juan Carlos I", Country: "Espanha", Theme: "Art", Count: 1},
		{Period: "União Europeia (Euro)", Country: "Portugal", Theme: "Sport", Count: 2},
	}
	if !reflect.DeepEqual(cells, wantCells) {
		t.Fatalf("cells %+v, want %+v", cells, wantCells)
	}
}

// The statistics and the heat map count every item, or only the coins or the banknotes.
func TestCoinRepository_StatsOfOneKind(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []models.Coin{
		{Name: "coin", UserID: 1, Kind: models.CoinKindCoin, Country: "Portugal", Period: "República Portuguesa 1910–1969", Theme: "Sport", Era: models.EraModern, Material: "Silver", MonetarySystem: "Escudo", Ruler: "Carmona"},
		{Name: "coin 2", UserID: 1, Kind: models.CoinKindCoin, Country: "Portugal", Period: "República Portuguesa 1910–1969", Theme: "Sport", Era: models.EraModern, Material: "Silver"},
		{Name: "note", UserID: 1, Kind: models.CoinKindBanknote, Country: "Portugal", Period: "República Portuguesa 1910–1969", Theme: "People", Era: models.EraModern, Material: "Paper", MonetarySystem: "Escudo", Ruler: "Carmona"},
		{Name: "wished note", UserID: 1, Kind: models.CoinKindBanknote, IsWishlist: true},
	} {
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		kind                    string
		total, wishlist, period int64
		themes, materials       []string
	}{
		{"", 3, 1, 3, []string{"Sport", "People"}, []string{"Paper", "Silver"}},
		{models.CoinKindCoin, 2, 0, 2, []string{"Sport"}, []string{"Silver"}},
		{models.CoinKindBanknote, 1, 1, 1, []string{"People"}, []string{"Paper"}},
	} {
		stats, err := repo.GetStats(1, tc.kind)
		if err != nil {
			t.Fatal(err)
		}
		themes, materials := []string{}, []string{}
		for _, entry := range stats.ByTheme {
			themes = append(themes, entry.Theme)
		}
		for _, entry := range stats.ByMaterial {
			materials = append(materials, entry.Material)
		}
		slices.Sort(materials)
		if stats.TotalCoins != tc.total || stats.TotalWishlist != tc.wishlist || len(stats.ByPeriod) != 1 || stats.ByPeriod[0].Count != tc.period ||
			!slices.Equal(themes, tc.themes) || !slices.Equal(materials, tc.materials) {
			t.Fatalf("kind %q: %d items, %d wished, periods %+v, themes %v, materials %v", tc.kind, stats.TotalCoins, stats.TotalWishlist, stats.ByPeriod, themes, materials)
		}
		if len(stats.ByEra) != 1 || stats.ByEra[0].Count != tc.total || len(stats.Rulers) != 1 || len(stats.ByMonetarySystem) != 1 {
			t.Fatalf("kind %q: eras %+v, rulers %+v, systems %+v", tc.kind, stats.ByEra, stats.Rulers, stats.ByMonetarySystem)
		}
		cells, err := repo.GetPeriodDistribution(1, tc.kind)
		if err != nil {
			t.Fatal(err)
		}
		eraCells, err := repo.GetDistribution(1, tc.kind)
		if err != nil {
			t.Fatal(err)
		}
		if len(cells) != len(tc.themes) || len(eraCells) != len(tc.themes) {
			t.Fatalf("kind %q: heat map %+v, by era %+v", tc.kind, cells, eraCells)
		}
	}
}

// Only the grade and the theme are set in bulk.
func TestCoinRepository_BulkSetColumnRefusesOtherColumns(t *testing.T) {
	repo := NewCoinRepository(setupTestDB(t))
	if _, err := repo.BulkSetColumn([]uint{1}, 1, "user_id", "2"); err == nil {
		t.Fatal("user_id was set in bulk")
	}
}

// The trade list keeps the coins held more than once and those offered to
// trade; a wishlist coin is never offered.
func TestCoinRepository_TradeList(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	coins := []*models.Coin{
		{Name: "held twice", UserID: 1, Quantity: 2},
		{Name: "held once", UserID: 1, Quantity: 1},
		{Name: "offered", UserID: 1, Quantity: 1},
		{Name: "wanted", UserID: 1, Quantity: 1, IsWishlist: true},
	}
	for _, coin := range coins {
		if err := db.Create(coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	ids := []uint{coins[2].ID, coins[3].ID}
	if affected, err := repo.BulkSetForTrade(ids, 1, true); err != nil || affected != 1 {
		t.Fatalf("offered %d, %v", affected, err)
	}
	if affected, _ := repo.BulkSetForTrade(ids, 1, true); affected != 0 {
		t.Errorf("offered again: %d changed", affected)
	}
	collection := false
	listed, _, err := repo.List(1, CoinListFilters{Trade: true, Wishlist: &collection, SortField: "name", SortOrder: "asc", Page: 1, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, coin := range listed {
		names = append(names, coin.Name)
	}
	if strings.Join(names, ",") != "held twice,offered" {
		t.Errorf("trade list = %v", names)
	}
	shared, err := repo.ShareListCoins(1, false)
	if err != nil || len(shared) != 2 {
		t.Errorf("shared trade list = %d, %v", len(shared), err)
	}
}

func TestCoinRepository_List_ValueSortPutsCoinsWithoutAValueLast(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, value := range []*float64{nil, ptrFloat(3), nil, ptrFloat(1), ptrFloat(3)} {
		if err := repo.Create(&models.Coin{Name: "Coin", Category: models.CategoryModern, UserID: 1, CurrentValue: value}); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}
	listIDs := func(order string, page int) []uint {
		coins, _, err := repo.List(1, CoinListFilters{SortField: "current_value", SortOrder: order, Page: page, Limit: 2})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		ids := []uint{}
		for _, c := range coins {
			ids = append(ids, c.ID)
		}
		return ids
	}
	// The cheapest first, or the dearest; those without a value last, and
	// coins of one value in one order from page to page.
	asc := slices.Concat(listIDs("asc", 1), listIDs("asc", 2), listIDs("asc", 3))
	if want := []uint{4, 2, 5, 1, 3}; !slices.Equal(asc, want) {
		t.Errorf("asc = %v, want %v", asc, want)
	}
	desc := slices.Concat(listIDs("desc", 1), listIDs("desc", 2), listIDs("desc", 3))
	if want := []uint{5, 2, 4, 3, 1}; !slices.Equal(desc, want) {
		t.Errorf("desc = %v, want %v", desc, want)
	}
}
