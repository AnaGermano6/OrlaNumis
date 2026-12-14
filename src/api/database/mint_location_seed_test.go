package database

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupMintLocationSeedDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.AppSetting{}, &models.MintLocation{}, &models.Coin{}, &models.WishlistSearchAlert{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func addMint(t *testing.T, db *gorm.DB, name string, userID *uint) models.MintLocation {
	t.Helper()
	mint := models.MintLocation{
		UserID: userID, DisplayName: name, NormalizedName: models.NormalizeMintLocationName(name),
		Lat: 1, Lng: 1, Aliases: models.StringList{},
	}
	if err := db.Create(&mint).Error; err != nil {
		t.Fatalf("add mint %s: %v", name, err)
	}
	return mint
}

func mintNames(t *testing.T, db *gorm.DB) map[string]bool {
	t.Helper()
	var mints []models.MintLocation
	if err := db.Find(&mints).Error; err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, mint := range mints {
		names[mint.DisplayName] = true
	}
	return names
}

// The ancient mints once seeded for everyone go; a user's own mints, and
// a seeded one a coin or a search alert is linked to, stay.
func TestRemoveSeededAncientMints(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	for _, name := range retiredSeedMints {
		addMint(t, db, name, nil)
	}
	owner := uint(1)
	addMint(t, db, "Rome", &owner)
	addMint(t, db, "Lisboa", nil)
	addMint(t, db, "Nimes", nil)
	var antioch, carthage models.MintLocation
	db.Where("user_id IS NULL AND normalized_name = ?", models.NormalizeMintLocationName("Antioch")).First(&antioch)
	db.Where("user_id IS NULL AND normalized_name = ?", models.NormalizeMintLocationName("Carthage")).First(&carthage)
	if err := db.Create(&models.Coin{Name: "linked", UserID: 1, MintLocationID: &antioch.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.WishlistSearchAlert{UserID: 1, Name: "alert", MintLocationID: &carthage.ID}).Error; err != nil {
		t.Fatal(err)
	}

	if err := removeSeededAncientMints(db); err != nil {
		t.Fatal(err)
	}
	names := mintNames(t, db)
	for _, kept := range []string{"Antioch", "Carthage", "Lisboa", "Nimes"} {
		if !names[kept] {
			t.Errorf("%s was removed", kept)
		}
	}
	for _, gone := range []string{"Athens", "Alexandria", "Trier", "Ephesus"} {
		if names[gone] {
			t.Errorf("%s stayed", gone)
		}
	}
	var romes int64
	db.Model(&models.MintLocation{}).Where("normalized_name = ?", models.NormalizeMintLocationName("Rome")).Count(&romes)
	if romes != 1 {
		t.Errorf("Rome: %d left, want the user's own", romes)
	}
}

func setMintSeedVersion(t *testing.T, db *gorm.DB, version string) {
	t.Helper()
	if err := db.Save(&models.AppSetting{Key: mintLocationSeedVersionKey, Value: version}).Error; err != nil {
		t.Fatal(err)
	}
}

// A new database gets the modern mints, once: one taken away after is not
// put back, and a mint added later with a retired name is left alone.
func TestSeedMintLocationsRunsOnce(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	names := mintNames(t, db)
	if len(names) != len(modernMints) {
		t.Fatalf("%d mints seeded, want %d", len(names), len(modernMints))
	}
	for _, name := range []string{"Imprensa Nacional - Casa da Moeda", "Casa da Moeda Real do Reino Unido", "Casa da Moeda de Paris", "Munique (D)", "Denver (D)"} {
		if !names[name] {
			t.Errorf("%s was not seeded", name)
		}
	}
	var incm models.MintLocation
	db.Where("display_name = ?", "Imprensa Nacional - Casa da Moeda").First(&incm)
	if incm.UserID != nil || incm.Region != "Lisboa, Portugal" || incm.Lat == 0 || len(incm.Aliases) == 0 {
		t.Errorf("INCM seeded as %+v", incm)
	}

	db.Where("display_name = ?", "Casa da Moeda Real do Reino Unido").Delete(&models.MintLocation{})
	addMint(t, db, "Rome", nil)
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	names = mintNames(t, db)
	if names["Casa da Moeda Real do Reino Unido"] {
		t.Error("a mint taken away came back")
	}
	if !names["Rome"] {
		t.Error("a mint added after the seed was removed")
	}
}

// From version 1 the ancient mints go and the modern ones come; from
// version 2 a mint added since with a retired name stays; a modern mint
// already there is not added twice.
func TestSeedMintLocationsFromEarlierVersions(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	for _, name := range retiredSeedMints {
		addMint(t, db, name, nil)
	}
	addMint(t, db, "Imprensa Nacional - Casa da Moeda", nil)
	setMintSeedVersion(t, db, "1")
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	names := mintNames(t, db)
	if names["Athens"] || names["Rome"] {
		t.Error("the ancient mints stayed")
	}
	var incms int64
	db.Model(&models.MintLocation{}).Where("display_name = ?", "Imprensa Nacional - Casa da Moeda").Count(&incms)
	if incms != 1 {
		t.Errorf("INCM: %d, want 1", incms)
	}

	db = setupMintLocationSeedDB(t)
	addMint(t, db, "Rome", nil)
	setMintSeedVersion(t, db, "2")
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	if names := mintNames(t, db); !names["Rome"] || !names["Casa da Moeda Real do Reino Unido"] {
		t.Errorf("from version 2: %v", names)
	}
}

// The seeded mints find the coins of the collection: by Numista's names,
// with or without the mint mark, and by a German or American mint mark.
func TestSeededMintsLinkTheCoins(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	coins := map[string][2]string{
		"Imprensa Nacional - Casa da Moeda":     {"Imprensa Nacional - Casa da Moeda (incm)", "Portugal"},
		"Casa da Moeda Real do Reino Unido":     {"Royal Mint", "Cabo Verde"},
		"Casa da Moeda de Londres (Tower Hill)": {"Royal Mint (Tower Hill)", "Irlanda"},
		"Casa da Moeda Húngara":                 {"Casa da moeda húngara (BP.)", "Hungria"},
		"Casa da Moeda da Polónia":              {"Casa da Moeda da Polônia (MW)", "Polónia"},
		"Casa da Moeda de Espanha":              {"Royal Mint of Madrid (M)", "Espanha"},
		"Casa da Moeda da Áustria":              {"Austrian Mint", "Áustria"},
		"Roma":                                  {"Roma (R)", "San Marino"},
		"Porto":                                 {"Porto (PPPP)", "Portugal"},
		"Argel":                                 {"Algiers", "Argélia"},
		"Munique (D)":                           {"D", "Alemanha"},
		"Hamburgo (J)":                          {"J", "Alemanha"},
		"Denver (D)":                            {"D", "Estados Unidos da América"},
		"Filadélfia (P)":                        {"P", "Estados Unidos da América"},
		"Beaumont-le-Roger (B)":                 {"B", "França"},
		"Birmingham (Heaton)":                   {"BI", "Itália"},
		"Casa da Moeda de São Petersburgo":      {"L", "Rússia"},
		"Casa da Moeda de Moscovo":              {"ММД", "Rússia"},
		"Casa da Moeda da Roménia":              {"State Mint", "Roménia"},
		"Casa da Moeda da Macedónia do Norte":   {"Fabrika Suvenir", "Macedónia do Norte"},
	}
	ids := map[uint]string{}
	for want, coin := range coins {
		saved := models.Coin{Name: want, UserID: 1, Mint: coin[0], Country: coin[1]}
		if err := db.Create(&saved).Error; err != nil {
			t.Fatal(err)
		}
		ids[saved.ID] = want
	}
	if err := backfillCoinMintLocations(db); err != nil {
		t.Fatal(err)
	}
	for id, want := range ids {
		var coin models.Coin
		db.Preload("MintLocation").First(&coin, id)
		if coin.MintLocation == nil || coin.MintLocation.DisplayName != want {
			t.Errorf("%q (%s): linked to %+v, want %s", coin.Mint, coin.Country, coin.MintLocation, want)
		}
	}
}

// The argentine "B", by the Royal Mint's city.
func TestSeededMintsLinkAnArgentineB(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	coin := models.Coin{Name: "1 peso 1995 B", UserID: 1, Mint: "B", Country: "Argentina"}
	if err := db.Create(&coin).Error; err != nil {
		t.Fatal(err)
	}
	if err := backfillCoinMintLocations(db); err != nil {
		t.Fatal(err)
	}
	db.Preload("MintLocation").First(&coin, coin.ID)
	if coin.MintLocation == nil || coin.MintLocation.DisplayName != "Casa da Moeda Real do Reino Unido" {
		t.Errorf("linked to %+v", coin.MintLocation)
	}
}

// From version 3 the mints named in English or Spanish take their
// Portuguese names, keep the old ones as aliases and the coins linked to
// them; only the mints version 4 brings are added, so one taken away since
// is not put back; a user's own mint is not touched.
func TestSeedMintLocationsFromVersion3(t *testing.T) {
	db := setupMintLocationSeedDB(t)
	austrian := addMint(t, db, "Austrian Mint", nil)
	db.Model(&austrian).Update("aliases", models.StringList{"Münze Österreich", "Viena"})
	addMint(t, db, "Mexican Mint", nil)
	owner := uint(1)
	own := addMint(t, db, "Irish Mint", &owner)
	coin := models.Coin{Name: "1 euro", UserID: 1, Mint: "Austrian Mint", MintLocationID: &austrian.ID}
	if err := db.Create(&coin).Error; err != nil {
		t.Fatal(err)
	}
	setMintSeedVersion(t, db, "3")

	if err := seedMintLocations(db); err != nil {
		t.Fatal(err)
	}
	var renamed models.MintLocation
	db.First(&renamed, austrian.ID)
	if renamed.DisplayName != "Casa da Moeda da Áustria" || renamed.NormalizedName != models.NormalizeMintLocationName("Casa da Moeda da Áustria") {
		t.Errorf("renamed to %q (%q)", renamed.DisplayName, renamed.NormalizedName)
	}
	aliases := map[string]bool{}
	for _, alias := range renamed.Aliases {
		aliases[alias] = true
	}
	for _, alias := range []string{"Austrian Mint", "Münze Österreich", "Viena", "Vienna", "Wien"} {
		if !aliases[alias] {
			t.Errorf("alias %q missing: %v", alias, renamed.Aliases)
		}
	}
	if len(renamed.Aliases) != 5 {
		t.Errorf("aliases %v, want 5 and no repeats", renamed.Aliases)
	}
	db.First(&coin, coin.ID)
	if coin.MintLocationID == nil || *coin.MintLocationID != austrian.ID {
		t.Errorf("the coin lost its mint: %v", coin.MintLocationID)
	}
	var mine models.MintLocation
	db.First(&mine, own.ID)
	if mine.DisplayName != "Irish Mint" {
		t.Errorf("a user's own mint renamed to %q", mine.DisplayName)
	}
	names := mintNames(t, db)
	if !names["Casa da Moeda do México"] || names["Mexican Mint"] {
		t.Errorf("Mexican Mint not renamed: %v", names)
	}
	if names["Casa da Moeda Real do Reino Unido"] || names["Casa da Moeda de Paris"] {
		t.Error("a mint not there at version 3 was put back")
	}
	for name := range mintsNewIn4 {
		if !names[name] {
			t.Errorf("%s was not added", name)
		}
	}
}

// Each translated mint is seeded by its new name with its old one among its
// aliases; each mint version 4 adds is seeded; no two seeded mints share a
// name.
func TestSeededMintNames(t *testing.T) {
	seeded := map[string]seededMint{}
	for _, mint := range modernMints {
		key := models.NormalizeMintLocationName(mint.name)
		if _, twice := seeded[key]; twice {
			t.Errorf("%s seeded twice", mint.name)
		}
		seeded[key] = mint
	}
	for old, name := range repository.TranslatedSeedMints {
		mint, ok := seeded[models.NormalizeMintLocationName(name)]
		if !ok {
			t.Errorf("%s (for %s) is not seeded", name, old)
			continue
		}
		found := false
		for _, alias := range mint.aliases {
			found = found || alias == old
		}
		if !found {
			t.Errorf("%s: %q is not among its aliases", name, old)
		}
	}
	for name := range mintsNewIn4 {
		if _, ok := seeded[models.NormalizeMintLocationName(name)]; !ok {
			t.Errorf("%s is not seeded", name)
		}
	}
}
