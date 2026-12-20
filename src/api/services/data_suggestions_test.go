package services

import (
	"context"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

func TestSuggestMintLocations(t *testing.T) {
	year := func(y int) *int { return &y }
	issue := func(y int, mark string) models.NumistaIssueSummary {
		return models.NumistaIssueSummary{ID: y, Year: year(y), MintLetter: mark}
	}
	located := uint(18)
	names := fakeMintNaming{
		locations: []models.MintLocation{
			{ID: 18, DisplayName: "Imprensa Nacional - Casa da Moeda", Aliases: models.StringList{"INCM"}},
			{ID: 22, DisplayName: "Casa da Moeda de Paris", Aliases: models.StringList{"Paris"}},
		},
		marks:   map[string]string{"França|A": "Casa da Moeda de Paris", "França|L": "Imprensa Nacional - Casa da Moeda"},
		written: map[string]string{"Casa da Moeda de Paris": "Monnaie de Paris"},
	}
	clues := map[uint]MintClues{
		// The year's issues show the INCM's mark.
		1: {Issues: []models.NumistaIssueSummary{issue(1993, "INCM")}},
		// The type's only mint, written the collection's way.
		2: {Mints: []string{"Casa da Moeda de Paris"}},
		// The type's only mint is not on the map: nothing to link.
		3: {Mints: []string{"Pobjoy Mint"}},
		// Two mints, and the year says nothing.
		4: {Mints: []string{"Casa da Moeda de Paris", "Imprensa Nacional - Casa da Moeda"}},
		// On the map already.
		5: {Mints: []string{"Casa da Moeda de Paris"}},
		// Two mints in its year; the coin's written mark tells which.
		7: {Issues: []models.NumistaIssueSummary{issue(1999, "L"), issue(1999, "A")}},
		// The written mark is no issue's: the year's two mints give nothing.
		8: {Issues: []models.NumistaIssueSummary{issue(1999, "L"), issue(1999, "A")}},
	}
	coins := []models.Coin{
		{ID: 1, Name: "20 qapik 1993", Country: "Azerbaijão", Year: year(1993), Mint: "i"},
		{ID: 2, Name: "1 franc", Country: "França", Mint: "Pessac"},
		{ID: 3, Name: "1 crown", Country: "Ilha de Man", Mint: "Braddan"},
		{ID: 4, Name: "50 cêntimos", Country: "Portugal", Mint: "?"},
		{ID: 5, Name: "1 franc 2000", Country: "França", Mint: "Paris", MintLocationID: &located},
		{ID: 6, Name: "No clues", Country: "Portugal", Mint: "Lisbon Mint"},
		{ID: 7, Name: "1 franc 1999", Country: "França", Year: year(1999), Mint: "(a)"},
		{ID: 8, Name: "1 franc 1999 B", Country: "França", Year: year(1999), Mint: "B"},
	}
	got := SuggestMintLocations(coins, func(coin *models.Coin) (MintClues, bool) {
		known, ok := clues[coin.ID]
		return known, ok
	}, names)
	if len(got) != 3 {
		t.Fatalf("suggestions = %+v", got)
	}
	if got[2].CoinID != 7 || got[2].Value != "Monnaie de Paris" || got[2].Written != "(a)" {
		t.Fatalf("by the written mark: %+v", got[2])
	}
	if got[0].CoinID != 1 || got[0].Value != "Imprensa Nacional - Casa da Moeda" || got[0].Written != "i" {
		t.Fatalf("by the year's mark: %+v", got[0])
	}
	if got[1].CoinID != 2 || got[1].Value != "Monnaie de Paris" || got[1].Written != "Pessac" {
		t.Fatalf("the type's only mint: %+v", got[1])
	}
}

func TestDataSuggestionService_ProposesFromCachedTypes(t *testing.T) {
	db := setupTestDB(t)
	catalog, _, _, store := newCatalogFixture()
	cached := func(key, payload string) {
		store.entries[key] = models.NumistaCacheEntry{Key: key, Payload: payload, FetchedAt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)}
	}
	// 2.5 Escudos, Angola, Cuproníquel.
	cached("type:2933:pt", testCatalogTypeDetail)
	// A metal the app has no material for.
	cached("type:800:pt", `{"id": 800, "title": "10 Pfennig", "issuer": {"code": "germany", "name": "  Alemanha  "}, "value": {"text": "10 Pfennig"}, "composition": {"text": "Ferro"}}`)

	coins := []*models.Coin{
		{Name: "Bare escudos", UserID: 1},
		{Name: "Iron", UserID: 1, Grade: "VF"},
		{Name: "Banknote", UserID: 1, Kind: models.CoinKindBanknote, Denomination: "10 Escudos", Country: "Angola"},
		{Name: "Not cached", UserID: 1},
		{Name: "Unlinked", UserID: 1},
		{Name: "Wanted", UserID: 1, IsWishlist: true},
		{Name: "Other user", UserID: 2},
		{Name: "Complete", UserID: 1, Denomination: "2.5 Escudos", Country: "Angola", Material: models.MaterialCopperNickel, Grade: "UNC"},
	}
	types := []string{"2933", "800", "2933", "900", "", "2933", "2933", "2933"}
	for i, coin := range coins {
		if err := db.Create(coin).Error; err != nil {
			t.Fatalf("create %s: %v", coin.Name, err)
		}
		if types[i] != "" {
			if err := db.Create(&models.CoinReference{CoinID: coin.ID, Catalog: "Numista", Number: types[i]}).Error; err != nil {
				t.Fatalf("reference: %v", err)
			}
		}
	}
	// A coin saved with no material gets Other; the health check asks for one
	// only when it is empty.
	if err := db.Model(&models.Coin{}).Where("name NOT IN ?", []string{"Complete", "Not cached"}).Update("material", "").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.CoinImage{CoinID: coins[1].ID, FilePath: "uploads/iron-reverse.jpg", ImageType: models.ImageTypeReverse}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.CoinImage{CoinID: coins[1].ID, FilePath: "uploads/iron-obverse.jpg", ImageType: models.ImageTypeObverse}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewDataSuggestionService(repository.NewCoinRepository(db), catalog)
	values := func(field string) (map[string]string, int) {
		t.Helper()
		result, err := svc.Suggestions(1, field)
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		byName := map[string]string{}
		for _, suggestion := range result.Suggestions {
			byName[suggestion.Name] = suggestion.Value
		}
		return byName, result.Unresolved
	}

	if got, unresolved := values(DataFieldDenomination); len(got) != 2 || got["Bare escudos"] != "2.5 Escudos" || got["Iron"] != "10 Pfennig" || unresolved != 2 {
		t.Fatalf("face values = %v, unresolved %d", got, unresolved)
	}
	if got, unresolved := values(DataFieldCountry); len(got) != 2 || got["Bare escudos"] != "Angola" || got["Iron"] != "Alemanha" || unresolved != 2 {
		t.Fatalf("countries = %v, unresolved %d", got, unresolved)
	}
	// Iron is no material the app has; a banknote's paper is no coin's material.
	if got, unresolved := values(DataFieldMaterial); len(got) != 1 || got["Bare escudos"] != "Copper-nickel" || unresolved != 3 {
		t.Fatalf("materials = %v, unresolved %d", got, unresolved)
	}
	// The grade: every item without one, with nothing proposed.
	grades, err := svc.Suggestions(1, DataFieldGrade)
	if err != nil || len(grades.Suggestions) != 4 || grades.Unresolved != 0 {
		t.Fatalf("grades = %+v (%v)", grades, err)
	}
	for _, suggestion := range grades.Suggestions {
		if suggestion.Value != "" || suggestion.Name == "Iron" {
			t.Fatalf("grade row = %+v", suggestion)
		}
		// Linked to Numista with no value: priced once graded.
		if want := map[string]string{"Bare escudos": ValueKindMissing, "Banknote": ValueKindMissing, "Not cached": ValueKindMissing}[suggestion.Name]; suggestion.NeedsValue != want {
			t.Fatalf("needsValue of %s = %q", suggestion.Name, suggestion.NeedsValue)
		}
	}
	// The items with no proposal are listed, to fix by hand.
	countries, _ := svc.Suggestions(1, DataFieldCountry)
	if len(countries.UnresolvedItems) != 2 || countries.UnresolvedItems[0].Value != "" {
		t.Fatalf("unresolved items = %+v", countries.UnresolvedItems)
	}
	if _, err := svc.Suggestions(1, "theme"); err != ErrUnknownDataField {
		t.Fatalf("unknown field: %v", err)
	}

	// Photos: none, or one side only; the obverse shows the item.
	none, err := svc.Photos(1, PhotoKindNone)
	if err != nil || len(none) != 5 {
		t.Fatalf("no photo = %+v (%v)", none, err)
	}
	if err := db.Delete(&models.CoinImage{}, "file_path = ?", "uploads/iron-reverse.jpg").Error; err != nil {
		t.Fatal(err)
	}
	one, err := svc.Photos(1, PhotoKindOneSide)
	if err != nil || len(one) != 1 || one[0].Name != "Iron" || one[0].ImagePath != "uploads/iron-obverse.jpg" || len(one[0].Sides) != 1 || one[0].Sides[0] != "obverse" || !one[0].Numista || one[0].NumistaTypeID != 800 {
		t.Fatalf("one side = %+v (%v)", one, err)
	}
}

