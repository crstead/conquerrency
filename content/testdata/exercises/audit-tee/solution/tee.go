package audit

import "context"

// An Event is one entry in the audit trail.
type Event struct {
	ID     int
	Action string
}

// orDone returns a channel that carries the values from in until in is
// closed or ctx is done, and is then closed.
func orDone[T any](ctx context.Context, in <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				// Tee may have stopped ranging over out (it returns on
				// ctx.Done() mid-delivery), so the send must watch ctx too.
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

// Tee returns two channels that each carry every event from in, in order.
// Each event is offered to both at once, and Tee moves on to the next once
// both have taken it. Both are closed once in is closed, or straight away
// once ctx is done, even if in stays open and nobody reads them any more.
// When they are closed, nothing Tee started is left behind.
func Tee(ctx context.Context, in <-chan Event) (<-chan Event, <-chan Event) {
	store, monitor := make(chan Event), make(chan Event)
	go func() {
		defer close(store)
		defer close(monitor)
		for e := range orDone(ctx, in) {
			toStore, toMonitor := store, monitor
			for toStore != nil || toMonitor != nil {
				select {
				case toStore <- e:
					toStore = nil
				case toMonitor <- e:
					toMonitor = nil
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return store, monitor
}
