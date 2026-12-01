// Package queue connects a producer and a consumer through a bounded queue.
package queue

// Run calls produce(0), …, produce(n-1) on a producer goroutine it starts
// and passes each result, in order, through a channel buffered to hold
// capacity items. Run calls consume on each result itself, without
// starting a goroutine for it. It returns once the last consume has
// returned.
func Run[T any](n, capacity int, produce func(i int) T, consume func(T)) {
	queue := make(chan T, capacity)
	go func() {
		defer close(queue)
		for i := range n {
			queue <- produce(i)
		}
	}()
	for v := range queue {
		consume(v)
	}
}
