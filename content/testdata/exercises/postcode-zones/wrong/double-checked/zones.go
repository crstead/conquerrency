package zones

import (
	"strings"
	"sync"
)

// Zones looks up the delivery zone of a postcode. The zone table is
// loaded the first time it's needed, not at startup.
// The first check reads loaded without the lock, while another caller may
// be writing it under the lock: a data race.
type Zones struct {
	load   func() map[string]int
	mu     sync.Mutex
	loaded bool
	table  map[string]int
}

// New returns a Zones that will load its table with load.
func New(load func() map[string]int) *Zones {
	return &Zones{load: load}
}

// Zone returns the delivery zone of a postcode, or 0 if its area isn't in
// the zone file.
func (z *Zones) Zone(postcode string) int {
	if !z.loaded {
		z.mu.Lock()
		if !z.loaded {
			z.table = z.load()
			z.loaded = true
		}
		z.mu.Unlock()
	}
	return z.table[area(postcode)]
}

// area is the letters a postcode starts with: "SW1A 1AA" is in area "SW".
func area(postcode string) string {
	postcode = strings.ToUpper(strings.TrimSpace(postcode))
	i := strings.IndexFunc(postcode, func(r rune) bool { return r < 'A' || r > 'Z' })
	if i < 0 {
		return postcode
	}
	return postcode[:i]
}
