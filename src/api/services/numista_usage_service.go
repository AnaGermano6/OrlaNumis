package services

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
	"github.com/briandenicola/ancient-coins-api/repository"
)

const (
	// defaultNumistaMonthlyLimit is the free plan's monthly quota.
	defaultNumistaMonthlyLimit = 2000
	// numistaBackgroundShare is the share of the quota (in percent) requests
	// made in the background may use; the rest is kept for lookups by hand.
	numistaBackgroundShare = 90
	// After Numista refuses a request for its quota, no request is sent for
	// as long as it says, or numistaRefusalPause when it does not say, and at
	// most numistaMaxRefusalPause.
	numistaRefusalPause    = 15 * time.Minute
	numistaMaxRefusalPause = 24 * time.Hour
)

// NumistaUsageService counts Numista's API requests month by month (UTC),
// in all and by key (the first, then the reserves used in their order once
// the one before reaches its quota), and tells which key a request may use,
// and when to stop asking in the background.
type NumistaUsageService struct {
	repo     *repository.NumistaUsageRepository
	settings *SettingsService
	logger   *Logger
	now      func() time.Time
	// mu keeps the count of requests made at once in order.
	mu sync.Mutex
	// refusingUntil is, by key (its fingerprint), when Numista may take its
	// requests again after refusing one for its quota; kept in memory, as the
	// refusal is short.
	refusingUntil map[string]time.Time
}

// numistaKeyID is a key's fingerprint: what its count and refusals are kept
// by, never the key itself.
func numistaKeyID(key string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	return hex.EncodeToString(sum[:8])
}

// keyIDAt is the fingerprint of the key at a place (slot 1 the first); ""
// when none is set there.
func (s *NumistaUsageService) keyIDAt(slot int) string {
	if s.settings == nil {
		return ""
	}
	keys := s.settings.NumistaAPIKeys()
	if slot < 1 || slot > len(keys) || keys[slot-1] == "" {
		return ""
	}
	return numistaKeyID(keys[slot-1])
}

// NewNumistaUsageService creates the service; settings and logger may be nil.
func NewNumistaUsageService(repo *repository.NumistaUsageRepository, settings *SettingsService, logger *Logger) *NumistaUsageService {
	return &NumistaUsageService{repo: repo, settings: settings, logger: logger, now: time.Now, refusingUntil: map[string]time.Time{}}
}

// Record counts a request made now with a key (slot 1 the first, 2 the
// first reserve…), of a kind (models.NumistaRequest…), made in the
// background or by hand.
func (s *NumistaUsageService) Record(slot int, kind string, background bool) {
	keyID := s.keyIDAt(slot)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	month := now.Format("2006-01")
	if err := s.repo.Add(month, kind, background, now); err != nil && s.logger != nil {
		s.logger.Warn("numista", "Could not count a Numista request: %v", err)
	}
	if keyID != "" {
		if err := s.repo.AddKey(month, keyID, now); err != nil && s.logger != nil {
			s.logger.Warn("numista", "Could not count a Numista request of key %d: %v", slot, err)
		}
	}
}

// Refused notes that Numista refused a key's request for its quota, and
// said to wait retryAfter (0 when it did not say): until then that key's
// requests are not sent, so a page opened again or a batch does not ask in
// vain; another key may still be.
func (s *NumistaUsageService) Refused(slot int, retryAfter time.Duration) {
	if retryAfter <= 0 {
		retryAfter = numistaRefusalPause
	}
	retryAfter = min(retryAfter, numistaMaxRefusalPause)
	keyID := s.keyIDAt(slot)
	s.mu.Lock()
	defer s.mu.Unlock()
	if until := s.now().Add(retryAfter); until.After(s.refusingUntil[keyID]) {
		s.refusingUntil[keyID] = until
	}
	if s.logger != nil {
		s.logger.Warn("numista", "Numista refused a request of key %d for its quota; none of that key is sent until %s", slot, s.refusingUntil[keyID].UTC().Format(time.RFC3339))
	}
}

// RefusingUntil is when a key's requests may be sent again after Numista
// refused one for its quota; the zero time when they may now.
func (s *NumistaUsageService) RefusingUntil(slot int) time.Time {
	keyID := s.keyIDAt(slot)
	s.mu.Lock()
	defer s.mu.Unlock()
	until := s.refusingUntil[keyID]
	if !s.now().Before(until) {
		return time.Time{}
	}
	return until
}

