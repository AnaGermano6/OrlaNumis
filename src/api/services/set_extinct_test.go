package services

import (
	"context"
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

func TestChecklistSlots_ACoinOfEachExtinctCountry(t *testing.T) {
	test := newChecklistTest(t)
	value := 4.0
	// The USSR twice (the one with a photo fills it), a Portuguese Angola
	// coin, an Angolan coin of today and a Yugoslav one wanted.
	test.coin(t, models.Coin{Name: "1 rublo", Country: "URSS", Denomination: "1 rublo", Year: checklistYear(1970)})
	rouble := test.coin(t, models.Coin{Name: "1 rublo Lenine", Country: "União Soviética", Denomination: "1 rublo", Year: checklistYear(1970), CurrentValue: &value}, "coins/lenin.jpg")
	angola := test.coin(t, models.Coin{Name: "1 escudo", Country: "Angola", Denomination: "1 escudo", Year: checklistYear(1972)})
	test.coin(t, models.Coin{Name: "5 kwanzas", Country: "Angola", Denomination: "5 kwanzas", Year: checklistYear(1999)})
	dinar := test.coin(t, models.Coin{Name: "1 dinar", Country: "Jugoslávia", Denomination: "1 dinar", Year: checklistYear(1980), IsWishlist: true})
	ctx := context.Background()

	definition, err := ParseChecklistDefinition(map[string]interface{}{"source": "challenge", "challenge": "extinct-countries"})
	if err != nil {
		t.Fatal(err)
	}
	slots, complete, err := test.checklist.SlotsAndCompleteness(ctx, 1, definition)
	if err != nil {
		t.Fatal(err)
	}
	if err := test.checklist.MarkWishlist(ctx, 1, slots); err != nil {
		t.Fatal(err)
	}
	if !complete || len(slots) != len(ExtinctCountries) {
		t.Fatalf("complete %v, %d slots", complete, len(slots))
	}
	byKey := map[string]ChecklistSlot{}
	for _, slot := range slots {
		byKey[slot.Extinct] = slot
	}
	ussr := byKey["ussr"]
	if !ussr.Owned || ussr.CoinID != rouble.ID || ussr.CoinImage != "coins/lenin.jpg" || ussr.Group != ExtinctGroupTwentieth ||
		ussr.Year != 1922 || ussr.ToYear != 1991 || len(ussr.Today) != 15 || ussr.Flag != "União Soviética" || ussr.Key != "extinct:ussr" {
		t.Fatalf("ussr = %+v", ussr)
	}
	if slot := byKey["portuguese-angola"]; !slot.Owned || slot.CoinID != angola.ID || slot.Group != ExtinctGroupColonies {
		t.Fatalf("portuguese angola = %+v", slot)
	}
	if slot := byKey["yugoslavia"]; slot.Owned || !slot.Wishlist || slot.WishlistCoinID != dinar.ID {
		t.Fatalf("yugoslavia = %+v", slot)
	}
	if summary := Summarize(slots); summary.Owned != 2 || summary.TotalValue != 4 {
		t.Fatalf("summary = %+v", summary)
	}
}
