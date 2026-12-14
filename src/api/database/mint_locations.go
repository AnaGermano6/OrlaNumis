package database

import (
	"log"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
	"gorm.io/gorm"
)

const mintLocationSeedVersionKey = "MintLocationSeedVersion"

// currentMintLocationSeedVersion is the version of the mints everyone has:
// 1 seeded ancient mints, 2 took them away, 3 seeds the modern mints coins
// and banknotes are struck at today, 4 names them in Portuguese and adds the
// mints of a few countries' mint marks.
const currentMintLocationSeedVersion = "4"

// retiredSeedMints are the ancient mints (Rome, Antioch, Alexandria…) the app
// once seeded for everyone, from its time as an ancient-coin catalogue.
var retiredSeedMints = []string{
	"Rome", "Athens", "Constantinople", "Alexandria", "Antioch", "Syracuse", "Trier", "Lugdunum", "Siscia",
	"Nicomedia", "Cyzicus", "Carthage", "Thessalonica", "Heraclea", "Aquileia", "Arelate", "Ephesus",
}

// seededMint is a mint everyone has, on the map at its city. Its aliases are
// the other names coins write it by (Numista's in Portuguese and English,
// the mint's own, its city's), so a coin's mint text finds it.
type seededMint struct {
	name     string
	region   string
	lat, lng float64
	aliases  []string
}

