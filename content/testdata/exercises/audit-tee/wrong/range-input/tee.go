package audit

import "context"

type Event struct {
	ID     int
	Action string
}

// Without orDone there's no extra goroutine to leak, but ranging over in
// directly never notices the cancel while in is open and quiet.
func Tee(ctx context.Context, in <-chan Event) (<-chan Event, <-chan Event) {
	store, monitor := make(chan Event), make(chan Event)
	go func() {
		defer close(store)
		defer close(monitor)
		for e := range in {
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
