package repository

import (
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

func TestMintSpellingKey(t *testing.T) {
	same := [][2]string{
		{"Imprensa Nacional - Casa da Moeda (INCM)", "imprensa nacional – casa da moeda"},
		{"Casa da moeda húngara (BP.)", "Casa da Moeda Húngara"},
		{"Casa da Moeda da Polônia (MW)", "Casa da Moeda da Polónia"},
		{"Porto (PPPP)", "porto"},
		{"Pretória", "Pretoria"},
	}
	for _, pair := range same {
		if mintSpellingKey(pair[0]) != mintSpellingKey(pair[1]) {
			t.Errorf("%q and %q are not one mint", pair[0], pair[1])
		}
	}
	apart := [][2]string{
		{"Royal Mint (Tower Hill)", "Royal Mint"},
		{"D", "A"},
	}
	for _, pair := range apart {
		if mintSpellingKey(pair[0]) == mintSpellingKey(pair[1]) {
			t.Errorf("%q and %q are one mint", pair[0], pair[1])
		}
	}
	if got := mintSpellingKey("(A)"); got != "a" {
		t.Errorf("a mint mark alone: key %q", got)
	}
}

// Each mint ends up written the way most of a user's coins write it; other
// users are their own.
func TestUnifyMintSpellings(t *testing.T) {
	db := setupTestDB(t)
	old := time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC)
	add := func(userID uint, mint string) uint {
		coin := models.Coin{Name: mint, UserID: userID, Mint: mint}
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
		db.Model(&coin).UpdateColumn("updated_at", old)
		return coin.ID
	}
	for range 3 {
		add(1, "Imprensa Nacional - Casa da Moeda")
	}
	incm := add(1, "Imprensa Nacional - Casa da Moeda (INCM)")
	lower := add(1, "Imprensa Nacional - Casa da Moeda (incm)")
	tower := add(1, "Royal Mint (Tower Hill)")
	add(1, "Royal Mint")
	other := add(2, "Imprensa Nacional - Casa da Moeda (INCM)")

	changed, err := NewCoinRepository(db).UnifyMintSpellings()
	if err != nil {
		t.Fatal(err)
	}
	if changed != 2 {
		t.Fatalf("changed %d coins, want 2", changed)
	}
	written := func(id uint) string {
		var coin models.Coin
		db.First(&coin, id)
		if !coin.UpdatedAt.Equal(old) {
			t.Fatalf("coin %d update time changed", id)
		}
		return coin.Mint
	}
	for id, want := range map[uint]string{
		incm:  "Imprensa Nacional - Casa da Moeda",
		lower: "Imprensa Nacional - Casa da Moeda",
		tower: "Royal Mint (Tower Hill)",
		other: "Imprensa Nacional - Casa da Moeda (INCM)",
	} {
		if got := written(id); got != want {
			t.Errorf("coin %d: %q, want %q", id, got, want)
		}
	}
}

func addMintLocation(t *testing.T, repo *CoinRepository, name string, userID *uint, aliases ...string) uint {
	t.Helper()
	location := models.MintLocation{
		UserID: userID, DisplayName: name, NormalizedName: models.NormalizeMintLocationName(name),
		Lat: 1, Lng: 1, Aliases: models.StringList(aliases),
	}
	if err := repo.db.Create(&location).Error; err != nil {
		t.Fatal(err)
	}
	return location.ID
}

