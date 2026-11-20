package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// source records a click every 40ms until ctx is done.
func source(ctx context.Context, out chan<- int) {
	defer close(out)
	for id := 1; ; id++ {
		select {
		case <-time.After(40 * time.Millisecond):
		case <-ctx.Done():
			return
		}
		select {
		case out <- id:
		case <-ctx.Done():
			return
		}
	}
}

// batch groups clicks into batches of three. When it stops, it flushes the
// partial batch it is holding, so no click is lost.
func batch(ctx context.Context, in <-chan int, out chan<- []int) {
	defer close(out)
	var b []int
	for {
		select {
		case id, ok := <-in:
			if !ok {
				if len(b) > 0 {
					out <- b
				}
				return
			}
			if b = append(b, id); len(b) == 3 {
				select {
				case out <- b:
				case <-ctx.Done():
					return
				}
				b = nil
			}
		case <-ctx.Done():
			if len(b) > 0 {
				out <- b // flush
			}
			return
		}
	}
}

// upload writes each batch to the warehouse, which takes 20ms.
func upload(ctx context.Context, in <-chan []int) {
	for {
		select {
		case b, ok := <-in:
			if !ok {
				return
			}
			time.Sleep(20 * time.Millisecond)
			fmt.Println("uploaded", b)
		case <-ctx.Done():
			return
		}
	}
}

func run() {
	ctx, cancel := context.WithCancel(context.Background())
	clicks, batches := make(chan int), make(chan []int)
	var wg sync.WaitGroup
	wg.Go(func() { source(ctx, clicks) })
	wg.Go(func() { batch(ctx, clicks, batches) })
	wg.Go(func() { upload(ctx, batches) })

	time.Sleep(300 * time.Millisecond)
	cancel() // the service is shutting down
	wg.Wait()
	fmt.Println("shut down cleanly")
}

func main() {
	run()
}
