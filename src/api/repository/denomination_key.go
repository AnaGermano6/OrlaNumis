package repository

import (
	"sort"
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

// denominationKey is what tells two ways of writing a face value as one:
// without case, accents or plural "s", with a decimal point ("2,5" and
// "2½" are "2.5"), and without the "de euro" after a cent.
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
		words[i] = strings.TrimSuffix(word, "s")
	}
	return strings.Join(words, " ")
}

// mergeDenominations puts each face value's ways of writing together, named
// as most of its coins write it, the most common face value first. written
// comes most common first.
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
		if merged[i].Count != merged[j].Count {
			return merged[i].Count > merged[j].Count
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
