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
// and banknotes are struck at today.
const currentMintLocationSeedVersion = "3"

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
	{"Royal Mint", "Llantrisant, Reino Unido", 51.5450, -3.3870, []string{"The Royal Mint", "Royal Mint (Llantrisant)", "Llantrisant"}},
	{"Royal Mint (Tower Hill)", "Londres, Reino Unido", 51.5099, -0.0728, []string{"Tower Hill", "Tower Mint", "Londres", "London"}},
	{"Casa da Moeda de Paris", "Paris, França", 48.8566, 2.3390, []string{"Monnaie de Paris", "Paris Mint", "Paris", "Pessac"}},
	{"Casa da Moeda Real da Bélgica", "Bruxelas, Bélgica", 50.8503, 4.3517, []string{"Royal Mint of Belgium", "Monnaie royale de Belgique", "Koninklijke Munt van België", "Bruxelas", "Brussels", "Bruxelles"}},
	{"Royal Dutch Mint", "Utrecht, Países Baixos", 52.0907, 5.1214, []string{"Koninklijke Nederlandse Munt", "KNM", "Casa da Moeda dos Países Baixos", "Utrecht", "Houten"}},
	{"Austrian Mint", "Viena, Áustria", 48.2016, 16.3795, []string{"Münze Österreich", "Casa da Moeda da Áustria", "Viena", "Vienna", "Wien"}},
	{"Royal Mint of Madrid", "Madrid, Espanha", 40.4237, -3.6727, []string{"Fábrica Nacional de Moneda y Timbre", "FNMT", "Real Casa de la Moneda", "Casa da Moeda de Madrid", "Madrid"}},
	{"Roma", "Roma, Itália", 41.8935, 12.5060, []string{"Istituto Poligrafico e Zecca dello Stato", "IPZS", "Zecca di Roma", "Rome"}},
	{"Croatian Mint", "Sveta Nedelja, Croácia", 45.7975, 15.7800, []string{"Hrvatska kovnica novca", "Casa da Moeda da Croácia", "Zagreb"}},
	{"Kremnica", "Kremnica, Eslováquia", 48.7047, 18.9183, []string{"Mincovňa Kremnica", "Kremnica Mint", "Casa da Moeda de Kremnica"}},
	{"Lithuanian Mint", "Vilnius, Lituânia", 54.6872, 25.2797, []string{"Lietuvos monetų kalykla", "LMK", "Casa da Moeda da Lituânia", "Vilnius"}},
	{"Berna", "Berna, Suíça", 46.9480, 7.4474, []string{"Swissmint", "Eidgenössische Münzstätte", "Bern", "Berne"}},
	{"Casa da Moeda da Finlândia", "Vantaa, Finlândia", 60.2934, 25.0378, []string{"Mint of Finland", "Suomen Rahapaja", "Rahapaja", "Vantaa"}},
	{"Casa da Moeda Nacional do Banco da Grécia", "Atenas, Grécia", 37.9838, 23.7275, []string{"Bank of Greece", "Banco da Grécia", "Atenas"}},
	{"Casa da Moeda Húngara", "Budapeste, Hungria", 47.4979, 19.0402, []string{"Hungarian Mint", "Magyar Pénzverő", "Budapeste", "Budapest"}},
	{"Casa da Moeda da Polónia", "Varsóvia, Polónia", 52.2297, 21.0122, []string{"Casa da Moeda da Polônia", "Mennica Polska", "Polish Mint", "Varsóvia", "Warsaw"}},
	{"Bulgarian Mint", "Sófia, Bulgária", 42.6977, 23.3219, []string{"Casa da Moeda da Bulgária", "Sófia", "Sofia"}},
	{"Casa da Moeda do Brasil", "Rio de Janeiro, Brasil", -22.9068, -43.1729, []string{"Brazilian Mint", "Rio de Janeiro"}},
	{"Mexican Mint", "Cidade do México, México", 19.4326, -99.1332, []string{"Casa de Moneda de México", "Casa da Moeda do México", "Cidade do México", "Mexico City"}},
	{"Casa de Moneda de Chile", "Santiago, Chile", -33.4489, -70.6693, []string{"Casa da Moeda do Chile", "Chilean Mint"}},
	{"Lima", "Lima, Peru", -12.0464, -77.0428, []string{"Casa Nacional de Moneda", "Casa da Moeda do Peru"}},
	{"Fábrica de Moneda de Ibagué", "Ibagué, Colômbia", 4.4389, -75.2322, []string{"Ibagué"}},
	{"Royal Canadian Mint of Winnipeg", "Winnipeg, Canadá", 49.8519, -97.0551, []string{"Royal Canadian Mint (Winnipeg)", "Winnipeg"}},
	{"Royal Canadian Mint", "Ottawa, Canadá", 45.4300, -75.7000, []string{"Royal Canadian Mint (Ottawa)", "Ottawa"}},
	{"Royal Australian Mint", "Camberra, Austrália", -35.3120, 149.1290, []string{"Camberra", "Canberra"}},
	{"Japan Mint", "Osaka, Japão", 34.6997, 135.5206, []string{"Casa da Moeda do Japão", "Osaka", "Osaca"}},
	{"Shah Alam", "Shah Alam, Malásia", 3.0733, 101.5185, []string{"Royal Mint of Malaysia", "Bank Negara Malaysia Mint", "Kilang Wang Bank Negara"}},
	{"Perum Peruri", "Karawang, Indonésia", -6.3227, 107.3376, []string{"Peruri"}},
	{"BSP Security Plant Complex", "Quezon City, Filipinas", 14.6760, 121.0437, []string{"Bangko Sentral ng Pilipinas"}},
	{"Lahore", "Lahore, Paquistão", 31.5204, 74.3587, []string{"Pakistan Mint"}},
	{"Egyptian Mint Authority", "Cairo, Egito", 30.0444, 31.2357, []string{"Egyptian Mint", "Casa da Moeda do Egito", "Cairo"}},
	{"Argel", "Argel, Argélia", 36.7538, 3.0588, []string{"Algiers", "Alger"}},
	{"Pretória", "Pretória, África do Sul", -25.7479, 28.2293, []string{"South African Mint", "Pretoria"}},
	{"Irish Mint", "Dublin, Irlanda", 53.3498, -6.2603, []string{"Central Bank of Ireland", "Dublin"}},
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

// seedMintLocations brings the mints everyone has to the current version,
// once: it takes away the ancient mints version 1 seeded (one a coin or a
// wishlist search alert is linked to stays, so nothing loses its mint) and
// adds the modern ones that are not there yet. The mints users made
// themselves are never touched.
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
		added := 0
		for _, mint := range modernMints {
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
// mint mark alone on a German or American coin (1 matched the exact name).
const currentCoinMintLocationBackfillVersion = "2"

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
// written by.
const mintSpellingsVersion = "1"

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
