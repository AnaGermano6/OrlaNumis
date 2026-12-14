package services

import (
	"errors"
	"sync"
	"time"

	"github.com/briandenicola/ancient-coins-api/repository"
)

// BulkUndoTTL is how long the last bulk change of a user can be undone.
const BulkUndoTTL = 10 * time.Minute

// ErrNothingToUndo is returned when the change asked for is not the user's
// last bulk change any more, or is too old.
var ErrNothingToUndo = errors.New("nothing to undo")

// BulkUndoService keeps, for a while, what the last bulk change of each user
// replaced, so it can be put back: the grades, themes, rarities,
// presentations, monetary systems or trade-list places the coins had, or the
// set they were added to. A change sent in several requests (a selection of
// more than 200, or the suggestions of several themes at once) is one change
// when they carry the same key. Kept in memory: a restart forgets it.
type BulkUndoService struct {
	coins *repository.CoinRepository
	sets  *repository.SetRepository
	now   func() time.Time

	mu   sync.Mutex
	last map[uint]*bulkChange
}

// bulkChange is what one bulk change replaced.
type bulkChange struct {
	key string
	// field is a column bulk actions set, "for_trade", or "set" (setID).
	field string
	setID uint
	// before is each changed coin's value before it ("" for a coin added to
	// the set).
	before map[uint]string
	at     time.Time
}

// NewBulkUndoService creates the service.
func NewBulkUndoService(coins *repository.CoinRepository, sets *repository.SetRepository) *BulkUndoService {
	return &BulkUndoService{coins: coins, sets: sets, now: time.Now, last: map[uint]*bulkChange{}}
}

// Track runs change, a bulk change of field (or the set setID) of the user's
// coins among coinIDs, and keeps what it replaced under key. undoable tells
// whether the change of that key can be undone (something changed, in this
// request or an earlier one with the same key).
func (s *BulkUndoService) Track(userID uint, key, field string, setID uint, coinIDs []uint, change func() (int64, error)) (affected int64, undoable bool, err error) {
	before, readErr := s.values(userID, field, setID, coinIDs)
	affected, err = change()
	if err != nil || readErr != nil || key == "" {
		return affected, false, err
	}
	after, readErr := s.values(userID, field, setID, coinIDs)
	if readErr != nil {
		return affected, false, nil
	}
	changed := map[uint]string{}
	for id, value := range before {
		if now, ok := after[id]; ok && now != value {
			changed[id] = value
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	last := s.last[userID]
	if last != nil && last.key == key && last.field == field && last.setID == setID && now.Sub(last.at) <= BulkUndoTTL {
		// Another request of the same change: what the first one replaced stays.
		for id, value := range changed {
			if _, seen := last.before[id]; !seen {
				last.before[id] = value
			}
		}
		last.at = now
		return affected, len(last.before) > 0, nil
	}
	if len(changed) > 0 {
		s.last[userID] = &bulkChange{key: key, field: field, setID: setID, before: changed, at: now}
	}
	return affected, len(changed) > 0, nil
}

// Undo puts back what the user's last bulk change, the one of key, replaced,
// and returns how many coins changed back. It can be undone once.
func (s *BulkUndoService) Undo(userID uint, key string) (int64, error) {
	s.mu.Lock()
	last := s.last[userID]
	if last == nil || key == "" || last.key != key || s.now().Sub(last.at) > BulkUndoTTL {
		s.mu.Unlock()
		return 0, ErrNothingToUndo
	}
	delete(s.last, userID)
	s.mu.Unlock()

	if last.field == "set" {
		ids := make([]uint, 0, len(last.before))
		for id := range last.before {
			ids = append(ids, id)
		}
		return s.sets.BulkRemoveCoinsFromSet(ids, last.setID, userID)
	}
	byValue := map[string][]uint{}
	for id, value := range last.before {
		byValue[value] = append(byValue[value], id)
	}
	var restored int64
	for value, ids := range byValue {
		var count int64
		var err error
		if last.field == "for_trade" {
			count, err = s.coins.BulkSetForTrade(ids, userID, value == "true")
		} else {
			count, err = s.coins.BulkSetColumn(ids, userID, last.field, value)
		}
		if err != nil {
			return restored, err
		}
		restored += count
	}
	return restored, nil
}

func (s *BulkUndoService) values(userID uint, field string, setID uint, coinIDs []uint) (map[uint]string, error) {
	if field == "set" {
		return s.sets.SetMembers(coinIDs, setID, userID)
	}
	return s.coins.BulkColumnValues(coinIDs, userID, field)
}
