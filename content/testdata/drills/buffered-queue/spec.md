Write `Run(n, capacity, produce, consume)`: a producer and a consumer connected by a bounded queue.

- The producer is a goroutine that `Run` starts: it calls `produce(0)`, `produce(1)`, …, `produce(n-1)` in turn and sends each result into a channel made with `make(chan T, capacity)`.
- `Run` is the consumer itself, without starting a goroutine for it: it receives the results in order and calls `consume` on each, one at a time.
- The two run at the same time, and the buffer is what bounds the gap between them: while `consume` is busy, the producer keeps going until the buffer is full (`capacity` items waiting) and one more item is produced and waiting to be sent; then it blocks. `capacity` may be 0 (an unbuffered channel).
- Return once the last `consume` has returned, with no goroutine left behind. `n` may be 0.
