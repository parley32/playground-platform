# TCP connection lifecycle

**Summary:** The kernels do all of TCP (handshake, ACKs, queues, closing).
Your program only calls `accept`, `read`, `write` and `close` whenever it
gets round to it. Whoever closes first gets `TIME-WAIT`.

## Key points
- **Handshake** `[S]` → `[S.]` → `[.]` is done by the two kernels. The
  finished connection waits in the listener's **accept queue** (`ss`:
  `Recv-Q` on the `LISTEN` row; `Send-Q` there = backlog limit, 4096).
  `accept4` sends no packets: it collects a connection and returns an fd.
- One connection = **two sockets**, one at each end, mirror images in `ss`.
- **Data** is ACKed by the receiving kernel before the app reads it; it
  waits in the socket's `Recv-Q`. `win` × 2^`wscale` = receive window
  (backpressure). A FIN uses up one sequence number.
- **Closing** (each side sends its own FIN):

  | | Closer | Other side |
  |---|---|---|
  | after its FIN | `FIN-WAIT-2` | `CLOSE-WAIT` until *its program* calls `close()` |
  | after both FINs | `TIME-WAIT` (60s) | gone (`LAST-ACK` briefly) |

  `TIME-WAIT` exists so the last ACK can be resent and old packets can't
  land on a new connection with the same ports. An orphaned `FIN-WAIT-2`
  (no owner) is removed after `tcp_fin_timeout` (60s). A FIN that arrives
  for a socket that's gone gets an `[R]` (reset).
- **Keepalive:** Go enables it by default: an empty ACK after 15s idle,
  every 15s, 9 misses = dead peer. It's separate from an app's idle timeout.

## Common mistakes
- Thinking the app does the handshake or the ACKs. Freeze the server with
  Ctrl+Z: connections and data are still accepted and ACKed.
- Ignoring `CLOSE-WAIT`: it never clears by itself. A growing count = a
  program that doesn't close connections.
- A server that always closes first collects `TIME-WAIT` sockets.

## Seen in
- strace/ss/tcpdump on `phase3-linux-networking/tcp-echo-server`, [2026-12-17](../days/2026-12-17.md). Related: [TCP listeners and connections](tcp-listeners-and-connections.md), [strace, ss, tcpdump](strace-ss-tcpdump.md).
