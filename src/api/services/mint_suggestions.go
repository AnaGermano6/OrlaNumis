package services

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

// MintSuggestion is a mint proposed for a coin of the collection that has
// none.
type MintSuggestion struct {
	CoinID       uint   `json:"coinId" example:"1715"`
	Name         string `json:"name" example:"2 euro 2021 – Presidência Portuguesa do Conselho da União Europeia"`
	Country      string `json:"country,omitempty" example:"Portugal"`
	Year         *int   `json:"year,omitempty" example:"2021"`
	Denomination string `json:"denomination,omitempty" example:"2 Euro"`
	// Mint is as the coin will store it: the way the collection writes it.
	Mint string `json:"mint" example:"Imprensa Nacional - Casa da Moeda"`
	// Mark is the mint mark the year's issues show, when they show one.
	Mark string `json:"mark,omitempty" example:"INCM"`
	// OnMap tells whether the mint is on the map of mints.
	OnMap bool `json:"onMap" example:"true"`
	// Source is what says it: every Numista issue of the coin's year names
	// that mint, by its mark or in Numista's note ("issues"), or the coin's
	// Numista type was struck there only ("type").
	Source string `json:"source" enums:"issues,type" example:"issues"`
}

const (
	mintSourceIssues = "issues"
	mintSourceType   = "type"
)

// MintClues is what the Numista type a coin is linked to says of where its
// coins were struck, as the app keeps it: the type's mints, as Numista names
// them, and its issues.
type MintClues struct {
	Mints  []string
	Issues []models.NumistaIssueSummary
}

// MintNaming finds the mint location a text names and writes a mint the way
// the collection writes it (see repository.MintNames).
type MintNaming interface {
	Location(text, country string) (models.MintLocation, bool)
	Written(mint string) string
}

// SuggestMints proposes, for each coin with no mint, the one its Numista
// type tells for sure (clues gives what the app keeps of it; false when
// nothing): the mint every issue of the coin's year names, by its mint mark
// ("INCM"; "B" on a Swiss coin, Bern; "FM", the Franklin Mint, among the
// type's mints) or in Numista's note on it ("Paris"); else the type's only
// mint. A year with an issue that names none, or another, says nothing: a
// Maltese cent of 1977 may be the Franklin Mint's proof ("FM") or the Royal
// Mint's coin for circulation, with no mark.
func SuggestMints(coins []models.Coin, clues func(*models.Coin) (MintClues, bool), names MintNaming) []MintSuggestion {
	suggestions := []MintSuggestion{}
	for i := range coins {
		coin := &coins[i]
		if strings.TrimSpace(coin.Mint) != "" {
			continue
		}
		known, ok := clues(coin)
		if !ok {
			continue
		}
		resolver := mintResolver{names: names, country: coin.Country}
		mints := resolver.distinct(known.Mints)
		if mint, mark, ok := resolver.ofYear(coin.Year, known.Issues, mints); ok {
			suggestions = append(suggestions, mintSuggestion(coin, mint, mark, mintSourceIssues))
		} else if len(mints) == 1 {
			suggestions = append(suggestions, mintSuggestion(coin, mints[0], "", mintSourceType))
		}
	}
	sort.SliceStable(suggestions, func(a, b int) bool { return suggestions[a].CoinID < suggestions[b].CoinID })
	return suggestions
}

// namedMint is a mint a clue names: a mint location, or one of Numista's the
// map does not have.
type namedMint struct {
	key   string   // what tells two ways of naming it as one
	name  string   // as the coin will store it
	names []string // the words that name it in a note
	onMap bool
}

type mintResolver struct {
	names   MintNaming
	country string
}

// named is the mint Numista names so: its mint location when the map has
// it, written as the collection writes it.
func (r mintResolver) named(name string) (namedMint, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return namedMint{}, false
	}
	if location, ok := r.names.Location(name, r.country); ok {
		return r.location(location), true
	}
	return namedMint{key: "name:" + foldForSearch(name), name: r.names.Written(name), names: []string{name}}, true
}

func (r mintResolver) location(location models.MintLocation) namedMint {
	return namedMint{
		key:   fmt.Sprintf("location:%d", location.ID),
		name:  r.names.Written(location.DisplayName),
		names: append([]string{location.DisplayName}, location.Aliases...),
		onMap: true,
	}
}

