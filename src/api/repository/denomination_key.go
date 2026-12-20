package repository

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
)

// One face value is written in more than one way: "2 euro" by Numista's
// catalogue, "2 Euros" by hand or by an import, "10 cêntimos de euro"
// beside "10 cêntimos". The gallery's face value filter offers each one
// once and keeps every coin of it, however its face value is written. Each
// face value is kept in one spelling, a capital first: an item that is
// saved takes the one the user's other items (coins and banknotes alike)
// already have (see spellings.go), so new ways of writing it do not come
// back.

// denominationFractions are the fractions a face value may be written
// with, as decimals: "2½ euro" is "2.5 euro".
var denominationFractions = map[rune]string{'½': "5", '¼': "25", '¾': "75"}

// denominationAccents takes the accents off the letters of face values
// ("cêntimos", "rúpia", "złoty"), lower case.
var denominationAccents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ą", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "ę", "e", "ě", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ů", "u",
	"ç", "c", "č", "c", "ć", "c", "ñ", "n", "ń", "n", "ł", "l",
	"š", "s", "ś", "s", "ž", "z", "ź", "z", "ż", "z", "ř", "r", "ý", "y", "ÿ", "y",
)

// denominationPlurals are the units whose plural is not the singular and an
// "s", as denominationKey writes them (without accents or a last "s"): "2
// Pence" is a Penny's, "5 Groszy" a Grosz's, "10 Dólares" a Dólar's.
var denominationPlurals = map[string]string{
	"pence":     "penny",
	"groszy":    "grosz",
	"grosze":    "grosz",
	"zlote":     "zloty",
	"zlotych":   "zloty",
	"agorot":    "agora",
	"sheqalim":  "sheqel",
	"shekalim":  "shekel",
	"lei":       "leu",
	"leva":      "lev",
	"stotinki":  "stotinka",
	"kopiyok":   "kopiyka",
	"kopiyky":   "kopiyka",
	"kopeek":    "kopeyka",
	"kopeyki":   "kopeyka",
	"lipe":      "lipa",
	"kune":      "kuna",
	"lire":      "lira",
	"centesimi": "centesimo",
	"pfennige":  "pfennig",
	"kronor":    "krona",
	"kronur":    "krona",
	"koruny":    "koruna",
	"korun":     "koruna",
	"paise":     "paisa",
	"dolare":    "dolar",
	"reai":      "real",
	"meticai":   "metical",
	"bolivare":  "bolivar",
	"colone":    "colon",
}

// denominationKey is what tells two ways of writing a face value as one:
// without case, accents or plural ("s", or an irregular one: "Pence" is
// "penny"), with a decimal point ("2,5" and "2½" are "2.5"), and without the
// "de euro" after a cent.
func denominationKey(denomination string) string {
	return denominationKeyOf(denomination, true)
}

// denominationSpellingKey is denominationKey keeping the "de euro": "10
// cêntimos de euro" (Andorra) and "10 cêntimos" (Eritrea) are the same in
// the filter but not the same text to keep.
func denominationSpellingKey(denomination string) string {
	return denominationKeyOf(denomination, false)
}

func denominationKeyOf(denomination string, withoutDeEuro bool) string {
	var text strings.Builder
	chars := []rune(denominationAccents.Replace(strings.ToLower(denomination)))
	for i, char := range chars {
		afterDigit := i > 0 && unicode.IsDigit(chars[i-1])
		if decimals, ok := denominationFractions[char]; ok {
			if !afterDigit {
				text.WriteString("0")
			}
			text.WriteString("." + decimals)
			continue
		}
		if char == ',' && afterDigit && i+1 < len(chars) && unicode.IsDigit(chars[i+1]) {
			char = '.'
		}
		text.WriteRune(char)
	}
	words := strings.Fields(text.String())
	if n := len(words); withoutDeEuro && n > 2 && (words[n-2] == "de" || words[n-2] == "do" || words[n-2] == "of") && strings.TrimSuffix(words[n-1], "s") == "euro" {
		words = words[:n-2]
	}
	for i, word := range words {
		if singular, ok := denominationPlurals[word]; ok {
			words[i] = singular
			continue
		}
		word = strings.TrimSuffix(word, "s")
		if singular, ok := denominationPlurals[word]; ok {
			word = singular
		}
		words[i] = word
	}
	return strings.Join(words, " ")
}

