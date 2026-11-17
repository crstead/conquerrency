package shards

import "sync"

// Row is one row of the table.
type Row struct {
	ID   int
	Name string
}

// scanShard sends every row of shard that matches to out, in order. It
// doesn't close out: other shards may still be sending on it.
func scanShard(shard []Row, match func(Row) bool, out chan<- Row) {
	for _, r := range shard {
		if match(r) {
			out <- r
		}
	}
}

// Scan scans every shard at the same time and sends each matching row on the
// returned channel as soon as it's found. The channel is closed once every
// shard has been scanned, so callers can range over it.
func Scan(shards [][]Row, match func(Row) bool) <-chan Row {
	out := make(chan Row)
	var wg sync.WaitGroup
	for _, s := range shards {
		wg.Go(func() { scanShard(s, match, out) })
	}
	// With several senders, none of them knows it's the last. Close once,
	// after every scanner has returned, from a goroutine of its own so Scan
	// returns at once and the caller can receive.
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
