package main

import (
	"fmt"
	"sync"
)

// offer is one shop's price for the item, in cents.
type offer struct {
	shop  string
	cents int
}

// quote asks one shop for its price.
func quote(shop string) offer {
	prices := map[string]int{"acme": 1299, "bolt": 899, "corner": 1050}
	return offer{shop, prices[shop]}
}

// cheapest asks every shop at the same time and returns the lowest offer.
func cheapest(shops []string) offer {
	offers := make(chan offer)
	var wg sync.WaitGroup
	for _, s := range shops {
		wg.Go(func() {
			offers <- quote(s)
		})
	}
	wg.Wait()
	close(offers)

	best := offer{cents: -1}
	for o := range offers {
		if best.cents < 0 || o.cents < best.cents {
			best = o
		}
	}
	return best
}

func run() offer {
	return cheapest([]string{"acme", "bolt", "corner"})
}

func main() {
	best := run()
	fmt.Printf("cheapest: %s at %d cents\n", best.shop, best.cents)
}
