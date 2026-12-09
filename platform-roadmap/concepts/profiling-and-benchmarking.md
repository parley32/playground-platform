# Profiling and benchmarking: `testing.B`, `pprof`

**Summary:** A benchmark says *how much* one call costs (ns/op, B/op, allocs/op).
A profile says *where* the time goes. Measure first, predict before you run,
and be suspicious of numbers that look too good.

Your aha (2026-12-09): ns/op going *down* on a mutex-guarded `Allow` meant the
benchmark was wrong (one limiter per goroutine), not that the code scaled.

## Key points
- `func BenchmarkX(b *testing.B)`, setup first, then `for b.Loop() { ... }`
  (Go 1.24+). Only the loop is timed.
- Run: `go test -run='^$' -bench=. -benchmem .` (a package path, not a binary).
  `-count=5` for noise, never `-race`.
- **allocs/op** = heap allocations per call. `go build -gcflags=-m` shows what
  escapes. 0 is normal for code that only touches existing structs and locals.
- **`b.RunParallel(func(pb *testing.PB) { for pb.Next() {...} })`**: the func
  runs once per goroutine, so shared state goes *before* it. ns/op = wall time
  / total calls; `-cpu=1,2,4,8` shows scaling.
- **CPU profile** (`-cpuprofile cpu.out`, `go tool pprof -top cpu.out`):
  flat = in the function itself, cum = itself + callees. Parked goroutines
  don't show; spinning does. `Total samples` % ≈ how many CPUs were busy.
- **Mutex profile** (`-mutexprofile mutex.out`): waiting summed over all
  waiters, charged to the holder's `Unlock` (a deferred one shows at `return`).
- **Memory profile** (`-memprofile mem.out`, `-sample_index=alloc_objects`):
  which calls allocate. `-list Func` shows per line.

## Common mistakes
- Benchmark values that skip the path you meant (rate so high `Wait` never waits).
- State created inside `RunParallel`: no sharing, fake "perfect scaling".
- Reading 0 allocs/op as "channels closed properly"; it's about the heap.
- Forgetting `*.out` / `*.test` in `.gitignore`.

## Seen in
- `phase3-linux-networking/token-bucket-limiter` (`BenchmarkAllow`, `BenchmarkWait`, `BenchmarkAllowParallel`), [2026-12-09](../days/2026-12-09.md)
- Related: [mutexes](mutexes-and-waitgroups.md), [timers](timers.md), [testing](testing.md)
