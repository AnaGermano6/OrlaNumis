package services

import (
	"testing"

	"github.com/briandenicola/ancient-coins-api/models"
)

// fakeMintNaming finds mint locations by a name or alias, or by a mark in a
// country, and writes mints as given (or as the collection writes them).
type fakeMintNaming struct {
	locations []models.MintLocation
	marks     map[string]string // "country|mark" → location display name
	written   map[string]string
}

func (f fakeMintNaming) Location(text, country string) (models.MintLocation, bool) {
	name := f.marks[country+"|"+text]
	for _, location := range f.locations {
		if location.DisplayName == name || foldForSearch(location.DisplayName) == foldForSearch(text) {
			return location, true
		}
		for _, alias := range location.Aliases {
			if foldForSearch(alias) == foldForSearch(text) {
				return location, true
			}
		}
	}
	return models.MintLocation{}, false
}

func (f fakeMintNaming) Written(mint string) string {
	if written, ok := f.written[mint]; ok {
		return written
	}
	return mint
}

func TestSuggestMints(t *testing.T) {
	year := func(y int) *int { return &y }
	issue := func(y int, mark, comment string) models.NumistaIssueSummary {
		return models.NumistaIssueSummary{ID: y, Year: year(y), MintLetter: mark, Comment: comment}
	}
	names := fakeMintNaming{
		locations: []models.MintLocation{
			{ID: 18, DisplayName: "Imprensa Nacional - Casa da Moeda", Aliases: models.StringList{"INCM", "Lisboa"}},
			{ID: 22, DisplayName: "Casa da Moeda de Paris", Aliases: models.StringList{"Monnaie de Paris", "Paris"}},
			{ID: 31, DisplayName: "Berna", Aliases: models.StringList{"Swissmint", "Bern"}},
			{ID: 40, DisplayName: "Munique", Aliases: models.StringList{"Munich"}},
			{ID: 41, DisplayName: "Estugarda", Aliases: models.StringList{"Stuttgart"}},
		},
		marks:   map[string]string{"Suíça|B": "Berna", "Alemanha|D": "Munique", "Alemanha|F": "Estugarda"},
		written: map[string]string{"Royal Mint": "Casa da Moeda Real do Reino Unido"},
	}
	clues := map[uint]MintClues{
		// Every issue of 2011 shows the INCM's mark.
		1: {Issues: []models.NumistaIssueSummary{issue(2011, "INCM", ""), issue(2011, "INCM", "BU set"), issue(2012, "", "")}},
		// The Swiss B is Bern; the type's other mint, the Royal Mint, is not that year's.
		2: {Mints: []string{"Royal Mint (Tower Hill)", "Berna", "Royal Mint (Tower Hill)"}, Issues: []models.NumistaIssueSummary{issue(2013, "B", "with 23 stars"), issue(2013, "B", "Proof"), issue(1968, "", "")}},
		// Numista's note names the mint: "Paris".
		3: {Mints: []string{"Casa da Moeda de Paris", "Royal Dutch Mint", "State Mint of Stuttgart"}, Issues: []models.NumistaIssueSummary{issue(1986, "✡", "התשמ\"ו (Proof); Paris; KM#P33")}},
		// The proofs are the Franklin Mint's (FM), the coins for circulation, with no mark, the Royal Mint's.
		4: {Mints: []string{"Royal Mint", "Franklin Mint"}, Issues: []models.NumistaIssueSummary{issue(1977, "", ""), issue(1977, "FM", "Proof")}},
		// Only the Franklin Mint's that year: its initials.
		5: {Mints: []string{"Royal Mint", "Franklin Mint"}, Issues: []models.NumistaIssueSummary{issue(1978, "FM", "Proof")}},
		// One mint for the whole type, whatever its issues say.
		6: {Mints: []string{"Pobjoy Mint", "Pobjoy Mint"}, Issues: []models.NumistaIssueSummary{issue(2000, "", ""), issue(2000, "PMM", "Special mintmark")}},
		// Struck in Munich and Stuttgart that year: the coin's mark tells.
		7: {Issues: []models.NumistaIssueSummary{issue(2002, "D", ""), issue(2002, "F", "")}},
		// A note naming two of the type's mints names none.
		8: {Mints: []string{"Jerusalém", "State Mint of Stuttgart"}, Issues: []models.NumistaIssueSummary{issue(1982, "", "Jerusalem and Stuttgart")}},
		// The year has no issue, and the type two mints.
		9: {Mints: []string{"Royal Mint", "Franklin Mint"}, Issues: []models.NumistaIssueSummary{issue(1980, "", "")}},
		// One mint, written the collection's way.
		10: {Mints: []string{"Royal Mint"}},
		// A coin with a mint already.
		11: {Mints: []string{"Royal Mint"}},
	}
	coins := []models.Coin{
		{ID: 1, Name: "2 euro 2011", Country: "Portugal", Year: year(2011), Denomination: "2 Euro"},
		{ID: 2, Name: "1 franco 2013", Country: "Suíça", Year: year(2013)},
		{ID: 3, Name: "10 agorot 1986", Country: "Israel", Year: year(1986)},
		{ID: 4, Name: "2 cêntimos 1977", Country: "Malta", Year: year(1977)},
		{ID: 5, Name: "2 cêntimos 1978", Country: "Malta", Year: year(1978)},
		{ID: 6, Name: "1 penny 2000", Country: "Ilha de Man", Year: year(2000)},
		{ID: 7, Name: "2 euro 2002", Country: "Alemanha", Year: year(2002)},
		{ID: 8, Name: "10 sheqalim 1982", Country: "Israel", Year: year(1982)},
		{ID: 9, Name: "5 cêntimos 1979", Country: "Malta", Year: year(1979)},
		{ID: 10, Name: "1 penny", Country: "Reino Unido"},
		{ID: 11, Name: "1 penny 1990", Country: "Reino Unido", Mint: "Llantrisant"},
		{ID: 12, Name: "no Numista", Country: "Portugal", Year: year(2011)},
	}
	got := SuggestMints(coins, func(coin *models.Coin) (MintClues, bool) {
		known, ok := clues[coin.ID]
		return known, ok
	}, names)

	want := []MintSuggestion{
		{CoinID: 1, Mint: "Imprensa Nacional - Casa da Moeda", Mark: "INCM", OnMap: true, Source: "issues"},
		{CoinID: 2, Mint: "Berna", Mark: "B", OnMap: true, Source: "issues"},
		{CoinID: 3, Mint: "Casa da Moeda de Paris", Mark: "✡", OnMap: true, Source: "issues"},
		{CoinID: 5, Mint: "Franklin Mint", Mark: "FM", Source: "issues"},
		{CoinID: 6, Mint: "Pobjoy Mint", Source: "type"},
		{CoinID: 10, Mint: "Casa da Moeda Real do Reino Unido", Source: "type"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d suggestions: %+v", len(got), got)
	}
	for i, w := range want {
		g := got[i]
		if g.CoinID != w.CoinID || g.Mint != w.Mint || g.Mark != w.Mark || g.OnMap != w.OnMap || g.Source != w.Source {
			t.Errorf("suggestion %d = %+v, want %+v", i, g, w)
		}
	}
	if got[0].Name != "2 euro 2011" || got[0].Country != "Portugal" || *got[0].Year != 2011 || got[0].Denomination != "2 Euro" {
		t.Errorf("the coin's details: %+v", got[0])
	}
}

func TestInitialsAndMentions(t *testing.T) {
	if !initialsAre([]string{"Franklin Mint"}, "F.M.") || initialsAre([]string{"Franklin Mint"}, "F") || initialsAre([]string{"Pobjoy Mint"}, "PMM") {
		t.Error("initialsAre")
	}
	if !mentions("(Proof); Paris; KM#P33", []string{"Casa da Moeda de Paris"}) || !mentions("Jerusalem and Stuttgart", []string{"State Mint of Stuttgart"}) ||
		mentions("Parisian dies", []string{"Paris"}) || mentions("B mint", []string{"B"}) || mentions("Proof, mint sets only", []string{"Royal Mint"}) {
		t.Error("mentions")
	}
}
