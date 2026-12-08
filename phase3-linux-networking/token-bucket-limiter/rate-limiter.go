package tokenbucketlimiter

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.Mutex // guarding tokens & last
	tokens float64
	last   time.Time
	rate   float64
	burst  int
	now    func() time.Time
	after  func(time.Duration) <-chan time.Time
}

func newWithClock(rate float64, burst int, nowFunc func() time.Time) *Limiter {
	if rate < 0 {
		panic(fmt.Sprintf("tokenbucketlimiter: rate can't be < 0, got %f", rate))
	}
	if burst <= 0 {
		panic(fmt.Sprintf("tokenbucketlimiter: burst can't be <= 0, got %d", burst))
	}
	return &Limiter{
		tokens: float64(burst),
		rate:   rate,
		burst:  burst,
		last:   nowFunc(),
		now:    nowFunc,
	}
}

func New(rate float64, burst int) *Limiter {
	return newWithClock(rate, burst, time.Now)
}

func (l *Limiter) takeTokenIfAvailable() bool {
	if l.tokens >= 1 {
		l.tokens--
		return true
	}
	return false
}

func (l *Limiter) refillTokens() {
	currentTime := l.now()
	tokens := l.tokens + l.rate*(currentTime.Sub(l.last).Seconds())
	l.tokens = min(float64(l.burst), tokens)
	l.last = currentTime
}

func (l *Limiter) Wait(ctx context.Context) error {
	for {
		l.mu.Lock()
		l.refillTokens()
		if l.takeTokenIfAvailable() {
			l.mu.Unlock()
			return nil
		}
		var wake <-chan time.Time
		var timer *time.Timer
		if l.rate > 0 {
			timeToNextToken := time.Duration(((1 - l.tokens) / l.rate) * float64(time.Second))
			timer = time.NewTimer(timeToNextToken)
			wake = timer.C
		}
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return ctx.Err()
		case <-wake:
		}
	}
}

func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refillTokens()
	return l.takeTokenIfAvailable()
}