func TestCoinImagePath_PrimaryThenObverseThenFirst(t *testing.T) {
	images := []models.CoinImage{
		{ID: 3, FilePath: "detail.jpg", ImageType: models.ImageTypeDetail},
		{ID: 5, FilePath: "obverse.jpg", ImageType: models.ImageTypeObverse},
		{ID: 4, FilePath: "reverse.jpg", ImageType: models.ImageTypeReverse},
	}
	if got := coinImagePath(images); got != "obverse.jpg" {
		t.Fatalf("obverse first: %q", got)
	}
	images[2].IsPrimary = true
	if got := coinImagePath(images); got != "reverse.jpg" {
		t.Fatalf("primary first: %q", got)
	}
	if got := coinImagePath(images[:1]); got != "detail.jpg" {
		t.Fatalf("else the first: %q", got)
	}
	if got := coinImagePath(nil); got != "" {
		t.Fatalf("none: %q", got)
	}
}

func TestValueSuggestionService_ProposesFetchesAndApplies(t *testing.T) {
	f := newNumistaValueFixture(t)
	svc := NewValueSuggestionService(repository.NewCoinRepository(f.db), f.repo, f.svc.market, f.usage, f.svc.settings)
	svc.now = func() time.Time { return time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC) }
	old := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	// Issue 102 (1968): unc 2.75, vf 1 (xf priced as vf).
	escudos := f.coin(t, models.Coin{Name: "2.50 Escudos 1968", UserID: 1, Grade: "UNC", DateRange: "1968"}, "2933")
	f.coin(t, models.Coin{Name: "No grade", UserID: 1, DateRange: "1968"}, "2933")
	f.coin(t, models.Coin{Name: "Unlinked", UserID: 1, Grade: "UNC"}, "")
	f.coin(t, models.Coin{Name: "Wanted", UserID: 1, Grade: "UNC", DateRange: "1968", IsWishlist: true}, "2933")
	stale := f.coin(t, models.Coin{Name: "Old value", UserID: 1, Grade: "XF", DateRange: "1968", CurrentValue: valuePtr(1), CurrentValueUpdatedAt: &old}, "2933")
	f.coin(t, models.Coin{Name: "Recent value", UserID: 1, Grade: "XF", DateRange: "1968", CurrentValue: valuePtr(1), CurrentValueUpdatedAt: &recent}, "2933")

	// No Numista key: no count of the requests left.
	if list, _ := svc.Suggestions(1, ValueKindMissing); list.RequestsLeft != nil {
		t.Fatalf("requests left with no key = %d", *list.RequestsLeft)
	}
	if err := f.svc.settings.SetSetting(SettingNumistaAPIKey, "test-key"); err != nil {
		t.Fatal(err)
	}

	missing, err := svc.Suggestions(1, ValueKindMissing)
	if err != nil || len(missing.Suggestions) != 1 || missing.WithoutGrade != 1 || missing.Unlinked != 1 || missing.Currency == "" || missing.QuotaPaused {
		t.Fatalf("missing = %+v (%v)", missing, err)
	}
	// 1000 made, the app stops asking at 1800.
	if missing.RequestsLeft == nil || *missing.RequestsLeft != 800 {
		t.Fatalf("requests left = %v", missing.RequestsLeft)
	}
	if row := missing.Suggestions[0]; row.CoinID != escudos.ID || row.Status != ValueStatusUnknown || row.Price != nil {
		t.Fatalf("not asked yet: %+v", row)
	}
	if f.client.issueCalls+f.client.priceCalls != 0 {
		t.Fatal("listing asks Numista nothing")
	}
	// Nothing to apply before Numista is asked.
	if applied, err := svc.Apply(1, []uint{escudos.ID}, "none"); err != nil || applied.Skipped != 1 || applied.Updated != 0 || applied.Undoable {
		t.Fatalf("apply before asking = %+v (%v)", applied, err)
	}

	fetched, err := svc.Fetch(context.Background(), 1, []uint{escudos.ID, stale.ID})
	if err != nil || fetched.Status != models.NumistaDataStatusOK || fetched.Fetched != 1 || f.client.issueCalls != 1 || f.client.priceCalls != 1 {
		t.Fatalf("fetch = %+v (%v), calls %d/%d", fetched, err, f.client.issueCalls, f.client.priceCalls)
	}
	missing, _ = svc.Suggestions(1, ValueKindMissing)
	if row := missing.Suggestions[0]; row.Status != ValueStatusPrice || row.Price == nil || *row.Price != 2.75 || row.PriceDate == nil {
		t.Fatalf("after asking: %+v", row)
	}
	staleList, err := svc.Suggestions(1, ValueKindStale)
	if err != nil || len(staleList.Suggestions) != 1 || staleList.Suggestions[0].CoinID != stale.ID || staleList.Suggestions[0].Status != ValueStatusPrice || *staleList.Suggestions[0].Price != 1 {
		t.Fatalf("stale = %+v (%v)", staleList, err)
	}

	if missing.DailyUpdates {
		t.Fatal("the daily update is off by default")
	}
	historyOf := func(id uint) int64 {
		var count int64
		f.db.Model(&models.CoinValueHistory{}).Where("coin_id = ?", id).Count(&count)
		return count
	}
	staleHistory := historyOf(stale.ID)
	applied, err := svc.Apply(1, []uint{escudos.ID, stale.ID}, "k1")
	if err != nil || applied.Updated != 1 || applied.Confirmed != 1 || applied.Skipped != 0 || !applied.Undoable {
		t.Fatalf("apply = %+v (%v)", applied, err)
	}
	// Undone: the values, their dates, history and checks as they were.
	if _, err := svc.UndoApply(1, "other"); err != ErrNothingToUndo {
		t.Fatalf("another key: %v", err)
	}
	restored, err := svc.UndoApply(1, "k1")
	if err != nil || restored != 2 {
		t.Fatalf("undo = %d (%v)", restored, err)
	}
	if got := f.load(t, escudos.ID); got.CurrentValue != nil || got.CurrentValueUpdatedAt != nil || historyOf(escudos.ID) != 0 {
		t.Fatalf("escudos after undo = %v %v, history %d", got.CurrentValue, got.CurrentValueUpdatedAt, historyOf(escudos.ID))
	}
	if got := f.load(t, stale.ID); got.CurrentValue == nil || *got.CurrentValue != 1 || got.CurrentValueUpdatedAt == nil || !got.CurrentValueUpdatedAt.Equal(old) || historyOf(stale.ID) != staleHistory {
		t.Fatalf("stale after undo = %v %v", got.CurrentValue, got.CurrentValueUpdatedAt)
	}
	if checks, _ := f.repo.Checks(); len(checks) != 0 {
		t.Fatalf("checks after undo = %+v", checks)
	}
	if _, err := svc.UndoApply(1, "k1"); err != ErrNothingToUndo {
		t.Fatalf("undone once: %v", err)
	}

	applied, err = svc.Apply(1, []uint{escudos.ID, stale.ID}, "")
	if err != nil || applied.Updated != 1 || applied.Confirmed != 1 || applied.Skipped != 0 || applied.Undoable {
		t.Fatalf("apply again = %+v (%v)", applied, err)
	}
	if got := f.load(t, escudos.ID); got.CurrentValue == nil || *got.CurrentValue != 2.75 || got.CurrentValueUpdatedAt == nil {
		t.Fatalf("escudos value = %+v", got.CurrentValue)
	}
	if got := f.load(t, stale.ID); got.CurrentValueUpdatedAt == nil || got.CurrentValueUpdatedAt.Before(recent) {
		t.Fatalf("the same value is now recent: %v", got.CurrentValueUpdatedAt)
	}
	checks, _ := f.repo.Checks()
	if checks[escudos.ID].Status != models.NumistaValueCheckUpdated || checks[stale.ID].Status != models.NumistaValueCheckUnchanged {
		t.Fatalf("checks = %+v", checks)
	}

	// The month's requests nearly spent: Numista is not asked.
	f.usage.base = 1800
	other := f.coin(t, models.Coin{Name: "1967", UserID: 1, Grade: "VF", DateRange: "1967"}, "2933")
	fetched, err = svc.Fetch(context.Background(), 1, []uint{other.ID})
	if err != nil || fetched.Status != models.NumistaDataStatusQuotaLimited || fetched.Fetched != 0 || f.client.priceCalls != 1 {
		t.Fatalf("quota spent = %+v (%v)", fetched, err)
	}
	if list, _ := svc.Suggestions(1, ValueKindMissing); !list.QuotaPaused || list.RequestsLeft == nil || *list.RequestsLeft != 0 {
		t.Fatalf("the list tells the quota is spent: %+v", list)
	}
	if _, err := svc.Suggestions(1, "all"); err != ErrUnknownValueKind {
		t.Fatalf("unknown kind: %v", err)
	}
}
