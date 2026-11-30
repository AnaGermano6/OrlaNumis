package models

// Sources of real coin photos offered when adding or completing a coin.
const (
	CoinPhotoSourceNumista   = "numista"
	CoinPhotoSourceWikimedia = "wikimedia"
	// CoinPhotoSourceECB is the European Central Bank's image of a euro coin.
	CoinPhotoSourceECB = "ecb"
	// CoinPhotoSourceINCM is the Portuguese mint's (INCM) photo of a coin it sells.
	CoinPhotoSourceINCM = "incm"
	// CoinPhotoSourceMDP is the French mint's (Monnaie de Paris) photo of a coin it sells.
	CoinPhotoSourceMDP = "mdp"
	// CoinPhotoSourceMOE is the Austrian mint's (Münze Österreich) photo of a coin it issued.
	CoinPhotoSourceMOE = "moe"
	// CoinPhotoSourceCFN is the Vatican's numismatic office's (CFN) photo of a coin it sells.
	CoinPhotoSourceCFN = "cfn"
)

// CoinPhotoMatchExact marks the one photo known to show the coin itself.
const CoinPhotoMatchExact = "exact"

// CoinPhotoCandidate is a real photo of a coin type found in a public source.
// Photos belong to their authors: Author and License must be shown and kept
// with the photo when it is saved.
type CoinPhotoCandidate struct {
	Source string `json:"source" enums:"numista,wikimedia,ecb,incm,mdp,moe"`
	// Side is "obverse" or "reverse" when the source states it.
	Side      string `json:"side,omitempty"`
	Thumbnail string `json:"thumbnail"`
	// ImageURL is the full-size photo to import into a coin.
	ImageURL string `json:"imageUrl"`
	PageURL  string `json:"pageUrl,omitempty"`
	Title    string `json:"title,omitempty"`
	Author   string `json:"author,omitempty"`
	License  string `json:"license,omitempty"`
	// Match is "exact" when the source identified this very coin, so the
	// photo can be added without asking.
	Match string `json:"match,omitempty" enums:"exact"`
	// Categories are a Commons file's categories, to tell a photo of the
	// coin from one that only shows a coin; not sent.
	Categories string `json:"-"`
}

// CoinPhotoSearchResult lists real photos found for a coin.
type CoinPhotoSearchResult struct {
	Status string               `json:"status"`
	Query  string               `json:"query"`
	Photos []CoinPhotoCandidate `json:"photos"`
}
