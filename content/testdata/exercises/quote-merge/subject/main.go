package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

type quote struct {
	symbol string
	price  float64
}

// merge combines several price feeds into one channel, closed once every
// feed is closed. Once ctx is done it stops forwarding.
func merge(ctx context.Context, feeds ...<-chan quote) <-chan quote {
	out := make(chan quote)
	var wg sync.WaitGroup
	for _, feed := range feeds {
		wg.Go(func() {
			for q := range feed {
				select {
				case out <- q:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func run() int {
	// New York has sent its closing quotes; Tokyo's market is shut for the
	// night, so its feed is open but quiet.
	nyse := make(chan quote, 5)
	for i, s := range []string{"AAPL", "MSFT", "IBM", "KO", "GE"} {
		nyse <- quote{s, float64(100 + i)}
	}
	close(nyse)
	tokyo := make(chan quote)

	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	for q := range merge(ctx, nyse, tokyo) {
		fmt.Printf("%s %.2f\n", q.symbol, q.price)
		if n++; n == 3 {
			cancel() // the ticker widget only shows three
			break
		}
	}
	time.Sleep(100 * time.Millisecond)
	return runtime.NumGoroutine()
}

func main() {
	fmt.Println("goroutines:", run())
}
