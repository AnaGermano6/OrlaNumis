package services

import (
	"github.com/briandenicola/ancient-coins-api/models"
)

// ChallengeExtinctCountries: a coin of each country that no longer exists
// (ExtinctCountries), by group.
const ChallengeExtinctCountries = "extinct-countries"

// extinctCountrySlots: a slot for each country that no longer exists,
// filled by a coin of the collection of it (one with a photo first), a
// colony with today's country's name by its coins' years.
func extinctCountrySlots(coins []models.Coin) []ChecklistSlot {
	best := map[string]*models.Coin{}
	for i := range coins {
		coin := &coins[i]
		country, ok := ExtinctCountryOf(coin.Country, coin.Year)
		if !ok {
			continue
		}
		if current := best[country.Key]; current == nil || coinPhoto(current) == "" && coinPhoto(coin) != "" {
			best[country.Key] = coin
		}
	}
	slots := make([]ChecklistSlot, 0, len(ExtinctCountries))
	for _, country := range ExtinctCountries {
		slot := ChecklistSlot{
			Key: "extinct:" + country.Key, Extinct: country.Key, CountryName: country.Name, Group: country.Group,
			Year: country.From, ToYear: country.To, Today: country.Today, Flag: country.Flag,
		}
		if coin := best[country.Key]; coin != nil {
			fill(&slot, coin)
		}
		slots = append(slots, slot)
	}
	return slots
}

// extinctWishlist is the first wishlist coin of each country that no longer exists.
func extinctWishlist(wishlist []models.Coin) map[string]uint {
	coins := map[string]uint{}
	for i := range wishlist {
		if country, ok := ExtinctCountryOf(wishlist[i].Country, wishlist[i].Year); ok && coins[country.Key] == 0 {
			coins[country.Key] = wishlist[i].ID
		}
	}
	return coins
}
