// Package keyed locks string keys independently of each other.
package keyed

// KeyedMutex holds one lock per key: goroutines locking the same key take
// turns, while different keys can be held at once. It keeps an entry only
// for keys that are held or waited for.
type KeyedMutex struct {
}

// New returns a KeyedMutex with no keys locked.
func New() *KeyedMutex {
	return &KeyedMutex{}
}

// Lock waits until no other goroutine holds key, then holds it.
func (m *KeyedMutex) Lock(key string) {
}

// Unlock releases key, which the caller holds.
func (m *KeyedMutex) Unlock(key string) {
}

// Len returns the number of keys with an entry: those held or waited for.
func (m *KeyedMutex) Len() int {
	return 0
}