// modernMints are the mints seeded for everyone: the ones coins of the
// common countries are struck at, and the German and American cities a
// mint mark alone names (see repository.mintMarkCities). The collection
// map's built-in mints (src/web/src/utils/modernMints.ts) are the same.
var modernMints = []seededMint{
	{"Imprensa Nacional - Casa da Moeda", "Lisboa, Portugal", 38.7187, -9.1531, []string{"INCM", "Imprensa Nacional-Casa da Moeda", "Casa da Moeda de Lisboa", "Lisboa", "Lisbon", "Lisbon Mint", "Portuguese Mint"}},
	{"Porto", "Porto, Portugal", 41.1496, -8.6110, []string{"Casa da Moeda do Porto", "Oporto", "Porto Mint"}},
	{"Casa da Moeda Real do Reino Unido", "Llantrisant, Reino Unido", 51.5450, -3.3870, []string{"Royal Mint", "The Royal Mint", "Royal Mint (Llantrisant)", "Llantrisant"}},
	{"Casa da Moeda de Londres (Tower Hill)", "Londres, Reino Unido", 51.5099, -0.0728, []string{"Royal Mint (Tower Hill)", "Tower Hill", "Tower Mint", "Londres", "London"}},
	{"Birmingham (Heaton)", "Birmingham, Reino Unido", 52.4862, -1.8904, []string{"Heaton", "Ralph Heaton & Sons", "Birmingham Mint", "The Mint, Birmingham", "Birmingham"}},
	{"Casa da Moeda de Paris", "Paris, França", 48.8566, 2.3390, []string{"Monnaie de Paris", "Paris Mint", "Paris", "Pessac"}},
	{"Beaumont-le-Roger (B)", "Beaumont-le-Roger, França", 49.0828, 0.7797, []string{"Monnaie de Paris (Beaumont-le-Roger)", "Établissement monétaire de Beaumont-le-Roger", "Beaumont-le-Roger"}},
	{"Casa da Moeda Real da Bélgica", "Bruxelas, Bélgica", 50.8503, 4.3517, []string{"Royal Mint of Belgium", "Monnaie royale de Belgique", "Koninklijke Munt van België", "Bruxelas", "Brussels", "Bruxelles"}},
	{"Casa da Moeda Real dos Países Baixos", "Utrecht, Países Baixos", 52.0907, 5.1214, []string{"Royal Dutch Mint", "Koninklijke Nederlandse Munt", "KNM", "Casa da Moeda dos Países Baixos", "Utrecht", "Houten"}},
	{"Casa da Moeda da Áustria", "Viena, Áustria", 48.2016, 16.3795, []string{"Austrian Mint", "Münze Österreich", "Viena", "Vienna", "Wien"}},
	{"Casa da Moeda de Espanha", "Madrid, Espanha", 40.4237, -3.6727, []string{"Royal Mint of Madrid", "Fábrica Nacional de Moneda y Timbre", "FNMT", "Real Casa de la Moneda", "Casa da Moeda de Madrid", "Madrid"}},
	{"Roma", "Roma, Itália", 41.8935, 12.5060, []string{"Istituto Poligrafico e Zecca dello Stato", "IPZS", "Zecca di Roma", "Rome"}},
	{"Casa da Moeda da Croácia", "Sveta Nedelja, Croácia", 45.7975, 15.7800, []string{"Croatian Mint", "Hrvatska kovnica novca", "Zagreb"}},
	{"Kremnica", "Kremnica, Eslováquia", 48.7047, 18.9183, []string{"Mincovňa Kremnica", "Kremnica Mint", "Casa da Moeda de Kremnica"}},
	{"Casa da Moeda da Lituânia", "Vilnius, Lituânia", 54.6872, 25.2797, []string{"Lithuanian Mint", "Lietuvos monetų kalykla", "LMK", "Vilnius"}},
	{"Berna", "Berna, Suíça", 46.9480, 7.4474, []string{"Swissmint", "Eidgenössische Münzstätte", "Bern", "Berne"}},
	{"Casa da Moeda da Finlândia", "Vantaa, Finlândia", 60.2934, 25.0378, []string{"Mint of Finland", "Suomen Rahapaja", "Rahapaja", "Vantaa"}},
	{"Casa da Moeda Nacional do Banco da Grécia", "Atenas, Grécia", 37.9838, 23.7275, []string{"Bank of Greece", "Banco da Grécia", "Atenas"}},
	{"Casa da Moeda Húngara", "Budapeste, Hungria", 47.4979, 19.0402, []string{"Hungarian Mint", "Magyar Pénzverő", "Budapeste", "Budapest"}},
	{"Casa da Moeda da Polónia", "Varsóvia, Polónia", 52.2297, 21.0122, []string{"Casa da Moeda da Polônia", "Mennica Polska", "Polish Mint", "Varsóvia", "Warsaw"}},
	{"Casa da Moeda da Bulgária", "Sófia, Bulgária", 42.6977, 23.3219, []string{"Bulgarian Mint", "Sófia", "Sofia"}},
	{"Casa da Moeda da Roménia", "Bucareste, Roménia", 44.4268, 26.1025, []string{"Monetăria Statului", "Monetaria Statului", "Romanian Mint", "Bucareste", "Bucharest", "București"}},
	{"Casa da Moeda da Macedónia do Norte", "Samokov, Macedónia do Norte", 41.6833, 21.1500, []string{"Fabrika Suvenir", "Fabrika Suvenir Samokov", "Samokov"}},
	{"Casa da Moeda de São Petersburgo", "São Petersburgo, Rússia", 59.9500, 30.3167, []string{"Saint Petersburg Mint", "St. Petersburg Mint", "Leningrad Mint", "São Petersburgo", "Saint Petersburg", "Leninegrado", "Leningrado", "Leningrad"}},
	{"Casa da Moeda de Moscovo", "Moscovo, Rússia", 55.7558, 37.6173, []string{"Moscow Mint", "Moscovo", "Moscou", "Moscow"}},
	{"Casa da Moeda do Brasil", "Rio de Janeiro, Brasil", -22.9068, -43.1729, []string{"Brazilian Mint", "Rio de Janeiro"}},
	{"Casa da Moeda do México", "Cidade do México, México", 19.4326, -99.1332, []string{"Mexican Mint", "Casa de Moneda de México", "Cidade do México", "Mexico City"}},
	{"Casa da Moeda do Chile", "Santiago, Chile", -33.4489, -70.6693, []string{"Casa de Moneda de Chile", "Chilean Mint"}},
	{"Lima", "Lima, Peru", -12.0464, -77.0428, []string{"Casa Nacional de Moneda", "Casa da Moeda do Peru"}},
	{"Casa da Moeda da Colômbia", "Ibagué, Colômbia", 4.4389, -75.2322, []string{"Fábrica de Moneda de Ibagué", "Ibagué"}},
	{"Casa da Moeda Real do Canadá (Winnipeg)", "Winnipeg, Canadá", 49.8519, -97.0551, []string{"Royal Canadian Mint of Winnipeg", "Royal Canadian Mint (Winnipeg)", "Winnipeg"}},
	{"Casa da Moeda Real do Canadá (Ottawa)", "Ottawa, Canadá", 45.4300, -75.7000, []string{"Royal Canadian Mint", "Royal Canadian Mint (Ottawa)", "Ottawa"}},
	{"Casa da Moeda Real da Austrália", "Camberra, Austrália", -35.3120, 149.1290, []string{"Royal Australian Mint", "Camberra", "Canberra"}},
	{"Casa da Moeda do Japão", "Osaka, Japão", 34.6997, 135.5206, []string{"Japan Mint", "Osaka", "Osaca"}},
	{"Shah Alam", "Shah Alam, Malásia", 3.0733, 101.5185, []string{"Royal Mint of Malaysia", "Bank Negara Malaysia Mint", "Kilang Wang Bank Negara"}},
	{"Casa da Moeda da Indonésia", "Karawang, Indonésia", -6.3227, 107.3376, []string{"Perum Peruri", "Peruri"}},
	{"Casa da Moeda das Filipinas", "Quezon City, Filipinas", 14.6760, 121.0437, []string{"BSP Security Plant Complex", "Bangko Sentral ng Pilipinas"}},
	{"Lahore", "Lahore, Paquistão", 31.5204, 74.3587, []string{"Pakistan Mint"}},
	{"Casa da Moeda do Egito", "Cairo, Egito", 30.0444, 31.2357, []string{"Egyptian Mint Authority", "Egyptian Mint", "Cairo"}},
	{"Argel", "Argel, Argélia", 36.7538, 3.0588, []string{"Algiers", "Alger"}},
	{"Pretória", "Pretória, África do Sul", -25.7479, 28.2293, []string{"South African Mint", "Pretoria"}},
	{"Casa da Moeda da Irlanda", "Dublin, Irlanda", 53.3498, -6.2603, []string{"Irish Mint", "Central Bank of Ireland", "Dublin"}},
	{"Belgrado", "Belgrado, Sérvia", 44.7866, 20.4489, []string{"Belgrade", "Topčider"}},
	{"Constantinopla", "Istambul, Turquia", 41.0082, 28.9784, []string{"Kostantiniyye", "Istambul", "Istanbul"}},
	{"Berlim (A)", "Berlim, Alemanha", 52.5200, 13.4050, []string{"Staatliche Münze Berlin", "Berlim", "Berlin"}},
	{"Munique (D)", "Munique, Alemanha", 48.1351, 11.5820, []string{"Bayerisches Hauptmünzamt", "Munique", "Munich", "München"}},
	{"Estugarda (F)", "Estugarda, Alemanha", 48.7758, 9.1829, []string{"Staatliche Münzen Baden-Württemberg", "Estugarda", "Stuttgart"}},
	{"Karlsruhe (G)", "Karlsruhe, Alemanha", 49.0069, 8.4037, []string{"Karlsruhe"}},
	{"Hamburgo (J)", "Hamburgo, Alemanha", 53.5511, 9.9937, []string{"Hamburgische Münze", "Hamburgo", "Hamburg"}},
	{"Filadélfia (P)", "Filadélfia, Estados Unidos", 39.9526, -75.1652, []string{"Philadelphia Mint", "Filadélfia", "Philadelphia"}},
	{"Denver (D)", "Denver, Estados Unidos", 39.7392, -104.9903, []string{"Denver Mint", "Denver"}},
	{"São Francisco (S)", "São Francisco, Estados Unidos", 37.7749, -122.4194, []string{"San Francisco Mint", "São Francisco", "San Francisco"}},
	{"West Point (W)", "West Point, Estados Unidos", 41.3915, -73.9560, []string{"West Point Mint", "West Point"}},
}

