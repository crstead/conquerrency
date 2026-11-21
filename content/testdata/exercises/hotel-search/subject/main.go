package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// A supplier is a booking service with its own hotels; asking it for rooms
// takes a while.
type supplier struct {
	name    string
	latency time.Duration
}

// stats counts what the supplier queries are doing.
type stats struct {
	running  atomic.Int32 // queries in progress
	answered atomic.Int32 // queries that produced hits
}

// query asks one supplier for rooms in city. It's slow, so it checks whether its
// answer is still wanted before returning it.
func (s supplier) query(ctx context.Context, st *stats, city string) ([]string, error) {
	st.running.Add(1)
	defer st.running.Add(-1)
	time.Sleep(s.latency) // the supplier's search itself
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st.answered.Add(1)
	return []string{s.name + ":" + city}, nil
}

// queryAll asks every supplier at once, giving each one up to a second.
func queryAll(ctx context.Context, st *stats, suppliers []supplier, city string) <-chan []string {
	hits := make(chan []string, len(suppliers))
	for _, s := range suppliers {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if h, err := s.query(ctx, st, city); err == nil {
				hits <- h
			}
		}()
	}
	return hits
}

// search collects the rooms from every supplier, or gives up when ctx is done.
func search(ctx context.Context, st *stats, suppliers []supplier, city string) ([]string, error) {
	hits := queryAll(ctx, st, suppliers, city)
	var all []string
	for range suppliers {
		select {
		case h := <-hits:
			all = append(all, h...)
		case <-ctx.Done():
			return all, ctx.Err()
		}
	}
	return all, nil
}

var suppliers = []supplier{
	{"Roomly", 200 * time.Millisecond},
	{"StayNet", 300 * time.Millisecond},
	{"BedBank", 400 * time.Millisecond},
}

func run() (results int, err error, running, answered int32) {
	var st stats
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel) // the user changes the dates

	res, err := search(ctx, &st, suppliers, "Lisbon")
	time.Sleep(50 * time.Millisecond)
	running = st.running.Load()

	time.Sleep(time.Second) // long after every supplier is done
	return len(res), err, running, st.answered.Load()
}

func main() {
	results, err, running, answered := run()
	fmt.Printf("search: %d results, %v\n", results, err)
	fmt.Println("queries still running 50ms later:", running)
	fmt.Println("queries that answered:", answered)
}
