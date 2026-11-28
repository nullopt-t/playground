# Go container package study
One test file per container primitive, ordered by learning curve. Every file is heavily commented with **use case**, **what breaks without it**, and **side effects / gotchas**.

Run everything with the race detector:
```bash
go test -race -count=1 ./...
```

## Order (read top to bottom)

| # | File | Primitive | When to use |
|---|------|-----------|-------------|
| 1 | `1_list_test.go` | `container/list` | Double-ended linked list, FIFO/LIFO when order matters |
| 2 | `2_heap_test.go` | `container/heap` | Min/max heap, priority queue operations |
| 3 | `3_ring_test.go` | `container/ring` | Fixed-size circular buffer, round-robin, rotating states |
| 4 | `4_lru_test.go` | `container/list` + `map` | LRU cache: bounded memory, evict least recently used |
| 5 | `5_job_queue_test.go` | `container/list` | Job queue: FIFO normal work, urgent jobs jump to the front |
## Rules of thumb
1. `container/list` is not thread-safe — add your own `sync.Mutex` if sharing across goroutines.
2. `container/heap` implements `sort.Interface`; use `heap.Init`, `heap.Push`, `heap.Pop` for priority queue semantics.
3. `container/ring` has fixed capacity; when full, new items overwrite the oldest (tail wraps around).
4. None of these primitives handle concurrency — always pair with external synchronization (mutexes, channels) if shared across goroutines.
5. `container/list` is great for LRU caches, undo/redo stacks, and any scenario needing O(1) insert/remove at both ends.
6. `container/heap` is ideal for Dijkstra, task scheduling, or any scenario needing efficient min/max extraction.
7. `container/ring` is perfect for rotating buffers, circular logs, and round-robin task distribution.
## Files
- `1_list_test.go` — `container/list`: doubly linked list with PushFront/PushBack, Len, Reverse, MoveToFront
- `2_heap_test.go` — `container/heap`: min-heap implementing `sort.Interface` with Push/Pop operations
- `3_ring_test.go` — `container/ring`: fixed-size circular list/ring buffer for queue/buffer implementations
- `4_lru_test.go` — `container/list` + `map`: LRU cache with `MoveToFront` on access and `Back()` eviction
- `5_job_queue_test.go` — `container/list`: job queue with `PushBack` FIFO and `PushFront` urgent priority
> Note: `main.go` is not present in this directory; each file is self-contained as a test package.
> `go.mod` — module `container`, Go 1.27.3
