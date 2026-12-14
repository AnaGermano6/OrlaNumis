package services

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// Numista names a currency in the language a type is read in ("Dólar
// (1858-hoje)" in Portuguese, "Dollar (1858-date)" in English), so monetary
// systems taken from types read in different languages would keep the same
// system under two names. The app writes each by its Portuguese name, learnt
// from the types it keeps in Portuguese; a currency it has never read in
// Portuguese keeps the name it has (with "-hoje)" for "-date)").

// currencyNamesTTL is how long the names learnt are kept before they are
// learnt again from the cache (types read since then count).
const currencyNamesTTL = 10 * time.Minute

type numistaCurrencyNames struct {
	mu     sync.Mutex
	learnt time.Time
	byID   map[int]string
}

// parseType reads a type Numista described, its monetary system named in
// Portuguese when the app knows that name.
func (s *NumistaCatalogService) parseType(body []byte) (*models.NumistaCatalogType, error) {
	detail, err := parseNumistaCatalogType(body)
	if err != nil {
		return nil, err
	}
	if system := s.portugueseMonetarySystem(detail.CurrencyID); system != "" {
		detail.MonetarySystem = system
	}
	return detail, nil
}

// portugueseMonetarySystem is the monetary system of a Numista currency as
// its Portuguese pages name it, among the types the app keeps in Portuguese;
// "" when it has read none. It never asks Numista.
func (s *NumistaCatalogService) portugueseMonetarySystem(currencyID int) string {
	if currencyID <= 0 || s.cache == nil {
		return ""
	}
	names := &s.currencyNames
	names.mu.Lock()
	defer names.mu.Unlock()
	now := time.Now()
	if names.byID == nil || now.Sub(names.learnt) > currencyNamesTTL {
		names.byID = learnCurrencyNames(s.cache.Entries("type:"))
		names.learnt = now
	}
	return names.byID[currencyID]
}

// learnCurrencyNames names each currency of the types kept in Portuguese
// ("type:<id>:pt") by its monetary system there; when its types name it in
// more than one way, the most frequent way (then the first in order).
func learnCurrencyNames(entries []models.NumistaCacheEntry) map[int]string {
	counts := map[int]map[string]int{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Key, ":pt") {
			continue
		}
		var raw struct {
			Value struct {
				Currency struct {
					ID       int    `json:"id"`
					Name     string `json:"name"`
					FullName string `json:"full_name"`
				} `json:"currency"`
			} `json:"value"`
		}
		if json.Unmarshal([]byte(entry.Payload), &raw) != nil || raw.Value.Currency.ID <= 0 {
			continue
		}
		system := models.MonetarySystemFromNumista(raw.Value.Currency.Name, raw.Value.Currency.FullName)
		if system == "" {
			continue
		}
		if counts[raw.Value.Currency.ID] == nil {
			counts[raw.Value.Currency.ID] = map[string]int{}
		}
		counts[raw.Value.Currency.ID][system]++
	}
	names := make(map[int]string, len(counts))
	for id, systems := range counts {
		best, bestCount := "", 0
		for system, count := range systems {
			if count > bestCount || (count == bestCount && system < best) {
				best, bestCount = system, count
			}
		}
		names[id] = best
	}
	return names
}
