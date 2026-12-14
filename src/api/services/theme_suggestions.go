package services

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/briandenicola/ancient-coins-api/models"
)

// ThemeSuggestion is a theme proposed for an item of the collection that has
// none, from the words of its name or of its sides' descriptions.
type ThemeSuggestion struct {
	CoinID  uint   `json:"coinId" example:"1488"`
	Kind    string `json:"kind" enums:"coin,banknote" example:"coin"`
	Name    string `json:"name" example:"2 euro 2016 – Campeonato Europeu de Futebol, França 2016"`
	Country string `json:"country,omitempty" example:"Portugal"`
	Year    *int   `json:"year,omitempty" example:"2016"`
	// Theme is one of Admin › Propriedades' themes, as stored ("Sport").
	Theme string `json:"theme" example:"Sport"`
	// Source is where its words were found: its name (what it celebrates,
	// after the dash) or its sides' descriptions, a weaker clue.
	Source string `json:"source" enums:"name,description" example:"name"`
	// Match is the words that gave the theme, as written ("Futebol").
	Match string `json:"match" example:"Futebol"`
}

// themeKeyword is a word or words that tell a theme, folded (lower case, no
// accents): whole words ("ave" is not "avenida"), the last one a beginning
// when it ends in "*" ("olimpic*" is "olímpicos"). A phrase weighs 3, a
// word 2, a weak word ("~") 1; the theme whose words weigh most wins.
type themeKeyword string

