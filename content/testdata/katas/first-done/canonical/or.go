// Package or combines done channels.
package or

import "sync"

// Or returns a channel that is closed as soon as any of chans is closed.
// With no chans, the channel is never closed.
func Or(chans ...<-chan struct{}) <-chan struct{} {
	if len(chans) == 0 {
		return nil
	}
	out := make(chan struct{})
	var once sync.Once
	for _, c := range chans {
		go func() {
			select {
			case <-c:
				once.Do(func() { close(out) })
			case <-out:
			}
		}()
	}
	return out
}
