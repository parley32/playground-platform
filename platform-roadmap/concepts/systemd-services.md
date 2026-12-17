# systemd services

**Summary:** systemd (PID 1) supervises your program so you don't have to:
it starts it as a chosen user, sends its stdout/stderr to the journal,
signals it on stop and restarts it after a failure. It only knows what your
program tells it through **signals handled** and the **exit code**.

## Key points
- **Unit file** (`/etc/systemd/system/<name>.service`): `[Unit]` says what it
  is, `[Service]` says how to run it (`ExecStart=` absolute path, `User=`,
  `Restart=`), `[Install]` says when it starts by itself (`WantedBy=` is read by
  `enable`). Run `daemon-reload` after every edit; `systemd-analyze verify`
  checks the file.
- **Own system user** (`useradd --system --no-create-home --shell
  /usr/sbin/nologin`): least privilege. An exploited server has only its
  user's permissions. The binary must be reachable: every directory on the
  path needs `x` for that user.
- **stop** = `KillSignal` (SIGTERM) to the whole cgroup, then SIGKILL after
  `TimeoutStopSec` (90s). SIGTERM runs your graceful shutdown; SIGKILL runs
  nothing.
- **`Restart=on-failure`** restarts on a non-zero exit, a kill signal or a
  timeout, not on exit 0. The start limit (5 starts in 10s) ends a crash loop
  as `failed`; `systemctl reset-failed` clears it.
- **Logs:** fd 1 and fd 2 are one Unix socket to
  `/run/systemd/journal/stdout` (`ss -xp`). `Println` = `write(1, …)` = a
  journal line. Read it with `journalctl -u <name> -f`.

## Minimal example
```go
ln, err := net.Listen("tcp", addr)
if err != nil {
    fmt.Fprintln(os.Stderr, "failed to listen:", err)
    stop()     // os.Exit skips defers
    os.Exit(1) // returning from main = exit 0 = "success"
}
```

## Common mistakes
- Returning from `main` on a startup error: exit 0, so systemd never restarts it.
- Editing a unit in `/etc` without root: an empty file reads as "masked".
- Trusting the order of journal lines from *different* processes in the same instant.

Seen in: [day 2026-12-17 (session 2)](../days/2026-12-17.md),
`phase3-linux-networking/tcp-echo-server/server/server.go`. Related:
[graceful-shutdown](graceful-shutdown.md), [file-descriptors](file-descriptors.md).
