# strace, ss, tcpdump

**Summary:** Three views of a program you can't or don't want to change:
**strace** (*system call trace*) shows what it asks the kernel, **ss**
(*socket statistics*) shows the kernel's sockets and their states, and
**tcpdump** shows the packets on the wire.

## Commands
```sh
strace -f -o /tmp/x.strace ./prog     # -f follow threads, -o output to file
strace -p PID -e trace=network        # attach to a running process ID, filter
strace -c ./prog                      # count: time per syscall
grep -nE 'accept|read\(|write\(|close' /tmp/x.strace   # -n line numbers, -E extended regex

ss -tanp '( sport = :8080 or dport = :8080 )'   # TCP, all, numeric, process
ss -ltnp                              # listening TCP sockets + owner

sudo tcpdump -i lo -nn 'tcp port 8080'   # interface loopback, no names
```

## Reading the output
- strace: one syscall per line, `= result` or `= -1 EAGAIN`. With `-f`, the
  first column is the thread ID, and a split call's result is on its
  `<... resumed>` line. It never shows Go lines: matching is your job.
- Go programs: non-blocking sockets, so `read` = `EAGAIN` → `epoll_pwait`
  (the netpoller) and no blocked threads.
- ss: state, `Recv-Q`/`Send-Q` (bytes waiting), addresses, `users:((name,pid,fd))`.
  No `users:` = orphaned socket, held only by the kernel.
- tcpdump: `[S]` SYN, `[.]` ACK, `[P.]` data, `[F.]` FIN, `[R]` reset;
  `length` = payload bytes; seq/ack relative after the handshake. Its
  protocol guesses (`: HTTP` on port 8080) are just guesses from the port.

## What each is good for
- strace: a hang with nothing in the logs, "file not found"/permission errors (`-e trace=openat`), a crash on startup, slow syscalls.
- ss: "address already in use", connection leaks (`CLOSE-WAIT`), `TIME-WAIT` build-up, a stuck reader (`Recv-Q` growing).
- tcpdump: "is the packet even arriving?", who sent the FIN/RST, timeouts in a load balancer, DNS (`port 53`).

## Seen in
- `phase3-linux-networking/tcp-echo-server`, [2026-12-17](../days/2026-12-17.md). See [TCP connection lifecycle](tcp-connection-lifecycle.md).
