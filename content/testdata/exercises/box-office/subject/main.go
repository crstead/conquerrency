package main

import (
	"fmt"
	"sync"
	"time"
)

// A Hall sells the seats of one screening. A single goroutine, serve, owns
// the seat count; everyone else asks it over h.reqs.
type Hall struct {
	reqs  chan chan int // each request is the channel to send its answer on
	seats int
	sold  int
}

func NewHall(seats int) *Hall {
	h := &Hall{reqs: make(chan chan int), seats: seats}
	go h.serve()
	return h
}

// serve hands out seats 1, 2, 3, ... and then 0 once the hall is full.
func (h *Hall) serve() {
	for reply := range h.reqs {
		if h.sold == h.seats {
			reply <- 0
			continue
		}
		h.sold++
		reply <- h.sold
	}
}

// Book returns the customer's seat number, or 0 if the screening is sold
// out.
func (h *Hall) Book() int {
	reply := make(chan int)
	h.reqs <- reply
	return <-reply
}

// Sold returns how many seats have been sold, for the board in the foyer.
func (h *Hall) Sold() int {
	return h.sold
}

// Close stops selling.
func (h *Hall) Close() {
	close(h.reqs)
}

// showOnBoard stands in for the board in the foyer.
func showOnBoard(text string) {}

func run() (seated, turnedAway int) {
	h := NewHall(40)
	defer h.Close()

	stop := make(chan struct{})
	boardDone := make(chan struct{})
	go func() { // the board in the foyer refreshes every millisecond
		defer close(boardDone)
		for {
			showOnBoard(fmt.Sprintf("%d of 40 seats sold", h.Sold()))
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()

	seats := make([]int, 50) // 50 customers book at once
	var wg sync.WaitGroup
	for i := range seats {
		wg.Go(func() { seats[i] = h.Book() })
	}
	wg.Wait()
	close(stop)
	<-boardDone

	for _, s := range seats {
		if s == 0 {
			turnedAway++
		} else {
			seated++
		}
	}
	return seated, turnedAway
}

func main() {
	seated, turnedAway := run()
	fmt.Printf("%d customers got a seat, %d were turned away\n", seated, turnedAway)
}
