package main

import "fmt"

// Tick is one price update from the market feed.
type Tick struct {
	Symbol string
	Price  float64
}

// watch runs the risk engine's loop: it checks every tick against the
// desk's limits, until the kill switch is pressed. It returns how many
// ticks it checked.
func watch(ticks <-chan Tick, halt <-chan struct{}) int {
	checked := 0
	for {
		select {
		case t := <-ticks:
			checkLimits(t)
			checked++
		case <-halt:
			return checked
		}
	}
}

func checkLimits(t Tick) {
	// Compare the position in t.Symbol against the desk's limits.
}

func main() {
	// At the open, the feed has already queued the first 1,000 ticks when
	// the head of the desk presses the kill switch.
	ticks := make(chan Tick, 1000)
	for i := range 1000 {
		ticks <- Tick{Symbol: "ACME", Price: 100 + float64(i)/100}
	}
	halt := make(chan struct{}, 1)
	halt <- struct{}{}

	n := watch(ticks, halt)
	fmt.Printf("halted after checking %d ticks; %d still queued\n", n, len(ticks))
}
