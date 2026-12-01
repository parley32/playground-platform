package tokenbucketlimiter

import (
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	t time.Time
}

func (clock *fakeClock) Now() time.Time {
	return clock.t
}

func (clock *fakeClock) Advance(d time.Duration) {
	clock.t = clock.t.Add(d)
}

func newTestLimiter(t *testing.T) (l *Limiter, clock *fakeClock) {
	t.Helper()
	clock = &fakeClock{t: time.Unix(0, 0)}
	rate := 2.0
	burst := 3
	l = newWithClock(rate, burst, clock.Now)

	return l, clock
}

func drainLimiter(t *testing.T, l *Limiter) {
	t.Helper()
	for n := range l.burst {
		if !l.Allow() {
			t.Fatalf("call %d: wanted true, got false", n+1)
		}
	}

	if l.Allow() {
		t.Fatalf("call %d: wanted false, got true", l.burst+1)
	}
}

func TestAllowForBurst(t *testing.T) {
	limiter, _ := newTestLimiter(t)
	for n := range limiter.burst {
		if !limiter.Allow() {
			t.Fatalf("call %d: wanted true, got false", n+1)
		}
	}

	if limiter.Allow() {
		t.Fatalf("call %d: wanted false, got true", limiter.burst+1)
	}
}

func TestAllowAfterClockAdvance(t *testing.T) {
	limiter, clock := newTestLimiter(t)
	drainLimiter(t, limiter)

	clock.Advance(500 * time.Millisecond)
	if !limiter.Allow() {
		t.Fatalf("call %d: wanted true, got false", limiter.burst+2)
	}

	if limiter.Allow() {
		t.Fatalf("call %d: wanted false, got true", limiter.burst+3)
	}
}

func TestBurstSizeLimit(t *testing.T) {
	limiter, clock := newTestLimiter(t)
	drainLimiter(t, limiter)

	clock.Advance(1 * time.Hour)
	for n := range limiter.burst {
		if !limiter.Allow() {
			t.Fatalf("call %d: wanted true, got false", n+5)
		}
	}

	if limiter.Allow() {
		t.Fatalf("call %d: wanted false, got true", limiter.burst+5)
	}
}

func TestAllowConcurrent(t *testing.T) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	limiter, _ := newTestLimiter(t)
	totalAllowed := 0
	for range 100 {
		wg.Go(func() {
			if limiter.Allow() {
				mu.Lock()
				totalAllowed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if totalAllowed != limiter.burst {
		t.Fatalf("goroutine number error, want: %d, got: %d", limiter.burst, totalAllowed)
	}
}
