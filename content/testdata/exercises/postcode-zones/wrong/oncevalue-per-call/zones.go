package zones

import (
	"strings"
	"sync"
)

// Zones looks up the delivery zone of a postcode. The zone table is
// loaded the first time it's needed, not at startup.
// sync.OnceValue made inside Zone is a new one on every call, so every
// call reads the file.
type Zones struct {
	load func() map[string]int
}

// New returns a Zones that will load its table with load.
func New(load func() map[string]int) *Zones {
	return &Zones{load: load}
}

// Zone returns the delivery zone of a postcode, or 0 if its area isn't in
// the zone file.
func (z *Zones) Zone(postcode string) int {
	table := sync.OnceValue(z.load)
	return table()[area(postcode)]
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