// builtInThemeKeywords are the words of the default themes, in Portuguese
// and English (Numista's descriptions are in English).
var builtInThemeKeywords = map[string][]themeKeyword{
	"sport": {
		"desporto*", "desportiv*", "sport*", "jogos olimpicos", "olimpiad*", "olimpic*", "olympi*", "paralimpic*", "paralympi*",
		"futebol", "football", "soccer", "campeonato*", "championship*", "taca do mundo", "world cup", "ciclismo", "cycling",
		"volta a portugal", "tour de france", "tenis", "tennis", "atletismo", "athletic*", "natacao", "swimming", "maratona",
		"marathon", "circuito", "grande premio", "grand prix", "formula 1", "rugby", "basquetebol", "basketball", "voleibol",
		"volleyball", "andebol", "handball", "hoquei", "hockey", "esqui", "skiing", "golfe", "golf", "surf*", "selecao nacional",
		"selecao de portugal", "universiada", "uefa", "fifa", "~jogos",
	},
	"fauna": {
		"fauna", "animal*", "ave", "aves", "bird*", "passaro*", "aguia*", "eagle*", "lince*", "lynx", "lobo*", "wolf", "wolves",
		"urso*", "bear", "bears", "leao", "leoes", "lion", "lions", "cavalo*", "horse*", "peixe*", "fish", "borboleta*", "butterfl*",
		"golfinho*", "dolphin*", "baleia*", "whale*", "tartaruga*", "turtle*", "elefante*", "elephant*", "tigre*", "tiger*",
		"raposa*", "fox", "coruja*", "owl", "owls", "cegonha*", "stork*", "abelha*", "bee", "bees", "veado*", "deer", "canguru*",
		"kangaroo*", "pinguim", "pinguins", "penguin*", "biodiversidade", "biodiversity", "vida selvagem", "wildlife",
		"especies ameacadas", "endangered species", "lontra*", "otter*", "garca*", "heron*", "pavao", "peacock*", "galo",
		"rooster", "cockerel", "touro", "bull", "camelo*", "camel*", "zebra*", "girafa*", "giraffe*", "gorila*", "panda*",
		"coala*", "koala*", "crocodilo*", "crocodile*", "serpente*", "snake*", "tubarao", "tubaroes", "shark*", "polvo",
		"octopus", "cisne*", "swan*", "pelicano*", "pelican*", "flamingo*",
	},
	"flora": {
		"flora", "flor", "flores", "flower*", "arvore*", "tree", "trees", "floresta*", "forest*", "planta*", "plant", "plants",
		"sobreiro*", "cortica", "cork oak", "oliveira*", "olive tree*", "carvalho*", "oak", "tulipa*", "tulip*", "edelweiss",
		"orquidea*", "orchid*", "girassol", "girassois", "sunflower*", "lirio*", "lily", "lilies", "trevo", "clover",
		"jardim botanico", "botanical garden*", "botanic*", "~folha*", "~leaf", "~leaves",
	},
	"people": {
		"nascimento", "falecimento", "morte", "birth", "death", "born", "personalidade*", "personalit*",
		"~rei", "~rainha", "~king", "~queen", "~principe", "~princesa", "~prince", "~princess", "~imperador", "~emperor",
		"calouste gulbenkian", "~retrato", "~bust",
	},
	"architecture": {
		"arquitetura", "arquitectura", "architect*", "castelo*", "castle*", "palacio*", "palace*", "igreja*", "church*",
		"catedral*", "cathedral*", "mosteiro*", "monaster*", "abadia*", "abbey*", "torre*", "tower*", "ponte*", "bridge*",
		"porta nigra", "porta de brandemburgo", "portas de brandeburgo", "brandenburger tor", "brandenburg gate",
		"basilica*", "templo*", "temple*", "centro historico", "historic centre", "historic center", "patrimonio mundial",
		"world heritage", "unesco", "monumento*", "monument*", "edificio*", "building*", "atomium", "mesquita*", "mosque*",
		"convento*", "convent*", "farol", "farois", "lighthouse*", "fortaleza*", "fortress*", "aqueduto*", "aqueduct*",
		"muralha*", "santuario*", "sanctuary", "capela*", "chapel*", "arco do triunfo", "arc de triomphe", "coliseu",
		"colosseum", "panteao", "pantheon", "ponte vasco da gama", "ponte 25 de abril",
	},
	"history": {
		"historia", "history", "revolucao", "revolution*", "independencia", "independence", "tratado*", "treaty", "treaties",
		"reunificacao", "reunification", "queda do muro", "muro de berlim", "berlin wall", "guerra*", "war", "wars",
		"batalha*", "battle*", "libertacao", "liberation", "constituicao", "constitution", "declaracao*", "declaration*",
		"fundacao", "foundation", "founding", "~reino", "~kingdom", "coroacao", "coronation", "armisticio", "armistice",
		"abolicao", "abolition", "25 de abril", "cravos", "restauracao", "restoration", "centenario da republica",
		"implantacao da republica", "proclamacao da republica",
	},
	"art": {
		"arte", "artes", "art", "arts", "pintura*", "painting*", "pintor*", "painter*", "escultura*", "sculpt*", "musica*",
		"music*", "compositor*", "composer*", "literatura", "literature", "poeta*", "poet", "poets", "poesia", "poetry",
		"escritor*", "writer*", "romancista", "novelist", "cinema", "filme*", "film", "films", "animacao", "animation",
		"disney", "pixar", "banda desenhada", "comics", "comic", "superman", "batman", "asterix", "tintin", "smurfs", "fado",
		"azulejo*", "opera", "teatro", "theatre", "theater", "danca", "dance", "ballet", "bailado", "filigrana", "filigree",
		"ceramica", "ceramic*", "porcelana", "porcelain", "tapecaria", "tapestry", "artista*", "artist*", "museu*",
		"museum*", "~cultura*", "~cultural",
	},
	"science": {
		"ciencia*", "science*", "scientist*", "cientista*", "cientific*", "scientific", "astronomia", "astronom*", "espaco",
		"space", "satelite*", "satellite*", "medicina", "medicine", "medical", "fisica", "physics", "quimica", "chemistry",
		"matematic*", "mathemati*", "invencao", "invention", "inventor*", "nobel", "einstein", "darwin", "observatorio",
		"observatory", "telescopio*", "telescope*", "investigacao", "research", "tecnologia", "technology", "vacina*",
		"vaccin*", "electricidade", "eletricidade", "electricity", "laboratorio*", "laborator*",
	},
	"navigation": {
		"navegacao", "navigation", "navegador*", "navigator*", "descobrimento*", "discover*", "descoberta*", "caravela*",
		"caravel*", "nau", "naus", "barco*", "boat*", "navio*", "ship", "ships", "veleiro*", "sailing ship*", "vasco da gama",
		"fernao de magalhaes", "magellan", "cristovao colombo", "columbus", "caminho maritimo", "maritim*", "oceano*",
		"ocean*", "navegacao astronomica", "astrolabio", "astrolabe", "bussola", "compass", "expedicao*", "expedition*",
		"explorador*", "explorer*", "galeao", "galleon", "fragata*", "frigate*", "marinha", "navy", "naval",
		"~mar", "~sea", "~atlantico", "~atlantic",
	},
	"transport": {
		"transporte*", "transport*", "comboio*", "train", "trains", "caminho de ferro", "caminhos de ferro", "railway*",
		"railroad*", "locomotiva*", "locomotive*", "aviao", "avioes", "airplane*", "aeroplane*", "aircraft", "aviacao",
		"aviation", "voo", "flight", "automovel", "automoveis", "automobile*", "carro", "carros", "car", "cars", "bicicleta*",
		"bicycle*", "electrico*", "eletrico*", "tram", "trams", "metropolitano", "autocarro*", "bus", "carruagem", "carruagens",
		"carriage*", "zeppelin", "dirigivel", "airship", "helicoptero*", "helicopter*", "aeroporto*", "airport*", "funicular*",
		"teleferico",
	},
	"europe": {
		"europa", "europe", "europeu", "europeia", "european", "euro", "uniao europeia", "european union",
		"uniao economica e monetaria", "economic and monetary union", "tratado de roma", "treaty of rome", "erasmus",
		"bandeira europeia", "european flag", "schengen", "comissao europeia", "parlamento europeu", "conselho da europa",
		"zona euro", "euro area",
	},
}

