package usecase

import (
	"sync"
	"testing"
	"time"
)

func TestDailyLimiter(t *testing.T) {
	day1 := time.Date(2026, 12, 12, 23, 59, 0, 0, time.UTC)
	day2 := day1.Add(2 * time.Minute)

	t.Run("allows up to the limit per user per day", func(t *testing.T) {
		l := NewDailyLimiter(2)
		for i := range 2 {
			if !l.Allow(1, day1) {
				t.Fatalf("request %d within the limit was refused", i+1)
			}
		}
		if l.Allow(1, day1) {
			t.Error("the request over the limit was allowed")
		}
		if !l.Allow(2, day1) {
			t.Error("another user was refused")
		}
	})

	t.Run("starts over on a new day", func(t *testing.T) {
		l := NewDailyLimiter(1)
		l.Allow(1, day1)
		if l.Allow(1, day1) {
			t.Fatal("the request over the limit was allowed")
		}
		if !l.Allow(1, day2) {
			t.Error("the first request of the next day was refused")
		}
	})

	t.Run("a refused request does not use up the next day", func(t *testing.T) {
		l := NewDailyLimiter(1)
		for range 5 {
			l.Allow(1, day1)
		}
		if !l.Allow(1, day2) {
			t.Error("the first request of the next day was refused")
		}
	})

	for _, limit := range []int{0, -1} {
		if NewDailyLimiter(limit).Allow(1, day1) {
			t.Errorf("limit %d allowed a request", limit)
		}
	}

	t.Run("counts exactly under concurrent use", func(t *testing.T) {
		const limit = 50
		l := NewDailyLimiter(limit)
		var wg sync.WaitGroup
		var mu sync.Mutex
		allowed := 0
		for range 200 {
			wg.Go(func() {
				if l.Allow(1, day1) {
					mu.Lock()
					allowed++
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		if allowed != limit {
			t.Errorf("allowed = %d, want %d", allowed, limit)
		}
	})
}
