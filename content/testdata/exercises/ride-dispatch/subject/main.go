package main

import (
	"fmt"
	"sync"
	"time"
)

// Offer is a ride offered to the drivers nearby.
type Offer struct {
	ID     int
	Pickup string
}

// Driver is a driver's app, connected to the dispatch hub.
type Driver struct {
	Name string
	send chan Offer
}

// Hub sends ride offers to every connected driver. One goroutine, run,
// owns the set of drivers; everything else talks to it over channels.
type Hub struct {
	register   chan *Driver
	unregister chan *Driver
	offers     chan Offer
}

func NewHub() *Hub {
	h := &Hub{
		register:   make(chan *Driver),
		unregister: make(chan *Driver),
		offers:     make(chan Offer),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	drivers := map[*Driver]bool{}
	for {
		select {
		case d := <-h.register:
			drivers[d] = true
		case d := <-h.unregister:
			if drivers[d] {
				delete(drivers, d)
				close(d.send)
			}
		case o, ok := <-h.offers:
			if !ok {
				return
			}
			for d := range drivers {
				d.send <- o
			}
		}
	}
}

func (h *Hub) Connect(name string) *Driver {
	d := &Driver{Name: name, send: make(chan Offer, 1)}
	h.register <- d
	return d
}

func (h *Hub) Disconnect(d *Driver) { h.unregister <- d }

func run() {
	h := NewHub()
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[string]int{}

	var drivers []*Driver
	for _, name := range []string{"amara", "bilal", "chen", "dana"} {
		d := h.Connect(name)
		drivers = append(drivers, d)
		wg.Go(func() {
			for range d.send {
				mu.Lock()
				seen[d.Name]++
				mu.Unlock()
			}
		})
	}

	// Eli finishes his shift after two offers: the app saves his
	// earnings, then disconnects.
	eli := h.Connect("eli")
	wg.Go(func() {
		for range 2 {
			<-eli.send
		}
		time.Sleep(10 * time.Millisecond) // saving
		h.Disconnect(eli)
	})

	for id := 1; id <= 20; id++ {
		h.offers <- Offer{ID: id, Pickup: "Central Station"}
	}
	for _, d := range drivers {
		h.Disconnect(d)
	}
	close(h.offers)
	wg.Wait()
	fmt.Println("offers seen by each driver:", seen)
}

func main() {
	run()
}
