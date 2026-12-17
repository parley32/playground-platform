# Token bucket rate limiting

**Summary:** A bucket holds up to `burst` tokens and refills at `rate` per
second; each event takes a token. Your limiter and `golang.org/x/time/rate`
both do this. The interesting part is *how* they refill, wait and handle time.

## Key points
- **Refill lazily, not with a ticker:** `tokens += elapsed × rate`, capped at
  `burst`, worked out on each call. No goroutine to stop or leak, fractional
  tokens, and an idle limiter costs nothing. Guard `elapsed < 0` if callers can
  pass the time.
- **Calculate, then commit:** `rate`'s `advance` *returns* the new count and
  leaves saving it to the caller, so the caller can look (`Tokens()`) or back
  out (deadline too close) without changing state.
- **Reserve into debt instead of retrying:** take the tokens now, even if the
  count goes negative; wait = `|tokens| / rate`, worked out once under the lock,
  slept without it. Later callers wait on top of the debt, which gives arrival
  order without a queue and no starvation. Cancel gives back only what nobody
  has reserved since.
- **Retry loop (yours):** sleep until a token *should* exist, then check again.
  Another caller can take it first, so a waiter can starve.
- **Fail early:** if the wait ends after `ctx`'s deadline, return now. Wrap
  `context.DeadlineExceeded` with `%w` so `errors.Is` still matches.
- **Testable time:** inject a clock in the constructor (yours: `now`, `after`),
  or take `t time.Time` per call (`AllowN(t, n)`). Per call, any caller can
  supply time (tests, replays), but the API doubles in size. Timers are
  behaviour, so they're still injected.
- **`type Limit float64`:** a `float64` variable needs an explicit conversion;
  `Every(100*time.Millisecond)` states the unit; `Inf` = no limit.

## Minimal example
```go
lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 5) // 10/s, burst 5
if err := lim.Wait(ctx); err != nil { return err }
```

## Common mistakes
- Creating the timer while holding the lock: only the arithmetic needs it.
- Calling `WaitN` with `n > burst`: it can never succeed, so it errors immediately.

Seen in: `phase3-linux-networking/token-bucket-limiter` (2026-12-01 to 12-09),
[day 2026-12-17 (session 3)](../days/2026-12-17.md). Related:
[timers](timers.md), [mutexes-and-waitgroups](mutexes-and-waitgroups.md),
[error-handling](error-handling.md).