// distinct are the type's mints, each once.
func (r mintResolver) distinct(names []string) []namedMint {
	mints := []namedMint{}
	seen := map[string]bool{}
	for _, name := range names {
		mint, ok := r.named(name)
		if !ok || seen[mint.key] {
			continue
		}
		seen[mint.key] = true
		mints = append(mints, mint)
	}
	return mints
}

// ofYear is the mint every issue of year names, and the mark they show
// when they all show one; ok is false when the year has no issue, or one
// names no mint or another.
func (r mintResolver) ofYear(year *int, issues []models.NumistaIssueSummary, mints []namedMint) (namedMint, string, bool) {
	if year == nil {
		return namedMint{}, "", false
	}
	var found namedMint
	marks := map[string]bool{}
	count := 0
	for _, issue := range issues {
		if !issueOfYear(issue, *year) {
			continue
		}
		mint, ok := r.ofIssue(issue, mints)
		if !ok || (count > 0 && mint.key != found.key) {
			return namedMint{}, "", false
		}
		found, count = mint, count+1
		marks[issue.MintLetter] = true
	}
	if count == 0 {
		return namedMint{}, "", false
	}
	mark := ""
	if len(marks) == 1 {
		for only := range marks {
			mark = only
		}
	}
	return found, mark, true
}

// ofWrittenMark is the mint of the issues of year whose mark is the one a
// coin's mint is written as ("A", "(D)", "mint mark: D"): when they all name
// the same mint. A mint written by its name gives nothing here.
func (r mintResolver) ofWrittenMark(written string, year *int, issues []models.NumistaIssueSummary, mints []namedMint) (namedMint, bool) {
	mark := writtenMark(written)
	if year == nil || mark == "" {
		return namedMint{}, false
	}
	var found namedMint
	count := 0
	for _, issue := range issues {
		if !issueOfYear(issue, *year) || !strings.EqualFold(writtenMark(issue.MintLetter), mark) {
			continue
		}
		mint, ok := r.ofIssue(issue, mints)
		if !ok || (count > 0 && mint.key != found.key) {
			return namedMint{}, false
		}
		found, count = mint, count+1
	}
	return found, count > 0
}

// writtenMark is a mint mark as written, without brackets or a "mint mark"
// label: "(D)" → "D"; "" when it is longer than a mark (a mint's name).
func writtenMark(text string) string {
	text = strings.TrimSpace(text)
	if lower := strings.ToLower(text); strings.HasPrefix(lower, "mint mark:") {
		text = strings.TrimSpace(text[len("mint mark:"):])
	}
	text = strings.TrimSpace(strings.Trim(text, "()[] "))
	if text == "" || len([]rune(text)) > 4 || strings.Contains(text, " ") {
		return ""
	}
	return text
}

func issueOfYear(issue models.NumistaIssueSummary, year int) bool {
	if issue.Year != nil {
		return *issue.Year == year
	}
	return issue.MinYear != nil && issue.MaxYear != nil && *issue.MinYear <= year && year <= *issue.MaxYear
}

// ofIssue is the mint an issue names: by its mark, a mint location's name or
// alias or a country's mark alone ("B" in Switzerland), or the initials of
// one of the type's mints ("FM"); else the one of the type's mints
// Numista's note on it names.
func (r mintResolver) ofIssue(issue models.NumistaIssueSummary, mints []namedMint) (namedMint, bool) {
	if mark := issue.MintLetter; mark != "" {
		if location, ok := r.names.Location(mark, r.country); ok {
			return r.location(location), true
		}
		if mint, ok := only(mints, func(mint namedMint) bool { return initialsAre(mint.names, mark) }); ok {
			return mint, true
		}
	}
	return only(mints, func(mint namedMint) bool { return mentions(issue.Comment, mint.names) })
}

// only is the one of mints that matches; ok is false when none, or more
// than one, does.
func only(mints []namedMint, matches func(namedMint) bool) (namedMint, bool) {
	var found namedMint
	count := 0
	for _, mint := range mints {
		if matches(mint) {
			found, count = mint, count+1
		}
	}
	return found, count == 1
}

// initialsAre tells whether a mark of two letters or more is the initials
// of one of names ("FM", "Franklin Mint").
func initialsAre(names []string, mark string) bool {
	mark = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(mark), ".", ""))
	if len([]rune(mark)) < 2 {
		return false
	}
	for _, name := range names {
		var initials strings.Builder
		for _, word := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) }) {
			initials.WriteRune(unicode.ToUpper([]rune(word)[0]))
		}
		if initials.String() == mark {
			return true
		}
	}
	return false
}

