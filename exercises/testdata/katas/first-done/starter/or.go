// Package or combines done channels.
package or

// Or returns a channel that is closed as soon as any of chans is closed.
// With no chans, the channel is never closed.
func Or(chans ...<-chan struct{}) <-chan struct{} {
	return nil
}