// mintsNewIn4 are the mints version 4 adds, for the coins a mint mark or a
// name only their country gives (a French "B", an Italian "BI", a Russian
// "L", a Romanian "State Mint"). From version 3 only these are added, so a
// mint taken away since is not put back.
var mintsNewIn4 = map[string]bool{
	"Birmingham (Heaton)":                 true,
	"Beaumont-le-Roger (B)":               true,
	"Casa da Moeda da Roménia":            true,
	"Casa da Moeda da Macedónia do Norte": true,
	"Casa da Moeda de São Petersburgo":    true,
	"Casa da Moeda de Moscovo":            true,
}

// seedMintLocations brings the mints everyone has to the current version,
// once: it takes away the ancient mints version 1 seeded (one a coin or a
// wishlist search alert is linked to stays, so nothing loses its mint),
// names the ones version 3 named in English or Spanish in Portuguese, and
// adds the modern ones that are not there yet (from version 3, the ones
// version 4 brings). The mints users made themselves are never touched.
func seedMintLocations(db *gorm.DB) error {
	var marker models.AppSetting
	err := db.First(&marker, "key = ?", mintLocationSeedVersionKey).Error
	if err == nil && marker.Value == currentMintLocationSeedVersion {
		return nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if marker.Value == "" || marker.Value == "1" {
			if err := removeSeededAncientMints(tx); err != nil {
				return err
			}
		}
		if err := translateSeededMints(tx); err != nil {
			return err
		}
		added := 0
		for _, mint := range modernMints {
			if marker.Value == "3" && !mintsNewIn4[mint.name] {
				continue
			}
			normalized := models.NormalizeMintLocationName(mint.name)
			var existing int64
			if err := tx.Model(&models.MintLocation{}).Where("user_id IS NULL AND normalized_name = ?", normalized).Count(&existing).Error; err != nil {
				return err
			}
			if existing > 0 {
				continue
			}
			location := models.MintLocation{
				DisplayName:    mint.name,
				NormalizedName: normalized,
				Lat:            mint.lat,
				Lng:            mint.lng,
				Region:         mint.region,
				Aliases:        models.StringList(mint.aliases),
			}
			if err := tx.Create(&location).Error; err != nil {
				return err
			}
			added++
		}
		if added > 0 {
			log.Printf("[INFO] [database] Modern mints added to the map: %d", added)
		}
		return tx.Save(&models.AppSetting{Key: mintLocationSeedVersionKey, Value: currentMintLocationSeedVersion}).Error
	})
}

