// Package pubsub broadcasts values to subscribers.
package pubsub

// Broker broadcasts each published value to every current subscriber.
type Broker[T any] struct {
}

// New returns a Broker with no subscribers.
func New[T any]() *Broker[T] {
	return &Broker[T]{}
}

// Subscribe returns a new channel, buffered to buf values, that receives
// every value published until unsubscribe is called. unsubscribe closes the
// channel, and may be called more than once.
func (b *Broker[T]) Subscribe(buf int) (<-chan T, func()) {
	return nil, func() {}
}

// Publish sends v to every current subscriber without blocking; a
// subscriber whose buffer is full misses v.
func (b *Broker[T]) Publish(v T) {
}
