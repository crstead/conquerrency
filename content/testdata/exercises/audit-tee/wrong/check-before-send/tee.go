package audit

import "context"

type Event struct {
	ID     int
	Action string
}

// The check passes before the cancel, and then the send blocks forever all
// the same.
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
				if ctx.Err() != nil {
					return
				}
				out <- v
			}
		}
	}()
	return out
}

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
