package menu

import "sync/atomic"

// An Item is one dish on the menu.
type Item struct {
	Price   int // in pence
	SoldOut bool
}

// A Menu is the menu as the tills show it.
type Menu struct {
	Version int // goes up by 1 with every change
	Items   map[string]Item
}

// A Board holds the current menu. The tills read it to take orders; the
// kitchen and the manager change it during service.
type Board struct {
	current atomic.Pointer[Menu]
}

// NewBoard returns a board showing items.
func NewBoard(items map[string]Item) *Board {
	m := &Menu{Items: make(map[string]Item, len(items))}
	for name, it := range items {
		m.Items[name] = it
	}
	b := &Board{}
	b.current.Store(m)
	return b
}

// Current returns the menu. A till keeps it while the customer orders,
// then prices the order from it.
func (b *Board) Current() *Menu {
	return b.current.Load()
}

// Set adds a dish to the menu or changes one.
func (b *Board) Set(name string, it Item) {
	for {
		old := b.current.Load()
		m := *old
		m.Version++
		m.Items[name] = it
		if b.current.CompareAndSwap(old, &m) {
			return
		}
	}
}
