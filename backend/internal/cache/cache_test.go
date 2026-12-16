package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreSetGetAndExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewWithClock[string, int](10, func() time.Time { return now })

	s.Set("a", 42, 10*time.Second)
	if v, ok := s.Get("a"); !ok || v != 42 {
		t.Fatalf("Get(a) = (%d, %v), want (42, true)", v, ok)
	}

	now = now.Add(10 * time.Second)
	if _, ok := s.Get("a"); ok {
		t.Fatal("expected entry to expire at exact TTL boundary")
	}
}

func TestStoreEvictsLRUWhenBounded(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewWithClock[string, int](2, func() time.Time { return now })

	s.Set("a", 1, time.Minute)
	s.Set("b", 2, time.Minute)
	// Touch "a" so "b" becomes least-recently used.
	if _, ok := s.Get("a"); !ok {
		t.Fatal("expected hit on a")
	}
	s.Set("c", 3, time.Minute)

	if _, ok := s.Get("b"); ok {
		t.Fatal("expected LRU entry b to be evicted")
	}
	if v, ok := s.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%d, %v), want (1, true)", v, ok)
	}
	if v, ok := s.Get("c"); !ok || v != 3 {
		t.Fatalf("Get(c) = (%d, %v), want (3, true)", v, ok)
	}
}

func TestStoreSingleflightDeduplicatesConcurrentMisses(t *testing.T) {
	s := New[string, string](16)
	var loads atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})

	const callers = 8
	var wg sync.WaitGroup
	results := make([]string, callers)
	for i := range callers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			v, err := s.GetOrLoad("k", "k", func() (string, time.Duration, error) {
				if loads.Add(1) == 1 {
					close(started)
				}
				<-release
				return "loaded", time.Minute, nil
			})
			if err != nil {
				t.Errorf("GetOrLoad error: %v", err)
			}
			results[idx] = v
		}(i)
	}

	<-started
	close(release)
	wg.Wait()

	if got := loads.Load(); got != 1 {
		t.Fatalf("load count = %d, want 1", got)
	}
	for i, v := range results {
		if v != "loaded" {
			t.Fatalf("caller %d got %q, want loaded", i, v)
		}
	}
}

func TestStoreGenerationPreventsStaleRepopulation(t *testing.T) {
	s := New[string, string](16)
	started := make(chan struct{})
	release := make(chan struct{})

	done := make(chan struct{})
	go func() {
		defer close(done)
		v, err := s.GetOrLoad("k", "k", func() (string, time.Duration, error) {
			close(started)
			<-release
			return "stale", time.Minute, nil
		})
		if err != nil || v != "stale" {
			t.Errorf("in-flight load got (%q, %v), want (stale, nil)", v, err)
		}
	}()

	<-started
	s.Delete("k")
	close(release)
	<-done

	if _, ok := s.Get("k"); ok {
		t.Fatal("stale in-flight load should not populate cache after invalidation")
	}
}

func TestStoreErrorsAndNonPositiveTTLNotCached(t *testing.T) {
	s := New[string, string](16)
	boom := errors.New("boom")

	if _, err := s.GetOrLoad("err", "err", func() (string, time.Duration, error) {
		return "", time.Minute, boom
	}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if _, ok := s.Get("err"); ok {
		t.Fatal("errors must not be cached")
	}

	v, err := s.GetOrLoad("skip", "skip", func() (string, time.Duration, error) {
		return "once", 0, nil
	})
	if err != nil || v != "once" {
		t.Fatalf("got (%q, %v), want (once, nil)", v, err)
	}
	if _, ok := s.Get("skip"); ok {
		t.Fatal("non-positive TTL must not be cached")
	}
}

func TestNilStoreActsAsPassThrough(t *testing.T) {
	var s *Store[string, int]
	s.Set("a", 1, time.Minute)
	if _, ok := s.Get("a"); ok {
		t.Fatal("nil store must not return hits")
	}
	s.Delete("a")
	s.Clear()
	v, err := s.GetOrLoad("a", "a", func() (int, time.Duration, error) {
		return 7, time.Minute, nil
	})
	if err != nil || v != 7 {
		t.Fatalf("nil store GetOrLoad = (%d, %v), want (7, nil)", v, err)
	}
}
