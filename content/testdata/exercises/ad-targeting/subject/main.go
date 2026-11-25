package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Targeting decides which ad each visitor sees, from rules the marketing
// team publishes: for each audience segment, the ad to show.
type Targeting struct {
	loaded  atomic.Bool
	version int               // which rules are loaded
	ads     map[string]string // audience segment -> ad
}

// Load installs a set of rules. It runs in the background at start-up, and
// again whenever marketing publishes new rules.
func (t *Targeting) Load(version int, ads map[string]string) {
	t.version = version
	t.ads = ads
	t.loaded.Store(true)
}

// AdFor returns the ad to show a visitor in segment, and the version of
// the rules that chose it. Until the first rules are loaded, every visitor
// sees the house ad.
func (t *Targeting) AdFor(segment string) (ad string, version int) {
	if !t.loaded.Load() {
		return "house ad", 0
	}
	return t.ads[segment], t.version
}

func run() map[string]int {
	t := &Targeting{}
	var wg sync.WaitGroup
	wg.Go(func() { // the rules loader
		t.Load(1, map[string]string{"sports": "running shoes", "travel": "city breaks"})
		time.Sleep(2 * time.Millisecond) // marketing publishes new rules
		t.Load(2, map[string]string{"sports": "football boots", "travel": "ski trips"})
	})

	var mu sync.Mutex
	served := map[string]int{}
	for s := range 8 { // the ad servers
		wg.Go(func() {
			for i := range 300 {
				ad, v := t.AdFor([]string{"sports", "travel"}[(s+i)%2])
				mu.Lock()
				served[fmt.Sprintf("rules v%d: %s", v, ad)]++
				mu.Unlock()
				time.Sleep(20 * time.Microsecond) // waiting for the next visitor
			}
		})
	}
	wg.Wait()
	return served
}

func main() {
	served := run()
	for _, k := range slices.Sorted(maps.Keys(served)) {
		fmt.Printf("%-30s %d\n", k, served[k])
	}
}
