# UDP sockets

**Summary:** No connection and no `Accept`: one socket receives datagrams
from every client, and each one carries the sender's address. One write is
one datagram is one read, but nothing guarantees it arrives, arrives in
order, or fits your buffer.

## Key points
- `net.ListenPacket("udp", "127.0.0.1:0")` gives a `net.PacketConn`. Port 0
  means the OS picks one; clients dial `pc.LocalAddr().String()`.
- `n, addr, err := pc.ReadFrom(buf)` then `pc.WriteTo(buf[:n], addr)`. The
  `addr` is the only thing that tells clients apart, so one goroutine serves
  everyone. Each read/write pair is a finished exchange.
- **Boundaries:** unlike the TCP byte stream, a datagram arrives whole or
  not at all. No framing needed.
- **Silent truncation:** a datagram bigger than `buf` returns `n` =
  `len(buf)` with **no error**, and the rest is thrown away (the next read is
  the next datagram). The largest UDP payload is 65,507 bytes.
- **No delivery, ordering or backpressure:** lost datagrams are never
  reported. When the receiver's buffer is full, the kernel drops new ones.
  TCP would block the sender's `Write` instead.
- A 0-byte read is a valid empty datagram, not EOF.
- Shutdown is the same as TCP: `ctx` doesn't wake `ReadFrom`. Close the
  socket (`context.AfterFunc(ctx, func() { pc.Close() })`) and treat
  `errors.Is(err, net.ErrClosed)` as a clean stop.

## Minimal example
```go
buf := make([]byte, 65507)
for {
    n, addr, err := pc.ReadFrom(buf)
    if errors.Is(err, net.ErrClosed) { return nil }
    if err != nil { return err }
    if _, err := pc.WriteTo(buf[:n], addr); err != nil { return err }
}
```

## Common mistakes
- Checking `err` inside `if n != 0`: a failed read has `n == 0`, so the loop spins forever.
- Tests without a read deadline: a lost reply hangs the test.
- Assuming order or delivery because loopback always gets it right.

## Seen in
- `phase3-linux-networking/udp-echo`, [2026-12-16](../days/2026-12-16.md). Compare [TCP listeners and connections](tcp-listeners-and-connections.md).
