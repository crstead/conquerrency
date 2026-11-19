package shards

// Row is one row of the table.
type Row struct {
	ID   int
	Name string
}

// scanShard sends every row of shard that matches to out, in order, then
// closes out.
func scanShard(shard []Row, match func(Row) bool, out chan<- Row) {
	defer close(out)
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
	for _, s := range shards {
		go scanShard(s, match, out)
	}
	return out
}
