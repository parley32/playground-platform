# Concept library

One concept per file. Grouped by topic. The agent proposes new entries as you
cover things; edit freely — this is your reference, in your words.

Entry format: one-line summary · minimal example · common mistakes · "Seen in:"

## Linux / OS
- [Processes, PIDs and parent/child](processes.md)
- [Stopping a child process: TERM → grace period → KILL](stopping-child-processes.md)
- [File descriptors and stdin/stdout/stderr](file-descriptors.md)
- [strace, ss, tcpdump: syscalls, sockets, packets](strace-ss-tcpdump.md)
- [systemd services: units, users, stop/restart, journald](systemd-services.md)

## Networking
- [TCP listeners and connections](tcp-listeners-and-connections.md)
- [UDP sockets: one socket for all clients, boundaries, silent truncation](udp-sockets.md)
- [TCP connection lifecycle: handshake, accept queue, TIME-WAIT, CLOSE-WAIT](tcp-connection-lifecycle.md)

## Go language
- [Interfaces (and dependency injection)](interfaces.md)
- [Modules and packages](modules-and-packages.md)
- [Testing: table tests, subtests, -race and -cover](testing.md)
- [Error handling: sentinels, wrapping, Is and As](error-handling.md)
- [Profiling and benchmarking: testing.B, pprof](profiling-and-benchmarking.md)

## Concurrency
- [Mutexes, data races and WaitGroups](mutexes-and-waitgroups.md)
- [Channels: buffered, unbuffered and closing](channels.md)
- [context: cancellation and timeouts](context-cancellation.md)
- [Timers: time.Timer, .C, time.After](timers.md)
- [Graceful shutdown (signals, waking blocked reads, WaitGroup)](graceful-shutdown.md)
- [Pipelines, fan-out and fan-in (and a synctest leak test)](pipelines-fan-out-fan-in.md)
- [Goroutines vs OS threads (G/M/P, netpoller, syscalls)](goroutines-vs-os-threads.md)
- [Token bucket rate limiting: lazy refill, reserve into debt, testable time](token-bucket-rate-limiting.md)

## Databases
_(none yet)_

## Distributed systems
_(none yet)_

## Cloud / tooling
_(none yet)_
