package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// A shard holds part of a search index; looking a term up takes a while.
type shard struct {
	name    string
	latency time.Duration
}

// stats counts what the shard queries are doing.
type stats struct {
	running  atomic.Int32 // queries in progress
	answered atomic.Int32 // queries that produced hits
}

// query looks term up in one shard. It's slow, so it checks whether its
// answer is still wanted before returning it.
func (s shard) query(ctx context.Context, st *stats, term string) ([]string, error) {
	st.running.Add(1)
	defer st.running.Add(-1)
	time.Sleep(s.latency) // the lookup itself
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st.answered.Add(1)
	return []string{s.name + ":" + term}, nil
}

// queryAll asks every shard at once, giving each one up to a second.
func queryAll(ctx context.Context, st *stats, shards []shard, term string) <-chan []string {
	hits := make(chan []string, len(shards))
	for _, s := range shards {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if h, err := s.query(ctx, st, term); err == nil {
				hits <- h
			}
		}()
	}
	return hits
}

// search collects the hits from every shard, or gives up when ctx is done.
func search(ctx context.Context, st *stats, shards []shard, term string) ([]string, error) {
	hits := queryAll(ctx, st, shards, term)
	var all []string
	for range shards {
		select {
		case h := <-hits:
			all = append(all, h...)
		case <-ctx.Done():
			return all, ctx.Err()
		}
	}
	return all, nil
}

var shards = []shard{
	{"a-h", 200 * time.Millisecond},
	{"i-p", 300 * time.Millisecond},
	{"q-z", 400 * time.Millisecond},
}

func run() (results int, err error, running, answered int32) {
	var st stats
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel) // the user types another letter

	res, err := search(ctx, &st, shards, "gopher")
	time.Sleep(50 * time.Millisecond)
	running = st.running.Load()

	time.Sleep(time.Second) // long after every shard is done
	return len(res), err, running, st.answered.Load()
}

func main() {
	results, err, running, answered := run()
	fmt.Printf("search: %d results, %v\n", results, err)
	fmt.Println("queries still running 50ms later:", running)
	fmt.Println("queries that answered:", answered)
}
