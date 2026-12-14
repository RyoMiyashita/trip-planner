package usecase

import (
	"sync"
	"time"
)

// DailyLimiter allows each user a fixed number of requests per calendar day.
//
// The counts live in memory, so they reset when the server restarts and are
// not shared between server instances. That is enough to cap AI cost while the
// API runs as a single process; move the counts to the database before running
// more than one instance.
type DailyLimiter struct {
	limit int

	mu     sync.Mutex
	day    string
	counts map[uint64]int
}

// NewDailyLimiter returns a limiter allowing limit requests per user per day.
// A limit of zero or less allows nothing.
func NewDailyLimiter(limit int) *DailyLimiter {
	return &DailyLimiter{limit: limit, counts: make(map[uint64]int)}
}

// Allow records one request for the user and reports whether it is within
// today's limit. The day changes at midnight in now's location.
func (l *DailyLimiter) Allow(userID uint64, now time.Time) bool {
	day := now.Format("2006-01-02")

	l.mu.Lock()
	defer l.mu.Unlock()

	if day != l.day {
		l.day = day
		l.counts = make(map[uint64]int)
	}
	if l.counts[userID] >= l.limit {
		return false
	}
	l.counts[userID]++
	return true
}
