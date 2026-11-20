Slots are the right idea for keeping order: each renderer writes only its own element `tiles[i]`, so the renderers don't race with each other. The race is between each renderer's write of `tiles[i]` and the polling loop's read of the same element.

A data race is two accesses to the same memory from different goroutines, at least one a write, with nothing ordering them by *happens-before*. Here nothing does: the renderer doesn't send, close, unlock or signal anything after its write, so there is no synchronisation for the loop's read to pair with. `time.Sleep` isn't synchronisation; it changes how often the loop looks, not what it's guaranteed to see. The race detector reports `WARNING: DATA RACE`: a read in `streamTiles` racing with a previous write in the renderer's goroutine. It does so on every run, even though the output is right.

The program prints `tile-0.png` to `tile-5.png` in order, because the loop waits for each slot in turn. That it works is luck in a precise sense: the Go memory model guarantees nothing about what a racing read observes.

- A `string` is two words, a pointer and a length, so a read that races with the write can see one word updated and not the other: a non-empty length with a stale pointer, which may print garbage or crash. Torn reads like this are why a racy program's behaviour is undefined, not merely "slightly late".
- Nothing obliges the loop to see the write at all; the compiler is allowed to assume no other goroutine changes `tiles[next]` between the loop's own accesses.
- And the loop wakes up a thousand times a second while it waits.

The renderers need to *announce* that a tile is ready, with something that creates a happens-before edge. One `ready` channel per tile does it, closed after the write:

```go
tiles := make([]string, n)
ready := make([]chan struct{}, n)
for i := range n {
	ready[i] = make(chan struct{})
	go func() {
		tiles[i] = renderTile(i)
		close(ready[i])
	}()
}
for i := range n {
	<-ready[i]
	show(tiles[i])
}
```

The write happens before the close, and the close happens before the receive that it unblocks, so the read after `<-ready[i]` is guaranteed to see the finished tile. Waiting for the tiles in index order keeps the order, and each tile is shown as soon as it and every tile before it are ready, with no polling. A buffered channel of 1 per tile, sending the tile itself, works the same way. A single `WaitGroup` would remove the race too, but then nothing is shown until the slowest tile is done.

## Answer
No: it has a data race, although it prints `tile-0.png` to `tile-5.png` in order.

- Each renderer writes `tiles[i]` and the polling loop reads the same element with nothing ordering the two (no channel operation, lock or `WaitGroup`), so the race detector reports a race between the loop's read and the renderer's write, on every run.
- `time.Sleep` doesn't synchronise anything: it only changes how often the loop looks.
- Under the memory model a racing read can see anything: a string is a pointer and a length, so it could see them half-updated (garbage or a crash), or the loop could in principle never see the write; it also wakes every millisecond while waiting.
- Fix: one channel per tile (`ready[i]`), closed by the renderer after writing `tiles[i]`; the loop does `<-ready[i]` then shows `tiles[i]`, for `i` in order. The close happens before the receive, so the read sees the tile.

## Rubric
1. It's a data race: each renderer's write of `tiles[i]` and the loop's read of the same slot aren't ordered by any synchronisation, so the race detector reports it, even though the tiles print correctly.
2. Sleeping between looks isn't synchronisation and doesn't make it safe: a racing read isn't guaranteed to see the write, or to see it whole (a string is a pointer and a length, so it can be torn).
3. Fix: each renderer signals its tile after writing it, e.g. closes its own `ready[i]` channel (or sends the tile on its own buffered channel), and the loop waits on tile `i`'s signal in index order before showing it; the close happens before the receive, so the read is safe and there's no polling.
