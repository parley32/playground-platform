# Pipelines, fan-out and fan-in

**Summary:** A pipeline is a chain of stages joined by channels. Each stage
starts its own goroutine, returns its output channel straight away, and closes
that channel when it's done. Fan-out means several workers read one input.
Fan-in (`merge`) joins their outputs into one channel that has a single closer.

## Key points
- **Stage shape:** `func stage(ctx, in <-chan int) <-chan int`. Make `out`,
  start a goroutine that reads `in`, sends to `out` and `close(out)`s, then
  `return out`. The caller doesn't need its own `go`, because the stage
  already starts one.
- **Every send and receive goes in a `select` with `<-ctx.Done()`.** If one
  doesn't, that goroutine blocks for good once the reader stops after a cancel.
- **Only the sender closes, and only once.** With several workers, each owns
  its own output; `merge` is the single closer.
- **`merge`:** one forwarding goroutine per input plus a `WaitGroup`, and one
  extra goroutine that runs `wg.Wait()` and then `close(out)`. With no inputs
  it returns a channel that's already closed.
- **Sink:** the last stage (`sum`) returns a value, not a channel.
- **Order:** fan-in mixes values from different workers, so check a sum or a
  sorted slice, not the order.

## Minimal example
```go
in := gen(ctx, 1, 2, 3, 4)
var outs []<-chan int
for range 3 { outs = append(outs, square(ctx, in)) } // fan-out
total := sum(ctx, merge(ctx, outs...))                // fan-in + sink
```

## Testing for leaks
In `synctest.Test`, build the pipeline, read one value, `cancel()`, and stop
reading. The test fails if any goroutine stays blocked. Then remove one
`ctx.Done()` case and check that the test goes red.

## Common mistakes
- Several workers each calling `close` on a shared output (panic: close of closed channel).
- Wrapping a stage in `go`/`wg.Go` and appending to a shared slice (data race).
- `[]chan int` where the stages return `<-chan int`; leaving out `...` on a variadic call.
- Testing `merge` only through a sum: a lost value plus a duplicate can still add up.

## Seen in
- `phase3-linux-networking/pipeline`, [2026-12-10](../days/2026-12-10.md)
- Related: [channels](channels.md), [context](context-cancellation.md), worker pool [2026-11-30](../days/2026-11-30.md)
