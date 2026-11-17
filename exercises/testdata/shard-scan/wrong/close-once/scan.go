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

// sync.Once stops the double close, but the first shard to finish still
// closes: the caller's range ends early and slower shards panic sending on
// the closed channel.
func Scan(shards [][]Row, match func(Row) bool) <-chan Row {
	out := make(chan Row)
	var once sync.Once
	for _, s := range shards {
		go func() {
			scanShard(s, match, out)
			once.Do(func() { close(out) })
		}()
	}
	return out
}
