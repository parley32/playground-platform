# Timers: `time.Timer`, `.C`, `time.After`

**Summary:** A timer is a struct with a channel field `C`. When it fires, the
runtime sends the current time on `C`. You wait for a timer by **receiving from
`timer.C`**. Holding the timer, or sending it somewhere, waits for nothing.

Your aha (2026-11-30): "I'd used `timer.C` without any clue that that was the
timer channel. Was getting rather confused how to get the timer value." There
is no timer value to get. `C` *is* the thing you wait on.

## Key points
- `t := time.NewTimer(d)` starts the clock now. `<-t.C` blocks until `d` has passed.
- `time.After(d)` = `time.NewTimer(d).C`. Handy as a `select` case, but you
  can't `Stop` it. Since Go 1.23 that's fine: an unfired timer nobody
  references is garbage-collected, so no leak.
- `t.Stop()` is still worth it with `NewTimer` when you leave early (another
  `select` case won), or when you need the timer to definitely not fire.
- **Nil channel = case switched off.** Receiving from a nil channel blocks
  forever, so `var wake <-chan time.Time` left nil means only the other cases
  (e.g. `ctx.Done()`) can win. Used for "no token will ever come" (`rate == 0`).
- **Inject it for tests:** a field `after func(time.Duration) <-chan time.Time`
  (real: `time.After`). The fake records `d`, and returns either a channel that
  already holds a value (fires now) or nil (never fires).
- On its own line, `<-time.After(d)` is just `time.Sleep(d)` (staticcheck S1037).
  Only useful as one case of a `select`.
- A bounded wait is a `select` between the thing you want and `<-t.C`.

## Minimal example
```go
timer := time.NewTimer(2 * time.Second)
defer timer.Stop()

select {
case <-timer.C:
    close(done) // deadline passed
case <-exited:
    // finished first, nothing to do
}
```

## Common mistakes
- Sending a `*time.Timer` over a channel and treating the receive as "the
  deadline fired". It fires immediately, when the send happens.
- `case ch <- time.NewTimer(d):`, a send, not a wait. If nobody reads `ch`,
  that case never goes ahead.
- `time.After(d)` as a bare statement: creates the channel and throws it away.
- `time.Sleep` in code that should be cancellable. Use `select` with `ctx.Done()`.

## Seen in
- `phase3-linux-networking/worker-pool` (`jobWork`, the shutdown deadline in `run`)
- [2026-11-26](../days/2026-11-26.md) (one-shot `jobDeadline`), [2026-11-30](../days/2026-11-30.md)
- `phase3-linux-networking/token-bucket-limiter` (`Wait`, nil `wake`, injected `after`), [2026-12-09](../days/2026-12-09.md)
- Related: [context cancellation](context-cancellation.md)
