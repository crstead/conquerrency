package main

import (
	"fmt"
	"sync"
	"time"
)

// CarPark runs the barrier of a city-centre car park. Cars that find it
// full queue at the barrier until a space frees up.
type CarPark struct {
	mu     sync.Mutex
	cond   *sync.Cond // broadcast when a car leaves
	spaces int
	free   int
}

func NewCarPark(spaces int) *CarPark {
	p := &CarPark{spaces: spaces, free: spaces}
	p.cond = sync.NewCond(&p.mu)
	return p
}

// Enter lets a car in, waiting at the barrier while the car park is full.
func (p *CarPark) Enter(plate string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.free == 0 {
		p.cond.Wait()
	}
	p.free--
}

// Leave lets a car out and wakes the queue at the barrier.
func (p *CarPark) Leave(plate string) {
	p.mu.Lock()
	p.free++
	p.mu.Unlock()
	p.cond.Broadcast()
}

// Inside reports how many cars are parked.
func (p *CarPark) Inside() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.spaces - p.free
}

func run() {
	p := NewCarPark(2)
	p.Enter("LK21 FMX")
	p.Enter("BD70 RTU")
	fmt.Println("full:", p.Inside(), "of 2 spaces taken")

	// Three more cars arrive and queue at the barrier.
	for _, plate := range []string{"YR19 KAE", "SN68 WOP", "GF23 HHL"} {
		go p.Enter(plate)
	}
	time.Sleep(50 * time.Millisecond)

	p.Leave("LK21 FMX")
	time.Sleep(50 * time.Millisecond)
	fmt.Println("after one car left:", p.Inside(), "cars inside")
}

func main() {
	run()
}
