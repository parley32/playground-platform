# Lessons learned

Durable gotchas, decisions and "next time do X". Newest at top.
Format: `YYYY-MM-DD — lesson (link to day file or code if useful)`

---

- 2026-12-17 — When an error stands for a known condition (a deadline,
  not found, closed), wrap the sentinel with `%w` even when failing early,
  so `errors.Is` still matches it. `x/time/rate`'s early "would exceed context
  deadline" error doesn't, and `errors.Is(err, context.DeadlineExceeded)`
  misses it. ([day](../days/2026-12-17.md))
- 2026-12-17 — A program under a supervisor (systemd, Kubernetes, Docker)
  must exit non-zero on failure: returning from `main` is exit 0, so a
  failed startup looks like a clean finish and isn't restarted. Use
  `os.Exit(1)` (calling cleanup first: `os.Exit` skips defers) and write the
  error to stderr. ([day](../days/2026-12-17.md))
- 2026-12-17 — An empty unit file makes systemd report the unit as
  "masked". If that's unexpected, check that the save to `/etc` worked
  (it needs root).
- 2026-12-17 — `CLOSE-WAIT` never clears by itself: the kernel waits for the
  owning program to call `close()`. A growing `CLOSE-WAIT` count means a
  connection leak in that program (in Go, a missing `Close()`, e.g. on a
  `resp.Body`). `TIME-WAIT` and orphaned `FIN-WAIT-2` time out after 60s.
  ([day](../days/2026-12-17.md))
- 2026-12-17 — Connections accepted and data ACKed but no reply, with
  `Recv-Q` growing on `LISTEN` or `ESTAB`, means the app has stopped calling
  `accept`/`read`. The kernel does the handshake and ACKs without the app.
- 2026-12-17 — Run strace on Go programs with `-f -o file`: syscalls run on
  several threads. A split call's result is on the `<... resumed>` line.
- 2026-12-16 — UDP truncation is silent: a datagram bigger than the read
  buffer returns `n` = buffer size with no error, and the rest is gone (the
  next read is the next datagram). Size UDP buffers for the largest datagram
  you accept. ([day](../days/2026-12-16.md))
- 2026-12-16 — When the code under test closes a socket on shutdown, a test
  cleanup that also closes it gets `net.ErrClosed`. Allow it with `errors.Is`.
- 2026-12-16 — Check `err` before using `n`, never inside `if n != 0`: a
  failing read usually returns `n == 0`, so the error is skipped and the loop
  spins.
- 2026-12-10 — Several goroutines sending on one channel: none of them may
  close it. Give each its own output and fan in with a `merge` that closes
  once, after `wg.Wait()`. ([day](../days/2026-12-10.md))
- 2026-12-10 — To prove a pipeline leaks nothing on cancel, run it in
  `synctest.Test`, read one value, cancel, and stop reading. Then remove a
  `ctx.Done()` case and check the test goes red.
- 2026-12-09 — Perfect scaling in a parallel benchmark (ns/op halves per
  doubling of CPUs) on code with a shared lock means the benchmark isn't
  sharing anything: state created inside `b.RunParallel`'s function is per
  goroutine. Build shared state before `RunParallel`. ([day](../days/2026-12-09.md))
- 2026-12-09 — A benchmark has to put the code on the path you mean to
  measure: a huge refill rate kept `Wait` on its fast path, so it measured
  `Allow` twice. Check ns/op and allocs/op make sense for that path.
- 2026-12-09 — The mutex profile charges waiting to the lock holder's
  `Unlock` (with `defer`, shown at the `return` line), summed over all waiters.
- 2026-12-09 — A goroutine in a test that nobody waits for makes a test that
  can't fail: the test returns, and a late `t.Errorf` is lost or panics. If the
  call doesn't need to run concurrently (cancel first, then call), drop the
  goroutine. ([day](../days/2026-12-09.md))
- 2026-12-09 — `select` picks at random among ready cases. To test the
  cancel path, give the fake timer a channel that never fires (nil), or the
  test is flaky.
- 2026-12-01 — Inject time as a field (`now func() time.Time`) through an
  unexported constructor, and read it once per call. Set every time-derived
  field (like `last`) from the same injected clock, or a fake clock in tests
  disagrees with the real one by decades. ([day](../days/2026-12-01.md))
- 2026-12-01 — Pick test values that make the bug visible: `rate = 1` makes
  seconds and tokens the same number, and "at least one" can't catch "too many".
- 2026-11-30 — To test cancellation without sleeps, have the work signal the
  test ("I started") and only then cancel. Use a buffered channel of 1 with a
  non-blocking send (`select` + `default`): unbuffered, the send fails when the
  test isn't listening yet, and the test hangs. ([day](../days/2026-11-30.md))
- 2026-11-30 — To wait on a timer, receive from `timer.C`. A `*Timer` value
  sent or held waits for nothing. See [timers](../concepts/timers.md).
- 2026-11-30 — Two separate guarantees in a shutdown: close a results channel
  only after `wg.Wait()` (no send on closed), and `select` on `ctx.Done()`
  around every send (no blocking forever once nobody reads).
- 2026-11-24 — Cancel only reaches a goroutine that's waiting inside a `select`
  with a `ctx.Done()` case. A `for range ch` loop blocks outside any select, so
  for a cancellable worker write `for { select { case <-ctx.Done(): return;
  case v, ok := <-ch: if !ok { return } ... } }`. Without `ok`, a closed channel
  hands out zero values forever. ([day](../days/2026-11-24.md))
- 2026-11-23 — A bounded wait is a `select` between the result channel and a
  timer, and after the forced stop you wait on the result again (to get the real
  status and reap the child). Only the sender closes a channel, never the receiver.
- 2026-11-23 — To test a wrapper's signal handling, signal the wrapper's PID with
  `kill`. Ctrl+C goes to the terminal's foreground process group, which may be
  the child and not the wrapper.

- 2026-11-19 — `exec.Cmd` is configuration that `Start()` reads once: set
  `SysProcAttr`, `Stdin`, `Stdout`, `Stderr` and `Env` before it. Setting them
  after has no effect (and is a race). A `nil` `Stdin`/`Stdout`/`Stderr` means
  `/dev/null`, not "inherit". Test with a child that actually reads and prints.
- 2026-11-19 — Sending SIGTERM doesn't guarantee the child exits. A stopped
  child (STAT `T`) ignores it until SIGCONT, and a child can trap it. Send TERM,
  then CONT, and plan for KILL after a grace period, or the supervisor waits
  forever.

- 2026-11-16 — In a test, make the timeout you are *not* testing clearly longer
  than the test's own wait limit. Three times now (2026-10-26, 2026-11-16) a
  short idle timeout made a test pass for the wrong reason. Run a mutation
  check (remove the code under test) to confirm the test can fail.
- 2026-11-16 — A passing mutation check can also show what a test *can't*
  see: removing `wg.Wait()` from `serve` didn't fail `TestGracefulShutdown`,
  because nothing observes the ordering. Note it and check by hand, or add a hook.
- 2026-11-16 — Two Go installs: `export PATH="$PATH:/usr/local/go/bin"` loses to
  the apt `go` in `/usr/bin`. Prepend instead, and check with `which -a go`.
- 2026-09-30 — Two files with `func main()` in one folder work with
  `go run file.go`, but break `go build .` / `go run .` ("main redeclared").
  Give each program its own folder (`server/main.go`, `client/main.go`) when
  you want both to build cleanly.
