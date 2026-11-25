`current` is an `atomic.Pointer`, so loading the pointer is safe. But the atomic only covers the pointer, not the `Menu` it points to. `Set` loads the menu every till is using and changes its map and its `Version` in place, with plain writes, while the tills read the same map. Nothing orders those writes with the tills' reads, so it's a data race, and Go's maps detect a write during a read and stop the program with `concurrent map read and map write`.

An `atomic.Pointer` gives you safe *publication*: everything written to a value before the `Store` is visible to a goroutine whose `Load` returns that pointer. It says nothing about writes made after the `Store`. So the rule for this pattern is that a value is never changed once it's been stored. Every change builds a new value and stores a pointer to it, *copy-on-write*:

```go
func (b *Board) Set(name string, it Item) {
	for {
		old := b.current.Load()
		m := &Menu{Version: old.Version + 1, Items: maps.Clone(old.Items)}
		m.Items[name] = it
		if b.current.CompareAndSwap(old, m) {
			return
		}
	}
}
```

That also gives the tills what they need: a `Menu` they loaded stays exactly as it was, so an order is priced from the menu it was taken on. The `CompareAndSwap` handles two `Set`s at once. Both copy the same old menu, but only one can swap it out; the other's swap fails because `current` has moved on, and it starts again from the new menu, so neither change is lost. A `sync.Mutex` held by `Set` around the load, the copy and a plain `Store` works just as well, because it stops two writers from overlapping. The tills still read without locking.

Tempting fixes that fail:

- **A mutex in `Set` around the in-place change**: writers no longer overlap each other, but the tills don't take the mutex, so they still read the map while it's written, and a menu a till holds still changes under it.
- **Copying the `Menu` struct** (`m := *old`): that copies the `Version` but not the map. A map value is a reference, so the copy shares the same map, and writing to it changes the old menu and races with the tills just as before.
- **A deep copy and a plain `Store`, with no `CompareAndSwap`**: there's no race, but two `Set`s that load the same menu each store their own copy, and whichever stores second throws away the other's change. Under load, changes and `Version` numbers go missing.

## Rubric
1. The atomic pointer only makes loading and storing the pointer safe; `Set` writes the shared `Menu`'s map and `Version` in place while tills read them, which is a data race (and the map crash), and it changes menus tills are already using.
2. Fix: never change a stored `Menu`; build a new one from a copy of the map (not just a copy of the struct, which shares the map) and store the new pointer.
3. Concurrent `Set`s must not overwrite each other: install the new menu with `CompareAndSwap` and retry from the current menu if it fails (or serialise writers with a mutex), since a load, copy and plain `Store` loses changes.