// notThemeWords are names that hold a theme's word and tell none: a
// country's ("Reino Unido"), a town's ("Ponte de Lima"), a person's ("Camilo
// Castelo Branco").
var notThemeWords = [][]string{
	{"reino", "unido"}, {"united", "kingdom"}, {"castelo", "branco"}, {"ponte", "de", "lima"},
}

// noThemeWords are words of a name that tell its other words are no theme:
// a zodiac series' "Leão" is not about lions.
var noThemeWords = []string{"zodiaco", "zodiac"}

// parenthesized is a note in brackets, as a banknote's name has its variety
// ("100 Kwanzas (Without date of Independence)").
var parenthesized = regexp.MustCompile(`\([^)]*\)`)

// themeWord is a word of a text, as written and folded.
type themeWord struct{ written, folded string }

// themeWords are text's words: letters and digits, as written and folded.
func themeWords(text string) []themeWord {
	fields := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	words := make([]themeWord, 0, len(fields))
	for _, field := range fields {
		words = append(words, themeWord{written: field, folded: foldASCII(field)})
	}
	return words
}

// themeMatch is where a keyword was found in a text: its first word, and the
// words as written.
type themeMatch struct {
	at      int
	written string
	weight  int
}

// find is where keyword is in words, if it is.
func (keyword themeKeyword) find(words []themeWord) (themeMatch, bool) {
	text, weight := string(keyword), 2
	if strings.HasPrefix(text, "~") {
		text, weight = text[1:], 1
	}
	parts := strings.Fields(text)
	if len(parts) > 1 {
		weight = 3
	}
	for at := 0; at+len(parts) <= len(words); at++ {
		found := true
		for i, part := range parts {
			word := words[at+i].folded
			if stem, prefix := strings.CutSuffix(part, "*"); prefix && i == len(parts)-1 {
				found = strings.HasPrefix(word, stem)
			} else {
				found = word == part
			}
			if !found {
				break
			}
		}
		if found {
			written := make([]string, 0, len(parts))
			for _, word := range words[at : at+len(parts)] {
				written = append(written, word.written)
			}
			return themeMatch{at: at, written: strings.Join(written, " "), weight: weight}, true
		}
	}
	return themeMatch{}, false
}

// themeKeywordsFor are each theme's words: the built-in ones of a default
// theme, and the theme's own name and Portuguese name (an admin's "Religion"
// is found by "religion" and "religião").
func themeKeywordsFor(themes []string, labels map[string]string) map[string][]themeKeyword {
	keywords := make(map[string][]themeKeyword, len(themes))
	for _, theme := range themes {
		own := append([]themeKeyword{}, builtInThemeKeywords[strings.ToLower(theme)]...)
		for _, name := range []string{theme, labels[theme], labels[strings.ToLower(theme)]} {
			if folded := strings.Join(strings.Fields(foldASCII(name)), " "); folded != "" {
				own = append(own, themeKeyword(folded))
			}
		}
		keywords[theme] = own
	}
	return keywords
}

// suggestThemeFor is the theme whose words weigh most in words, and the
// words that gave it (the heaviest, the first on a tie); on a tie between
// themes the one found first wins. ok is false when no theme's words are
// there.
func suggestThemeFor(words []themeWord, themes []string, keywords map[string][]themeKeyword) (theme, match string, ok bool) {
	bestScore, bestAt := 0, 0
	for _, candidate := range themes {
		score, first := 0, themeMatch{at: len(words)}
		var best themeMatch
		for _, keyword := range keywords[candidate] {
			found, hit := keyword.find(words)
			if !hit {
				continue
			}
			score += found.weight
			if found.at < first.at {
				first = found
			}
			if found.weight > best.weight || (found.weight == best.weight && found.at < best.at) {
				best = found
			}
		}
		if score == 0 {
			continue
		}
		if score > bestScore || (score == bestScore && first.at < bestAt) {
			theme, match, bestScore, bestAt, ok = candidate, best.written, score, first.at, true
		}
	}
	return theme, match, ok
}

// withoutWords are words with each of phrases taken out (left in place,
// matching nothing).
func withoutWords(words []themeWord, phrases [][]string) []themeWord {
	for _, phrase := range phrases {
		if len(phrase) == 0 {
			continue
		}
		for at := 0; at+len(phrase) <= len(words); at++ {
			same := true
			for i, part := range phrase {
				same = same && words[at+i].folded == part
			}
			if same {
				for i := range phrase {
					words[at+i].folded = ""
				}
			}
		}
	}
	return words
}