// denominationThousands is an amount written with a point before each three
// digits of its thousands, as Portuguese writes it: "10.000 Reis".
var denominationThousands = regexp.MustCompile(`^[1-9][0-9]{0,2}(\.[0-9]{3})+$`)

// denominationOrder is where a face value goes in the filter: by its unit,
// alphabetically, as denominationKey writes it (without case, accents or
// plural: "escudo" for "1 Escudo" and "10 Escudos", "centimo" for "10
// Cêntimos de euro"), then by its amount, the smallest first: 1, 2, 2½, 5,
// 10 and 20 Euro together. A face value with no amount first ("Sovereign"
// is its unit only, amount 0).
func denominationOrder(denomination string) (unit string, amount float64) {
	words := strings.Fields(denominationKey(denomination))
	if len(words) == 0 {
		return "", 0
	}
	amount, ok := denominationAmount(words[0])
	if !ok {
		return strings.Join(words, " "), 0
	}
	return strings.Join(words[1:], " "), amount
}

// denominationAmount reads a face value's amount as denominationKey writes
// it: "2.5" (2½ or 2,5), "0.25" (¼), "10.000" (ten thousand), "1/2".
func denominationAmount(word string) (float64, bool) {
	if denominationThousands.MatchString(word) {
		word = strings.ReplaceAll(word, ".", "")
	}
	if over, under, ok := strings.Cut(word, "/"); ok {
		a, errA := strconv.ParseFloat(over, 64)
		b, errB := strconv.ParseFloat(under, 64)
		if errA != nil || errB != nil || b == 0 {
			return 0, false
		}
		return a / b, true
	}
	amount, err := strconv.ParseFloat(word, 64)
	return amount, err == nil
}

// mergeDenominations puts each face value's ways of writing together, named
// as most of its coins write it, in the filter's order (see
// denominationOrder). written comes most common first.
func mergeDenominations(written []DenominationCount) []DenominationCount {
	merged := []DenominationCount{}
	at := map[string]int{}
	for _, count := range written {
		key := denominationKey(count.Denomination)
		if i, ok := at[key]; ok {
			merged[i].Count += count.Count
			continue
		}
		at[key] = len(merged)
		merged = append(merged, count)
	}
	sort.SliceStable(merged, func(i, j int) bool {
		unitI, amountI := denominationOrder(merged[i].Denomination)
		unitJ, amountJ := denominationOrder(merged[j].Denomination)
		if unitI != unitJ {
			return unitI < unitJ
		}
		if amountI != amountJ {
			return amountI < amountJ
		}
		return merged[i].Denomination < merged[j].Denomination
	})
	return merged
}

// denominationsWrittenAs lists how the user's items of a kind ("" for every
// item) write the face value given: "2 euro" and "2 Euros" for "2 euro".
func (r *CoinRepository) denominationsWrittenAs(userID uint, kind, denomination string) ([]string, error) {
	var written []string
	err := r.db.Model(&models.Coin{}).Scopes(OwnedBy(userID), OfKind(kind)).
		Where("TRIM(COALESCE(denomination, '')) <> ''").
		Distinct().Pluck("TRIM(denomination)", &written).Error
	if err != nil {
		return nil, err
	}
	key := denominationKey(denomination)
	same := []string{denomination}
	for _, text := range written {
		if text != denomination && denominationKey(text) == key {
			same = append(same, text)
		}
	}
	return same, nil
}

// preferredSpelling tells whether a (written on count items) is kept before
// b: the most written; on a tie, the one with fewer capitals (as Numista
// writes a coin's face value), then the shorter, then the first.
func preferredSpelling(a string, aCount int64, b string, bCount int64) bool {
	if aCount != bCount {
		return aCount > bCount
	}
	if ca, cb := capitals(a), capitals(b); ca != cb {
		return ca < cb
	}
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

func capitals(text string) int {
	n := 0
	for _, char := range text {
		if unicode.IsUpper(char) {
			n++
		}
	}
	return n
}

// capitalizeDenomination writes a face value's first letter as a capital:
// "2 euro" is "2 Euro", "½ rúpia" "½ Rúpia".
func capitalizeDenomination(denomination string) string {
	chars := []rune(denomination)
	for i, char := range chars {
		if unicode.IsLetter(char) {
			chars[i] = unicode.ToUpper(char)
			break
		}
	}
	return string(chars)
}
