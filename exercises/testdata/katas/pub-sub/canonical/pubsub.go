// Package pubsub broadcasts values to subscribers.
package pubsub

import "sync"

// Broker broadcasts each published value to every current subscriber.
type Broker[T any] struct {
	mu   sync.Mutex
	subs map[chan T]struct{}
}

// New returns a Broker with no subscribers.
func New[T any]() *Broker[T] {
	return &Broker[T]{subs: map[chan T]struct{}{}}
}

// Subscribe returns a new channel, buffered to buf values, that receives
// every value published until unsubscribe is called. unsubscribe closes the
// channel, and may be called more than once.
func (b *Broker[T]) Subscribe(buf int) (<-chan T, func()) {
	ch := make(chan T, buf)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	unsubscribe := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}
	return ch, unsubscribe
}

// Publish sends v to every current subscriber without blocking; a
// subscriber whose buffer is full misses v.
func (b *Broker[T]) Publish(v T) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- v:
		default:
		}
	}
}