// themeSubject is what an item's name celebrates: the name without the face
// value it starts with ("Campeonato Europeu de Futebol" of "2 euro 2016 –
// Campeonato Europeu de Futebol"), so a euro coin is not about Europe for
// its "euro" (its face value's words, or with none written a number and the
// word after it); without its country's name ("– Reino Unido") nor the names
// that tell no theme (notThemeWords); a banknote's without its variety in
// brackets. A zodiac series' name tells none.
func themeSubject(coin models.Coin) []themeWord {
	name := coin.Name
	if coin.Kind == models.CoinKindBanknote {
		name = parenthesized.ReplaceAllString(name, " ")
	}
	words := themeWords(name)
	for _, word := range words {
		for _, stop := range noThemeWords {
			if word.folded == stop {
				return nil
			}
		}
	}
	denomination := themeWords(coin.Denomination)
	skip := 0
	for skip < len(denomination) && skip < len(words) && strings.HasPrefix(words[skip].folded, denomination[skip].folded) {
		skip++
	}
	if skip < len(denomination) || skip == 0 {
		skip = 0
		if len(words) > 1 && strings.IndexFunc(words[0].folded, func(r rune) bool { return !unicode.IsDigit(r) }) < 0 {
			skip = 2
		}
	}
	country := []string{}
	for _, word := range themeWords(coin.Country) {
		country = append(country, word.folded)
	}
	return withoutWords(words[skip:], append([][]string{country}, notThemeWords...))
}

// SuggestThemes proposes, for each item with no theme, the theme its name's
// words tell, or failing that its sides' descriptions: one of themes, with
// its Portuguese names in labels (by stored value). Items no theme's words
// are found in are left out.
func SuggestThemes(coins []models.Coin, themes []string, labels map[string]string) []ThemeSuggestion {
	keywords := themeKeywordsFor(themes, labels)
	suggestions := []ThemeSuggestion{}
	for _, coin := range coins {
		if strings.TrimSpace(coin.Theme) != "" {
			continue
		}
		source := "name"
		theme, match, ok := suggestThemeFor(themeSubject(coin), themes, keywords)
		if !ok {
			source = "description"
			theme, match, ok = suggestThemeFor(themeWords(coin.ObverseDescription+" . "+coin.ReverseDescription), themes, keywords)
		}
		if !ok {
			continue
		}
		kind := coin.Kind
		if kind == "" {
			kind = models.CoinKindCoin
		}
		suggestions = append(suggestions, ThemeSuggestion{
			CoinID: coin.ID, Kind: kind, Name: coin.Name, Country: coin.Country, Year: coin.Year,
			Theme: theme, Source: source, Match: match,
		})
	}
	return suggestions
}

// AutomaticTheme is the theme a new item's name tells (see SuggestThemes),
// among themes, with their Portuguese names in labels; "" when its name
// tells none. Its descriptions are not read: their clues are too weak to be
// given without asking.
func AutomaticTheme(coin models.Coin, themes []string, labels map[string]string) string {
	theme, _, ok := suggestThemeFor(themeSubject(coin), themes, themeKeywordsFor(themes, labels))
	if !ok {
		return ""
	}
	return theme
}

// themeVocabulary is Admin › Propriedades' themes and their Portuguese names.
func (s *CoinService) themeVocabulary() ([]string, map[string]string) {
	if s.settingsSvc == nil {
		return SplitSettingList(DefaultCoinThemes), nil
	}
	return SplitSettingList(s.settingsSvc.GetSetting(SettingCoinThemes)),
		ParseSettingLabelMap(s.settingsSvc.GetSetting(SettingCoinThemeLabelsPtPT))
}

// ApplyAutomaticTheme gives a new coin or banknote with no theme the one its
// name tells (see AutomaticTheme), whichever way it is added.
func (s *CoinService) ApplyAutomaticTheme(coin *models.Coin) {
	if coin == nil || strings.TrimSpace(coin.Theme) != "" {
		return
	}
	themes, labels := s.themeVocabulary()
	coin.Theme = AutomaticTheme(*coin, themes, labels)
}

// ThemeSuggestions proposes a theme for each item of userID's collection
// (not the wishlist) that has none, among Admin › Propriedades' themes (see
// SuggestThemes).
func (s *CoinService) ThemeSuggestions(userID uint) ([]ThemeSuggestion, error) {
	coins, err := s.repo.ListWithoutTheme(userID)
	if err != nil {
		return nil, err
	}
	themes, labels := s.themeVocabulary()
	return SuggestThemes(coins, themes, labels), nil
}
