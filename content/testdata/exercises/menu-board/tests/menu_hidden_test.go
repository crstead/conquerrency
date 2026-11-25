package menu

import (
	"fmt"
	"sync"
	"testing"
)

func TestAnOrderKeepsItsMenu(t *testing.T) {
	b := NewBoard(map[string]Item{"soup": {Price: 450}, "pie": {Price: 1150}})
	m := b.Current()
	b.Set("pie", Item{Price: 1150, SoldOut: true})
	b.Set("tart", Item{Price: 600})
	b.Set("soup", Item{Price: 500})
	if m.Version != 0 || len(m.Items) != 2 || m.Items["pie"].SoldOut || m.Items["soup"].Price != 450 {
		t.Errorf("a menu from Current changed after it was returned: now version %d, %v", m.Version, m.Items)
	}
	now := b.Current()
	want := map[string]Item{"soup": {Price: 500}, "pie": {Price: 1150, SoldOut: true}, "tart": {Price: 600}}
	if now.Version != 3 || fmt.Sprint(now.Items) != fmt.Sprint(want) {
		t.Errorf("Current after 3 changes = version %d, %v; want version 3, %v", now.Version, now.Items, want)
	}
}

func TestNewBoardCopiesItems(t *testing.T) {
	items := map[string]Item{"soup": {Price: 450}}
	b := NewBoard(items)
	items["soup"] = Item{Price: 1}
	items["pie"] = Item{Price: 1}
	if m := b.Current(); len(m.Items) != 1 || m.Items["soup"].Price != 450 {
		t.Errorf("changing the map given to NewBoard changed the menu: %v", m.Items)
	}
}

// Tills read whole menus while the kitchen and the manager change them.
func TestTillsReadDuringChanges(t *testing.T) {
	b := NewBoard(map[string]Item{"soup": {Price: 450}, "pie": {Price: 1150}})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for range 300 {
				m := b.Current()
				v, n := m.Version, len(m.Items)
				total := 0
				for _, it := range m.Items {
					total += it.Price
				}
				if m.Version != v || len(m.Items) != n {
					t.Error("a menu changed while a till was reading it")
					return
				}
			}
		})
	}
	wg.Go(func() {
		for i := range 300 {
			b.Set("pie", Item{Price: 1150, SoldOut: i%2 == 0})
		}
	})
	wg.Go(func() {
		for i := range 300 {
			b.Set("soup", Item{Price: 450 + i})
		}
	})
	wg.Wait()
	if v := b.Current().Version; v != 600 {
		t.Errorf("Version after 600 changes = %d, want 600", v)
	}
}

// Several changes at once must all be kept.
func TestEveryChangeIsKept(t *testing.T) {
	b := NewBoard(map[string]Item{"soup": {Price: 450}})
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			for i := range 150 {
				b.Set(fmt.Sprintf("special-%d-%d", w, i), Item{Price: 100 + i})
			}
		})
	}
	wg.Wait()
	m := b.Current()
	if len(m.Items) != 601 || m.Version != 600 {
		t.Errorf("after 600 changes at once the menu has %d dishes at version %d, want 601 at version 600", len(m.Items), m.Version)
	}
}
