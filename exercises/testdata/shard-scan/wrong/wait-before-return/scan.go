package shards

import "sync"

type Row struct {
	ID   int
	Name string
}

func scanShard(shard []Row, match func(Row) bool, out chan<- Row) {
	for _, r := range shard {
		if match(r) {
			out <- r
		}
	}
}

// Closes once, after every scanner, but waits before returning: the scanners
// block on the unbuffered send because nobody can receive until Scan
// returns, so wg.Wait never returns.
func Scan(shards [][]Row, match func(Row) bool) <-chan Row {
	out := make(chan Row)
	var wg sync.WaitGroup
	for _, s := range shards {
		wg.Go(func() { scanShard(s, match, out) })
	}
	wg.Wait()
	close(out)
	return out
}
