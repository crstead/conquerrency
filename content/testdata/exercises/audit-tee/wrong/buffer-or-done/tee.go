package audit

import "context"

type Event struct {
	ID     int
	Action string
}

// A slot in orDone's output takes one more event, but with a busy input
// the next send finds it full and blocks forever, as before.
func orDone[T any](ctx context.Context, in <-chan T) <-chan T {
	out := make(chan T, 1)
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
