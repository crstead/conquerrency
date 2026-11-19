// Package keyed locks string keys independently of each other.
package keyed

import "sync"

// KeyedMutex holds one lock per key: goroutines locking the same key take
// turns, while different keys can be held at once. It keeps an entry only
// for keys that are held or waited for.
type KeyedMutex struct {
	mu   sync.Mutex
	keys map[string]*entry
}

type entry struct {
	mu   sync.Mutex
	refs int // goroutines holding or waiting for the key; guarded by KeyedMutex.mu
}

// New returns a KeyedMutex with no keys locked.
func New() *KeyedMutex {
	return &KeyedMutex{keys: make(map[string]*entry)}
}

// Lock waits until no other goroutine holds key, then holds it.
func (m *KeyedMutex) Lock(key string) {
	m.mu.Lock()
	e, ok := m.keys[key]
	if !ok {
		e = &entry{}
		m.keys[key] = e
	}
	e.refs++
	m.mu.Unlock()

	e.mu.Lock()
}

// Unlock releases key, which the caller holds.
func (m *KeyedMutex) Unlock(key string) {
	m.mu.Lock()
	e := m.keys[key]
	e.refs--
	if e.refs == 0 {
		delete(m.keys, key)
	}
	m.mu.Unlock()

	e.mu.Unlock()
}

// Len returns the number of keys with an entry: those held or waited for.
func (m *KeyedMutex) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.keys)
}
