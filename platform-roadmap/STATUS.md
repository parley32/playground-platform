# Status

**Updated:** 2026-12-17
**Phase / week:** Phase 1 complete. Phase 3 (Linux and networking) in progress: builds ticked: "TCP server beyond echo" (2026-11-16), "Worker pool with graceful shutdown" (2026-11-30), "Rate limiter, benchmarked" (2026-12-09), "TCP vs UDP, sockets" (2026-12-16); concepts "Profiling and benchmarking" (2026-12-09), "Concurrency patterns" (2026-12-10), "Debugging tools: strace, ss, tcpdump" (2026-12-17), "Signals, permissions, systemd, logs" (2026-12-17); Ongoing "Read excellent code, project 1" (2026-12-17). Roadmap re-planned 2026-09-30 toward infrastructure software in Go.
**Up next:** File descriptors, epoll / I/O models (raw `epoll` echo server)
**Project code lives in:** `../phase1-go-fluency/`, `../phase3-linux-networking/` (one folder and one `go.mod` per phase; renamed from `week01`–`week03` on 2026-11-23)

## In flight
`phase3-linux-networking/epoll-echo` (raw epoll echo server, one goroutine), started 2026-12-17 (session 4). Plan in `days/2026-12-17.md` under `## Plan (session 4)`. Optional: move timer creation out of the lock in `token-bucket-limiter` `Wait` (`days/2026-12-17.md`, session 3).

## Done recently
- Read excellent code, project 1: `golang.org/x/time/rate` vs own `token-bucket-limiter`: **done** 2026-12-17 (session 3). Comparison in the day file. Ticked "Project 1".
- `tcp-echo-server` as a systemd service: **done** 2026-12-17 (session 2). Own system user, unit file in `/etc/systemd/system/echo-server.service`, journald via the stdout socket, stop = SIGTERM → graceful shutdown, SIGKILL → restart, listen failure now exits 1. Ticked "Signals, permissions, systemd, logs". The service is installed but not enabled.
- strace / ss / tcpdump on `tcp-echo-server`: **done** 2026-12-17 (1 session, no new code). One connection traced at all three levels, plus the accept queue (server frozen with Ctrl+Z), keepalive, and both close orders. Ticked "Debugging tools".
- `phase3-linux-networking/udp-echo`: **done** 2026-12-16 (1 session). One socket for all clients, shutdown through `AfterFunc` + `net.ErrClosed`; tests for echo, shutdown, message boundaries and truncation. Ticked "TCP vs UDP, sockets".
- `phase3-linux-networking/pipeline`: **done** 2026-12-10 (1 session). `gen → 3× square → merge → sum`, all stages stop on `ctx` cancel; `synctest` cancel test proves no leaked goroutines (checked it goes red). Ticked "Concurrency patterns".
- `phase3-linux-networking/token-bucket-limiter`: **done** 2026-12-09 (3 sessions: 2026-12-01, 12-08, 12-09). `Allow` + `Wait(ctx)`, injectable clock and timer, fake-clock tests, race-clean; serial, parallel and `Wait` benchmarks; CPU, mutex and memory profiles. Ticked the build and "Profiling and benchmarking".
- `phase3-linux-networking/worker-pool`: done 2026-11-30 (`b5060da`).
- `phase3-linux-networking/tcp-echo-server`: done 2026-11-16. `phase3-linux-networking/process-lifecycle`: done 2026-11-23 (optional follow-ups in `days/2026-11-23.md`).

## Stuck on
Nothing blocking. Optional follow-ups for the TCP server are in `days/2026-11-16.md` (helper for the duplicated shutdown notice, client EOF wording, Ctrl+D, untested `EOF` branch). Code follow-ups in `phase1-go-fluency/todo-http-api` are still listed in `days/2026-09-30.md`.

## Next step
Not planned. Best fit: "File descriptors, epoll / I/O models" (1 session): a small echo server on raw `epoll`, no goroutines. Builds on the fds, `eventpoll` and `epoll_pwait` seen on 2026-12-17.

**Year-end target (set 2026-12-01; loose, 2026-12-16: lesson size comes first, never squeeze sessions for it):** 30% of ROADMAP boxes by 2026-12-31 = 24/78. At 14/78 (18%) on 2026-12-01, so +10 needed. 16/78 (21%) on 2026-12-09. 17/78 (22%) on 2026-12-10. 18/78 (23%) on 2026-12-16. 19/78 (24%) on 2026-12-17, then 20/78 (26%) and 21/78 (27%) the same day. Route (about 12–14 sessions): ~~rate limiter build + profiling/benchmarking (2)~~ done 2026-12-09, ~~pipelines → concurrency patterns (1)~~ done 2026-12-10, ~~UDP → TCP vs UDP (1)~~ done 2026-12-16, ~~strace/ss/tcpdump on the TCP server (1)~~ done 2026-12-17, ~~systemd unit + permissions + journald logs → signals box (1)~~ done 2026-12-17, ~~read-excellent-code project 1 (1)~~ done 2026-12-17. That brings it to 21/78. Then 3 more from: virtual memory, file descriptors/epoll, cgroups/namespaces, read-code project 2.

## Background
Hours are not tracked (decision 2026-10-06); pace is judged by ticks and day-file dates. No day files before 2026-09-30, see `days/2026-08-19_to_2026-09-25-summary.md`. Second computer: check that `go version` shows 1.27 (PATH order fix, 2026-11-10).
