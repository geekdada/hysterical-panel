// Package cache provides a bounded, concurrency-safe in-process TTL cache
// with singleflight deduplication and generation-guarded invalidation.
package cache

import (
	"container/list"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type entry[K comparable, V any] struct {
	key       K
	value     V
	expiresAt time.Time
}

// Store is an in-process LRU + TTL cache. A nil Store acts as a pass-through
// so callers without an initialized cache incur no nil checks.
type Store[K comparable, V any] struct {
	mu         sync.Mutex
	maxEntries int
	now        func() time.Time
	gen        uint64
	items      map[K]*list.Element
	order      *list.List
	sf         singleflight.Group
}

// New returns a Store bounded to maxEntries (minimum 1).
func New[K comparable, V any](maxEntries int) *Store[K, V] {
	return NewWithClock[K, V](maxEntries, time.Now)
}

// NewWithClock returns a Store with a custom clock, intended for tests.
func NewWithClock[K comparable, V any](maxEntries int, now func() time.Time) *Store[K, V] {
	if maxEntries < 1 {
		maxEntries = 1
	}
	if now == nil {
		now = time.Now
	}
	return &Store[K, V]{
		maxEntries: maxEntries,
		now:        now,
		items:      make(map[K]*list.Element),
		order:      list.New(),
	}
}

// Get returns the cached value if present and unexpired.
func (s *Store[K, V]) Get(key K) (V, bool) {
	var zero V
	if s == nil {
		return zero, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(key, s.now())
}

func (s *Store[K, V]) getLocked(key K, now time.Time) (V, bool) {
	var zero V
	elem, ok := s.items[key]
	if !ok {
		return zero, false
	}
	ent := elem.Value.(*entry[K, V])
	if !now.Before(ent.expiresAt) {
		s.removeElementLocked(elem)
		return zero, false
	}
	s.order.MoveToFront(elem)
	return ent.value, true
}

// Set stores key with the given TTL. Non-positive TTL deletes any existing entry.
func (s *Store[K, V]) Set(key K, value V, ttl time.Duration) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ttl <= 0 {
		s.deleteLocked(key)
		return
	}
	s.setLocked(key, value, s.now().Add(ttl))
}

func (s *Store[K, V]) setLocked(key K, value V, expiresAt time.Time) {
	if elem, ok := s.items[key]; ok {
		ent := elem.Value.(*entry[K, V])
		ent.value = value
		ent.expiresAt = expiresAt
		s.order.MoveToFront(elem)
		return
	}
	if len(s.items) >= s.maxEntries {
		s.evictExpiredLocked(s.now())
	}
	for len(s.items) >= s.maxEntries {
		oldest := s.order.Back()
		if oldest == nil {
			break
		}
		s.removeElementLocked(oldest)
	}
	elem := s.order.PushFront(&entry[K, V]{key: key, value: value, expiresAt: expiresAt})
	s.items[key] = elem
}

// Delete removes key and bumps the generation so any in-flight load started
// before the invalidation will not repopulate stale data.
func (s *Store[K, V]) Delete(key K) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gen++
	s.deleteLocked(key)
}

func (s *Store[K, V]) deleteLocked(key K) {
	if elem, ok := s.items[key]; ok {
		s.removeElementLocked(elem)
	}
}

// Clear removes every entry and bumps the generation.
func (s *Store[K, V]) Clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gen++
	s.items = make(map[K]*list.Element)
	s.order.Init()
}

// SetIfGeneration stores key with the given TTL only if ttl > 0 and the store's
// generation still matches gen. Returns true if the entry was stored.
func (s *Store[K, V]) SetIfGeneration(key K, value V, ttl time.Duration, gen uint64) bool {
	if s == nil || ttl <= 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gen != gen {
		return false
	}
	s.setLocked(key, value, s.now().Add(ttl))
	return true
}

// Generation returns the store's current invalidation generation. Callers that
// load values outside GetOrLoad can capture this before reading from the backing
// store and pass it to SetIfGeneration to avoid repopulating stale entries after
// a concurrent invalidation.
func (s *Store[K, V]) Generation() uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gen
}

// BumpGeneration prevents any currently in-flight GetOrLoad call from storing
// its result into the cache without evicting existing entries.
func (s *Store[K, V]) BumpGeneration() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gen++
}

// GetOrLoad returns a cached value or deduplicates concurrent misses via
// singleflight. Returning ttl <= 0 skips storing the loaded value.
func (s *Store[K, V]) GetOrLoad(key K, sfKey string, load func() (V, time.Duration, error)) (V, error) {
	if s == nil {
		v, _, err := load()
		return v, err
	}

	s.mu.Lock()
	if v, ok := s.getLocked(key, s.now()); ok {
		s.mu.Unlock()
		return v, nil
	}
	gen := s.gen
	s.mu.Unlock()

	type loadResult struct {
		value V
	}
	scopedSFKey := strconv.FormatUint(gen, 10) + "\x00" + sfKey
	res, err, _ := s.sf.Do(scopedSFKey, func() (any, error) {
		s.mu.Lock()
		if v, ok := s.getLocked(key, s.now()); ok {
			s.mu.Unlock()
			return loadResult{value: v}, nil
		}
		startGen := s.gen
		s.mu.Unlock()

		v, ttl, err := load()
		if err != nil {
			return nil, err
		}
		if ttl > 0 {
			s.mu.Lock()
			if s.gen == startGen {
				s.setLocked(key, v, s.now().Add(ttl))
			}
			s.mu.Unlock()
		}
		return loadResult{value: v}, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}
	return res.(loadResult).value, nil
}

// Len returns the number of stored entries, including any not yet lazily expired.
func (s *Store[K, V]) Len() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.items)
}

func (s *Store[K, V]) removeElementLocked(elem *list.Element) {
	ent := elem.Value.(*entry[K, V])
	delete(s.items, ent.key)
	s.order.Remove(elem)
}

func (s *Store[K, V]) evictExpiredLocked(now time.Time) {
	for elem := s.order.Back(); elem != nil; {
		prev := elem.Prev()
		ent := elem.Value.(*entry[K, V])
		if !now.Before(ent.expiresAt) {
			s.removeElementLocked(elem)
		}
		elem = prev
	}
}
