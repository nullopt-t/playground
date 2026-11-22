# Go Concurrency Patterns: Avoiding Data Races

Test files demonstrating canonical techniques for avoiding data races in Go without relying on low-level mutexes, following the Go philosophy:
> *"Do not communicate by sharing memory; instead, share memory by communicating."*

Every file is heavily commented with **use case**, **what breaks without it**, and **side effects / gotchas**.

Run everything with the race detector:

```bash
go test -race -count=1 ./...
```

## Order (read top to bottom)

| # | File | Pattern / Method | How it avoids data races |
|---|------|------------------|--------------------------|
| 01 | `01_monitor_teller_test.go` | **Monitor Goroutine (Teller)** | Confines mutable state (`balance`) to a single goroutine; all updates and queries communicate through channels. |
| 02 | `02_pipeline_test.go` | **Pipeline / Serial Confinement** | Passes mutable objects through sequential channel stages; ownership transfers at each handoff so only one goroutine touches an object at any time. |
| 03 | `03_immutability_test.go` | **Immutability / Read-Only** | Initializes state once and never writes to it again, allowing any number of goroutines to read concurrently without synchronization. |

## Rules of thumb

1. **Avoid shared memory**: Confine mutable state to a single monitor goroutine whenever the actor model fits naturally.
2. **Transfer ownership**: In a pipeline, once a pointer is sent on a channel, the sender must never touch it again.
3. **Immutability needs no locks**: If a variable is never written after initialization, concurrent reads are always race-free.
4. **Prevent goroutine leaks**: Ensure monitor and pipeline goroutines terminate cleanly when channels close or done signals fire.
5. **Always verify with race detector**: Run tests using `go test -race -count=1 ./...`.
