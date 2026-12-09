package tokenbucketlimiter

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	t         time.Time
	lastAfter time.Duration
	stuck     bool
}

func (clock *fakeClock) Now() time.Time {
	return clock.t
}

func (clock *fakeClock) Advance(d time.Duration) {
	clock.t = clock.t.Add(d)
}

func (clock *fakeClock) After(d time.Duration) <-chan time.Time {
	var timeValue <-chan time.Time
	clock.lastAfter = d
	if !clock.stuck {
		after := make(chan time.Time, 1)
		clock.Advance(d)
		after <- clock.Now()
		timeValue = after
	}
	return timeValue
}

func newTestLimiter(t *testing.T, isStuck bool) (l *Limiter, clock *fakeClock) {
	t.Helper()
	clock = &fakeClock{t: time.Unix(0, 0)}
	clock.stuck = isStuck
	rate := 2.0
	burst := 3
	l = newWithClock(rate, burst, clock.Now, clock.After)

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
	limiter, _ := newTestLimiter(t, false)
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
	limiter, clock := newTestLimiter(t, false)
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
	limiter, clock := newTestLimiter(t, false)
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
	limiter, _ := newTestLimiter(t, false)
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

func TestWait(t *testing.T) {
	limiter, _ := newTestLimiter(t, false)
	if err := limiter.Wait(context.Background()); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
}

func TestWaitNilRate(t *testing.T) {
	limiter, _ := newTestLimiter(t, false)
	limiter.rate = 0
	limiter.burst = 1
	if !limiter.Allow() {
		t.Fatalf("want true, got false")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := limiter.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context canceled, got %v", err)
	}
}

func TestWaitSelectSuccess(t *testing.T) {
	limiter, clock := newTestLimiter(t, false)
	drainLimiter(t, limiter)

	if err := limiter.Wait(context.Background()); err != nil {
		t.Errorf("want error nil, got: %v", err)
	}
	if clock.lastAfter != time.Duration(0.5*float64(time.Second)) {
		t.Fatalf("want clock to move forward 0.5s, got: %fs", clock.lastAfter.Seconds())
	}
	if limiter.Allow() {
		t.Fatalf("want false, got true")
	}

}

func TestWaitBlocked(t *testing.T) {
	limiter, clock := newTestLimiter(t, true)
	ctx, cancel := context.WithCancel(context.Background())
	drainLimiter(t, limiter)
	cancel()
	if err := limiter.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("want context canceled, got: %v", err)
	}
	if clock.lastAfter != time.Duration(0.5*float64(time.Second)) {
		t.Fatalf("want Wait to request a 0.5s timer")
	}
}

// Benchmarks

func BenchmarkAllow(b *testing.B) {
	l := New(1e9, 1e9)
	for b.Loop() {
		l.Allow()
	}
}

func BenchmarkWait(b *testing.B) {
	l := New(1e2, 1e9)
	l.tokens = 1
	for b.Loop() {
		if err := l.Wait(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAllowParallel(b *testing.B) {
	l := New(1e9, 1e9)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l.Allow()
		}
	})
}