// translateSeededMints writes the mints everyone has by the names this
// version gives them: one seeded by its old English or Spanish name
// (repository.TranslatedSeedMints) takes its Portuguese one, and each
// seeded mint gets the aliases it lacks, its old name among them, so a coin
// that writes it still finds it. A mint a user made is not touched, nor one
// whose new name a mint everyone has already has.
func translateSeededMints(tx *gorm.DB) error {
	formerNames := map[string][]string{}
	for old, name := range repository.TranslatedSeedMints {
		formerNames[name] = append(formerNames[name], models.NormalizeMintLocationName(old))
	}
	renamed := 0
	for _, mint := range modernMints {
		normalized := models.NormalizeMintLocationName(mint.name)
		var found []models.MintLocation
		names := append([]string{normalized}, formerNames[mint.name]...)
		if err := tx.Where("user_id IS NULL AND normalized_name IN ?", names).Order("id").Find(&found).Error; err != nil {
			return err
		}
		if len(found) == 0 {
			continue
		}
		location := found[0]
		for _, candidate := range found {
			if candidate.NormalizedName == normalized {
				location = candidate
			}
		}
		changed := false
		if location.NormalizedName != normalized {
			location.Aliases = append(location.Aliases, location.DisplayName)
			location.DisplayName, location.NormalizedName = mint.name, normalized
			changed = true
			renamed++
		}
		known := map[string]bool{normalized: true}
		for _, alias := range location.Aliases {
			known[models.NormalizeMintLocationName(alias)] = true
		}
		for _, alias := range mint.aliases {
			if key := models.NormalizeMintLocationName(alias); !known[key] {
				location.Aliases = append(location.Aliases, alias)
				known[key] = true
				changed = true
			}
		}
		if !changed {
			continue
		}
		if err := tx.Model(&models.MintLocation{}).Where("id = ?", location.ID).Updates(map[string]any{
			"display_name":    location.DisplayName,
			"normalized_name": location.NormalizedName,
			"aliases":         location.Aliases,
		}).Error; err != nil {
			return err
		}
	}
	if renamed > 0 {
		log.Printf("[INFO] [database] Mints everyone has named in Portuguese: %d", renamed)
	}
	return nil
}

