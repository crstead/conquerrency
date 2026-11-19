package shards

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

// Closes once, but as soon as the scanners are started rather than when
// they've finished: they then panic sending on the closed channel.
func Scan(shards [][]Row, match func(Row) bool) <-chan Row {
	out := make(chan Row)
	defer close(out)
	for _, s := range shards {
		go scanShard(s, match, out)
	}
	return out
}
