package audit

import "context"

type Event struct {
	ID     int
	Action string
}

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

// Sending to the store first and then the monitor makes the monitor wait
// for the store on every event, instead of offering it to both at once.
func Tee(ctx context.Context, in <-chan Event) (<-chan Event, <-chan Event) {
	store, monitor := make(chan Event), make(chan Event)
	go func() {
		defer close(store)
		defer close(monitor)
		for e := range orDone(ctx, in) {
			for _, out := range []chan Event{store, monitor} {
				select {
				case out <- e:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return store, monitor
}
