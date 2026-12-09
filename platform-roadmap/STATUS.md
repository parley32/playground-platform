# Status

**Updated:** 2026-12-09
**Phase / week:** Phase 1 complete. Phase 3 (Linux and networking) in progress: builds ticked: "TCP server beyond echo" (2026-11-16), "Worker pool with graceful shutdown" (2026-11-30). Roadmap re-planned 2026-09-30 toward infrastructure software in Go.
**Project code lives in:** `../phase1-go-fluency/`, `../phase3-linux-networking/` (one folder and one `go.mod` per phase; renamed from `week01`–`week03` on 2026-11-23)

## In flight
- `phase3-linux-networking/token-bucket-limiter` (package `tokenbucketlimiter`): sessions 1–2 of 3 done. Session 1 (2026-12-01, `8619d26`): `Allow()`, lazy refill, injectable clock, mutex. Session 2 (2026-12-09, `941849d`): `Wait(ctx)` with an injectable `after` timer, 4 fake-clock tests, race-clean. Session 3 = benchmarks + pprof (ticks the build and "Profiling and benchmarking").

## Done recently
- `phase3-linux-networking/worker-pool`: **done** (2026-11-30, `b5060da`). Producer goroutine + unbuffered `jobs`, abort-on-cancel, injectable `WorkFunc`, `signal.NotifyContext` in `main`, 2 s shutdown deadline (`AfterFunc` + timer vs `exited`) returning `DeadlineExceeded`. Tests: no cancel, cancel mid-run, stuck worker. Race-tested 20× in a row.
- `phase3-linux-networking/tcp-echo-server`: done 2026-11-16. `phase3-linux-networking/process-lifecycle`: done 2026-11-23 (optional follow-ups in `days/2026-11-23.md`).

## Stuck on
Nothing blocking. Optional follow-ups for the TCP server are in `days/2026-11-16.md` (helper for the duplicated shutdown notice, client EOF wording, Ctrl+D, untested `EOF` branch). Code follow-ups in `phase1-go-fluency/todo-http-api` are still listed in `days/2026-09-30.md`.

## Next step
Rate limiter session 3, plan in `days/2026-12-10.md`. First action: add `BenchmarkAllow` in `rate-limiter_test.go` (`l := New(1e9, 1_000_000_000)`, `for b.Loop() { l.Allow() }`) and run `go test -run='^$' -bench=. -benchmem ./token-bucket-limiter`.

**Year-end target (set 2026-12-01):** 30% of ROADMAP boxes by 2026-12-31 = 24/78. At 14/78 (18%) on 2026-12-01, so +10 needed. Still 14/78 on 2026-12-09 (22 days left). Route (about 12–14 sessions): rate limiter build + profiling/benchmarking (2), pipelines → concurrency patterns (1), UDP → TCP vs UDP (1), strace/ss/tcpdump on the TCP server (1), systemd unit + permissions + journald logs → signals box (1), read-excellent-code project 1 (1). That brings it to 21/78. Then 3 more from: virtual memory, file descriptors/epoll, cgroups/namespaces, read-code project 2.

## Background
Hours are not tracked (decision 2026-10-06); pace is judged by ticks and day-file dates. No day files before 2026-09-30, see `days/2026-08-19_to_2026-09-25-summary.md`. Second computer: check that `go version` shows 1.27 (PATH order fix, 2026-11-10).