// A coin saved with a mint written and no mint location is linked to the one
// its mint names, by name, alias, name without the mint mark in brackets, or
// by the mint mark alone on a German or American coin; the user's own mint
// first, never another user's; a mint location picked stays.
func TestSavedCoinsAreLinkedToTheirMint(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	incm := addMintLocation(t, repo, "Imprensa Nacional - Casa da Moeda", nil, "INCM", "Lisboa")
	munich := addMintLocation(t, repo, "Munique (D)", nil, "Munich")
	denver := addMintLocation(t, repo, "Denver (D)", nil, "Denver")
	pretoria := addMintLocation(t, repo, "Pretória", nil)
	owner := uint(2)
	ownLisbon := addMintLocation(t, repo, "Lisboa", &owner)
	stranger := uint(3)
	addMintLocation(t, repo, "Kremnica", &stranger)

	created := func(userID uint, mint, country string, location *uint) *uint {
		t.Helper()
		coin := &models.Coin{Name: "new", UserID: userID, Mint: mint, Country: country, MintLocationID: location}
		if err := repo.Create(coin); err != nil {
			t.Fatal(err)
		}
		var saved models.Coin
		db.First(&saved, coin.ID)
		return saved.MintLocationID
	}
	is := func(what string, got *uint, want uint) {
		t.Helper()
		if want == 0 && got != nil {
			t.Errorf("%s: linked to %d, want none", what, *got)
		}
		if want != 0 && (got == nil || *got != want) {
			t.Errorf("%s: linked to %v, want %d", what, got, want)
		}
	}
	is("by name", created(1, "Imprensa Nacional - Casa da Moeda", "Portugal", nil), incm)
	is("by name with a mint mark", created(1, "Imprensa Nacional - Casa da Moeda (incm)", "Portugal", nil), incm)
	is("by alias", created(1, "INCM", "Portugal", nil), incm)
	is("without accents", created(1, "Pretoria", "África do Sul", nil), pretoria)
	is("a German D", created(1, "D", "Alemanha", nil), munich)
	is("an American D", created(1, "D", "Estados Unidos da América", nil), denver)
	is("a letter elsewhere", created(1, "B", "França", nil), 0)
	bern := addMintLocation(t, repo, "Berna", nil, "Bern")
	is("a Swiss B", created(1, "B", "Suíça", nil), bern)
	is("the user's own first", created(2, "Lisboa", "Portugal", nil), ownLisbon)
	is("never another user's", created(1, "Kremnica", "Eslováquia", nil), 0)
	is("a mint location picked", created(1, "INCM", "Portugal", &denver), denver)

	// Editing: a mint written with no mint location is linked; one picked stays.
	coin := &models.Coin{Name: "edited", UserID: 1, Country: "Portugal"}
	if err := db.Create(coin).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(coin, &models.Coin{Mint: "Imprensa Nacional - Casa da Moeda (INCM)"}, "Mint", "MintLocationID"); err != nil {
		t.Fatal(err)
	}
	is("edited", coin.MintLocationID, incm)
	if coin.Mint != "Imprensa Nacional - Casa da Moeda" {
		t.Errorf("edited: mint written %q", coin.Mint)
	}
	if err := repo.Update(coin, &models.Coin{Mint: "Denver (D)", MintLocationID: &denver}, "Mint", "MintLocationID"); err != nil {
		t.Fatal(err)
	}
	is("picked on edit", coin.MintLocationID, denver)
	if err := repo.Update(coin, &models.Coin{Mint: "", MintLocationID: nil}, "Mint", "MintLocationID"); err != nil {
		t.Fatal(err)
	}
	is("unknown on edit", coin.MintLocationID, 0)
}

// The coins saved before are linked once, the same way.
func TestLinkMintLocations(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	hamburg := addMintLocation(t, repo, "Hamburgo (J)", nil, "Hamburg")
	paris := addMintLocation(t, repo, "Casa da Moeda de Paris", nil, "Monnaie de Paris")
	picked := addMintLocation(t, repo, "Pessac", nil)
	add := func(mint, country string, location *uint) uint {
		coin := models.Coin{Name: mint, UserID: 1, Mint: mint, Country: country, MintLocationID: location}
		if err := db.Create(&coin).Error; err != nil {
			t.Fatal(err)
		}
		return coin.ID
	}
	j := add("J", "Alemanha", nil)
	a := add("Casa da Moeda de Paris (A)", "Indochina Francesa", nil)
	kept := add("Casa da Moeda de Paris", "França", &picked)
	none := add("State Mint", "Roménia", nil)

	linked, err := repo.LinkMintLocations()
	if err != nil {
		t.Fatal(err)
	}
	if linked != 2 {
		t.Fatalf("linked %d coins, want 2", linked)
	}
	for id, want := range map[uint]uint{j: hamburg, a: paris, kept: picked, none: 0} {
		var coin models.Coin
		db.First(&coin, id)
		got := uint(0)
		if coin.MintLocationID != nil {
			got = *coin.MintLocationID
		}
		if got != want {
			t.Errorf("coin %d (%s): linked to %d, want %d", id, coin.Mint, got, want)
		}
	}
}