func removeSeededAncientMints(tx *gorm.DB) error {
	names := make([]string, 0, len(retiredSeedMints))
	for _, name := range retiredSeedMints {
		names = append(names, models.NormalizeMintLocationName(name))
	}
	coinMints := tx.Model(&models.Coin{}).Select("mint_location_id").Where("mint_location_id IS NOT NULL")
	alertMints := tx.Model(&models.WishlistSearchAlert{}).Select("mint_location_id").Where("mint_location_id IS NOT NULL")
	result := tx.Where("user_id IS NULL AND normalized_name IN ? AND id NOT IN (?) AND id NOT IN (?)", names, coinMints, alertMints).
		Delete(&models.MintLocation{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		log.Printf("[INFO] [database] Ancient mints seeded by earlier versions removed: %d", result.RowsAffected)
	}
	return nil
}

const coinMintLocationBackfillVersionKey = "CoinMintLocationBackfillVersion"

// currentCoinMintLocationBackfillVersion is 2 since a mint is also found by
// its name without the mint mark in brackets, without accents, or by the
// mint mark alone on a German or American coin (1 matched the exact name),
// and 3 since the marks of a few more countries name one (a French "B", an
// Italian "BI", a Russian "L") and the mints for them are seeded.
const currentCoinMintLocationBackfillVersion = "3"

// backfillCoinMintLocations links, once for each version of the rules, the
// coins with a mint written and no mint location to the one their mint
// names (a user's own or one everyone has, never another user's). Coins
// with no match are left as they are: no mint location is made for them.
// Coins saved later are linked when they are saved.
func backfillCoinMintLocations(db *gorm.DB) error {
	var marker models.AppSetting
	err := db.First(&marker, "key = ?", coinMintLocationBackfillVersionKey).Error
	if err == nil && marker.Value == currentCoinMintLocationBackfillVersion {
		return nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		linked, err := repository.NewCoinRepository(tx).LinkMintLocations()
		if err != nil {
			return err
		}
		if linked > 0 {
			log.Printf("[INFO] [database] Coins linked to the mint their mint names: %d", linked)
		}
		return tx.Save(&models.AppSetting{Key: coinMintLocationBackfillVersionKey, Value: currentCoinMintLocationBackfillVersion}).Error
	})
}

const mintSpellingsKey = "MintSpellingsVersion"

// mintSpellingsVersion is the version of the rules the mints were last
// written by: 2 writes the mints everyone has by their Portuguese names
// ("Austrian Mint" is "Casa da Moeda da Áustria").
const mintSpellingsVersion = "2"

// unifyMintSpellings writes, once for each version of the rules, each mint
// the way most of a user's coins write it ("Imprensa Nacional - Casa da
// Moeda (INCM)" and "(incm)" → "Imprensa Nacional - Casa da Moeda"). Coins
// saved later are written that way when they are saved.
func unifyMintSpellings(db *gorm.DB) error {
	var marker models.AppSetting
	err := db.First(&marker, "key = ?", mintSpellingsKey).Error
	if err == nil && marker.Value == mintSpellingsVersion {
		return nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		changed, err := repository.NewCoinRepository(tx).UnifyMintSpellings()
		if err != nil {
			return err
		}
		if changed > 0 {
			log.Printf("[INFO] [database] Mints written the way most coins write them: %d coins", changed)
		}
		return tx.Save(&models.AppSetting{Key: mintSpellingsKey, Value: mintSpellingsVersion}).Error
	})
}
