package services

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

// listingNumistaCacheStore is the memory store that can also list its entries.
type listingNumistaCacheStore struct{ memoryNumistaCacheStore }

func (m *listingNumistaCacheStore) FindByPrefix(prefix string) ([]models.NumistaCacheEntry, error) {
	entries := []models.NumistaCacheEntry{}
	for key, entry := range m.entries {
		if strings.HasPrefix(key, prefix) {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func cachedTypePayload(typeID, currencyID int, name, fullName string) string {
	return fmt.Sprintf(`{"id":%d,"title":"Type %d","issuer":{"code":"x","name":"X"},"value":{"text":"1","currency":{"id":%d,"name":%q,"full_name":%q}}}`, typeID, typeID, currencyID, name, fullName)
}

func TestMonetarySystemIsNamedInPortugueseWhateverTheLanguageItWasReadIn(t *testing.T) {
	store := &listingNumistaCacheStore{memoryNumistaCacheStore{entries: map[string]models.NumistaCacheEntry{}}}
	put := func(key, payload string) {
		store.entries[key] = models.NumistaCacheEntry{Key: key, Payload: payload, FetchedAt: time.Now()}
	}
	// The dollar of type 1 was read in Portuguese, type 2's in English only.
	put("type:1:pt", cachedTypePayload(1, 44, "Dólar", "Dólar (1858-hoje)"))
	put("type:2:en", cachedTypePayload(2, 44, "Dollar", "Dollar (1858-date)"))
	// A currency never read in Portuguese keeps its own name.
	put("type:3:en", cachedTypePayload(3, 99, "Rouble", "Rouble (1998-date)"))
	// Numista's Portuguese pages leave some names untranslated.
	put("type:4:pt", cachedTypePayload(4, 7, "Rand", "Rand (1961-date)"))
	put("type:5:en", cachedTypePayload(5, 7, "Rand", "Rand (1961-date)"))
	catalog := NewNumistaCatalogService(&fakeNumistaCatalogClient{}, NewNumistaResponseCache(store, nil, nil))

	want := map[int]string{1: "Dólar (1858-hoje)", 2: "Dólar (1858-hoje)", 3: "Rouble (1998-hoje)", 4: "Rand (1961-hoje)", 5: "Rand (1961-hoje)"}
	for typeID, system := range want {
		detail := catalog.cachedTypeDetail(typeID)
		if detail == nil || detail.MonetarySystem != system {
			t.Errorf("type %d = %+v, want %q", typeID, detail, system)
		}
	}
	// The suggestions and Admin's fill read the same names.
	if facts, ok := catalog.CachedTypeFacts(2); !ok || facts.MonetarySystem != "Dólar (1858-hoje)" {
		t.Errorf("facts = %+v", facts)
	}
}

func TestLearnCurrencyNamesKeepsTheMostFrequentName(t *testing.T) {
	entries := []models.NumistaCacheEntry{
		{Key: "type:1:pt", Payload: cachedTypePayload(1, 5, "Real", "Real (1994-hoje)")},
		{Key: "type:2:pt", Payload: cachedTypePayload(2, 5, "Real", "Real (1994-hoje)")},
		{Key: "type:3:pt", Payload: cachedTypePayload(3, 5, "Real", "Real brasileiro (1994-hoje)")},
		{Key: "type:4:en", Payload: cachedTypePayload(4, 6, "Pound", "Pound (decimalized, 1971-date)")},
		{Key: "type:5:pt", Payload: `not json`},
	}
	names := learnCurrencyNames(entries)
	if names[5] != "Real (1994-hoje)" || names[6] != "" || len(names) != 1 {
		t.Errorf("names = %v", names)
	}
}