// Usable tells whether a request may use a key now, of the keys set the
// last (last its slot): not while Numista refuses it; a key with another
// after it, until its month's quota is used up; the last, by hand always (as
// long as Numista takes them), in the background until the share of the
// quota they may use.
func (s *NumistaUsageService) Usable(slot, last int, background bool) bool {
	if !s.RefusingUntil(slot).IsZero() {
		return false
	}
	limit := s.limit()
	used := s.keyRequests(s.now().UTC().Format("2006-01"))[slot]
	switch {
	case slot < last:
		return used < limit
	case background:
		return used < limit*numistaBackgroundShare/100
	}
	return true
}

// keyRequests is the month's count of each key set, by its place: as
// counted by its fingerprint; the first's with the month's requests counted
// by no key (made before the keys were counted apart, or with a key since
// taken away).
func (s *NumistaUsageService) keyRequests(month string) map[int]int {
	usage, err := s.repo.Month(month)
	if err != nil && s.logger != nil {
		s.logger.Warn("numista", "Could not read the Numista request count: %v", err)
	}
	byKey, err := s.repo.KeyMonth(month)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("numista", "Could not read the Numista request count by key: %v", err)
		}
		byKey = map[string]int{}
	}
	counts := map[int]int{}
	counted := 0
	for _, slot := range s.slots() {
		if keyID := s.keyIDAt(slot); keyID != "" {
			counts[slot] = byKey[keyID]
			counted += byKey[keyID]
		}
	}
	first := s.slots()[0]
	counts[first] += max(0, usage.Requests-counted)
	return counts
}

// slots are the keys set, by their place: the first is 1, the first
// reserve 2…; the first alone when none is set (nothing is asked then).
func (s *NumistaUsageService) slots() []int {
	if s.settings == nil {
		return []int{1}
	}
	slots := []int{}
	for i, key := range s.settings.NumistaAPIKeys() {
		if key != "" {
			slots = append(slots, i+1)
		}
	}
	if len(slots) == 0 {
		return []int{1}
	}
	return slots
}

// Usage is this month's count against the quota: every key's when reserves
// are set, each key's apart.
func (s *NumistaUsageService) Usage() models.NumistaUsageSummary {
	month := s.now().UTC().Format("2006-01")
	usage, err := s.repo.Month(month)
	if err != nil && s.logger != nil {
		s.logger.Warn("numista", "Could not read the Numista request count: %v", err)
	}
	limit := s.limit()
	slots := s.slots()
	last := slots[len(slots)-1]
	counts := s.keyRequests(month)
	keys := make([]models.NumistaKeyCount, 0, len(slots))
	backgroundPaused, refusedUntil := true, time.Time{}
	allRefused := true
	for _, slot := range slots {
		key := models.NumistaKeyCount{Slot: slot, Requests: counts[slot], Limit: limit}
		if until := s.RefusingUntil(slot); !until.IsZero() {
			until = until.UTC()
			key.PausedUntil = &until
			if refusedUntil.IsZero() || until.Before(refusedUntil) {
				refusedUntil = until
			}
		} else {
			allRefused = false
		}
		if s.Usable(slot, last, true) {
			backgroundPaused = false
		}
		keys = append(keys, key)
	}
	total := limit * len(slots)
	summary := models.NumistaUsageSummary{
		Month: month, Requests: usage.Requests, Limit: total, PauseAt: total - limit + limit*numistaBackgroundShare/100,
		BackgroundPaused: backgroundPaused,
		Searches:         usage.Searches, Types: usage.Types, Issues: usage.Issues, Prices: usage.Prices, Other: usage.Other, Background: usage.Background,
		Keys: keys,
	}
	// Every key refused: none is sent until the first may again.
	if allRefused && !refusedUntil.IsZero() {
		summary.PausedUntil = &refusedUntil
	}
	return summary
}

// BackgroundPaused tells whether requests made in the background wait for
// next month: no key may take them.
func (s *NumistaUsageService) BackgroundPaused() bool {
	return s.Usage().BackgroundPaused
}

// KeyCount is how many Numista keys are set (at least one).
func (s *NumistaUsageService) KeyCount() int {
	return len(s.slots())
}

func (s *NumistaUsageService) limit() int {
	if s.settings == nil {
		return defaultNumistaMonthlyLimit
	}
	limit, err := strconv.Atoi(strings.TrimSpace(s.settings.GetSetting(SettingNumistaMonthlyLimit)))
	if err != nil || limit <= 0 {
		return defaultNumistaMonthlyLimit
	}
	return limit
}
