package repository

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

// A mint is found by its name or alias, or by a country's mark alone ("B" on
// a Swiss coin), and written as most of the user's items write it, or by
// its Portuguese name.
func TestMintNames(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	incm := addMintLocation(t, repo, "Imprensa Nacional - Casa da Moeda", nil, "INCM", "Lisboa")
	bern := addMintLocation(t, repo, "Berna", nil, "Swissmint", "Bern")
	for _, coin := range []*models.Coin{
		{Name: "a", UserID: 1, Mint: "Imprensa Nacional - Casa da Moeda"},
		{Name: "b", UserID: 1, Mint: "Imprensa Nacional - Casa da Moeda"},
		{Name: "c", UserID: 1, Mint: "imprensa nacional – casa da moeda (INCM)"},
		{Name: "d", UserID: 2, Mint: "IMPRENSA NACIONAL CASA DA MOEDA"},
	} {
		if err := db.Create(coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	names, err := repo.MintNames(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		text, country string
		want          uint
	}{
		{"INCM", "Portugal", incm},
		{"B", "Suíça", bern},
		{"B", "França", 0},
		{"Pobjoy Mint", "Ilha de Man", 0},
	} {
		location, ok := names.Location(c.text, c.country)
		if (c.want == 0 && ok) || (c.want != 0 && location.ID != c.want) {
			t.Errorf("Location(%q, %q) = %d %v, want %d", c.text, c.country, location.ID, ok, c.want)
		}
	}
	for written, want := range map[string]string{
		"IMPRENSA NACIONAL - CASA DA MOEDA": "Imprensa Nacional - Casa da Moeda",
		"Royal Mint":                        "Casa da Moeda Real do Reino Unido",
		"  Pobjoy   Mint ":                  "Pobjoy Mint",
	} {
		if got := names.Written(written); got != want {
			t.Errorf("Written(%q) = %q, want %q", written, got, want)
		}
	}
	if !SameMint("Imprensa Nacional - Casa da Moeda (INCM)", "imprensa nacional – casa da moeda") || SameMint("Royal Mint (Tower Hill)", "Royal Mint") {
		t.Error("SameMint")
	}
}

// The coins without a mint are the collection's, not the wishlist's nor the
// banknotes, with their references.
func TestCoinRepository_ListWithoutMint(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	for _, coin := range []*models.Coin{
		{Name: "no mint", UserID: 1, References: []models.CoinReference{{Catalog: "Numista", Number: "22490"}}},
		{Name: "blank mint", UserID: 1, Mint: "  "},
		{Name: "minted", UserID: 1, Mint: "Berna"},
		{Name: "wanted", UserID: 1, IsWishlist: true},
		{Name: "note", UserID: 1, Kind: models.CoinKindBanknote},
		{Name: "another's", UserID: 2},
	} {
		if err := db.Create(coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	coins, err := repo.ListWithoutMint(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(coins) != 2 || coins[0].Name != "no mint" || coins[1].Name != "blank mint" || len(coins[0].References) != 1 {
		t.Fatalf("listed %+v", coins)
	}
}

// A mint set in bulk links each coin to the mint location it names in its
// country; taken off, the link goes too. Another user's coin is left alone.
func TestCoinRepository_BulkSetMint(t *testing.T) {
	db := setupTestDB(t)
	repo := NewCoinRepository(db)
	bern := addMintLocation(t, repo, "Berna", nil, "Bern")
	swiss := &models.Coin{Name: "franc", UserID: 1, Country: "Suíça"}
	french := &models.Coin{Name: "franc", UserID: 1, Country: "França"}
	other := &models.Coin{Name: "franc", UserID: 2, Country: "Suíça"}
	for _, coin := range []*models.Coin{swiss, french, other} {
		if err := db.Create(coin).Error; err != nil {
			t.Fatal(err)
		}
	}
	ids := []uint{swiss.ID, french.ID, other.ID}
	read := func(id uint) models.Coin {
		var coin models.Coin
		db.First(&coin, id)
		return coin
	}
	if affected, err := repo.BulkSetColumn(ids, 1, "mint", "B"); err != nil || affected != 2 {
		t.Fatalf("set %d, %v", affected, err)
	}
	if coin := read(swiss.ID); coin.Mint != "B" || coin.MintLocationID == nil || *coin.MintLocationID != bern {
		t.Errorf("Swiss coin: %q %v", coin.Mint, coin.MintLocationID)
	}
	if coin := read(french.ID); coin.Mint != "B" || coin.MintLocationID != nil {
		t.Errorf("French coin: %q %v", coin.Mint, coin.MintLocationID)
	}
	if coin := read(other.ID); coin.Mint != "" {
		t.Errorf("another user's coin: %q", coin.Mint)
	}
	if affected, _ := repo.BulkSetColumn(ids, 1, "mint", "B"); affected != 0 {
		t.Errorf("set again: %d", affected)
	}
	values, err := repo.BulkColumnValues(ids, 1, "mint")
	if err != nil || values[swiss.ID] != "B" || len(values) != 2 {
		t.Errorf("values %v, %v", values, err)
	}
	if affected, err := repo.BulkSetColumn([]uint{swiss.ID}, 1, "mint", ""); err != nil || affected != 1 {
		t.Fatalf("taken off %d, %v", affected, err)
	}
	if coin := read(swiss.ID); coin.Mint != "" || coin.MintLocationID != nil {
		t.Errorf("taken off: %q %v", coin.Mint, coin.MintLocationID)
	}
}