// genericMintWords are the words many mints' names share: a note saying
// one of them names no mint.
var genericMintWords = map[string]bool{
	"casa": true, "moeda": true, "moneda": true, "monnaie": true, "mint": true, "mints": true, "munze": true,
	"munzstatte": true, "staatliche": true, "zecca": true, "state": true, "royal": true, "real": true,
	"national": true, "nacional": true, "imprensa": true, "fabrica": true, "federal": true, "central": true,
	"bank": true, "banco": true, "dello": true, "della": true, "stato": true, "from": true, "with": true,
	"company": true, "house": true, "coin": true, "coins": true, "proof": true, "sets": true, "only": true,
}

// mentions tells whether a note names one of names, as whole words: the
// name itself (of four letters or more, "Monnaie de Paris"), or a word of it
// no other mint has ("Paris" of "Casa da Moeda de Paris", "Stuttgart" of
// "State Mint of Stuttgart").
func mentions(note string, names []string) bool {
	note = " " + noteWords(note) + " "
	for _, name := range names {
		words := noteWords(name)
		if len([]rune(words)) >= 4 && strings.Contains(note, " "+words+" ") {
			return true
		}
		for _, word := range strings.Fields(words) {
			if len([]rune(word)) >= 4 && !genericMintWords[word] && strings.Contains(note, " "+word+" ") {
				return true
			}
		}
	}
	return false
}

// noteWords is text folded to its words, one space apart.
func noteWords(text string) string {
	return strings.Join(strings.FieldsFunc(foldForSearch(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

func mintSuggestion(coin *models.Coin, mint namedMint, mark, source string) MintSuggestion {
	return MintSuggestion{
		CoinID: coin.ID, Name: coin.Name, Country: coin.Country, Year: coin.Year, Denomination: coin.Denomination,
		Mint: mint.name, Mark: mark, OnMap: mint.onMap, Source: source,
	}
}

// MintSuggestionService proposes a mint for the coins of a collection that
// have none, from the Numista types and issues the app keeps (it never asks
// Numista) and the collection's mint locations.
type MintSuggestionService struct {
	coins   *repository.CoinRepository
	catalog *NumistaCatalogService
}

// NewMintSuggestionService creates the service; catalog may be nil (then
// nothing is proposed).
func NewMintSuggestionService(coins *repository.CoinRepository, catalog *NumistaCatalogService) *MintSuggestionService {
	return &MintSuggestionService{coins: coins, catalog: catalog}
}

// Suggestions proposes a mint for each coin of userID's collection (not the
// wishlist, nor the banknotes) that has none (see SuggestMints).
func (s *MintSuggestionService) Suggestions(userID uint) ([]MintSuggestion, error) {
	if s.catalog == nil {
		return []MintSuggestion{}, nil
	}
	coins, err := s.coins.ListWithoutMint(userID)
	if err != nil {
		return nil, err
	}
	names, err := s.coins.MintNames(userID)
	if err != nil {
		return nil, err
	}
	return SuggestMints(coins, s.clues, names), nil
}

// clues is what the app keeps of the coin's Numista type: its mints and its
// issues; false when it keeps neither.
func (s *MintSuggestionService) clues(coin *models.Coin) (MintClues, bool) {
	return cachedMintClues(s.catalog, coin)
}

// cachedMintClues is what catalog keeps of the coin's Numista type: its
// mints and its issues; false when it keeps neither.
func cachedMintClues(catalog *NumistaCatalogService, coin *models.Coin) (MintClues, bool) {
	typeID := NumistaTypeIDForCoin(coin)
	if typeID == 0 {
		return MintClues{}, false
	}
	clues := MintClues{}
	if detail := catalog.cachedTypeDetail(typeID); detail != nil {
		clues.Mints = detail.Mints
	}
	if entry := catalog.cache.find(fmt.Sprintf("issues:%d", typeID)); entry != nil {
		if issues, err := parseNumistaIssues([]byte(entry.Payload)); err == nil {
			clues.Issues = issues
		}
	}
	return clues, len(clues.Mints) > 0 || len(clues.Issues) > 0
}
