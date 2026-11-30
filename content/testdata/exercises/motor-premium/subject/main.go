package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Driver struct {
	Name     string
	Postcode string
	Age      int
}

// Quote is a motor insurance quote, priced in the background while the
// quote page is being built.
type Quote struct {
	mu      sync.Mutex
	cond    *sync.Cond // broadcast when the quote has been priced
	premium int        // pence per year
	err     error
}

// StartQuote starts pricing a quote for d with the rating engine.
func StartQuote(d Driver, rate func(Driver) (int, error)) *Quote {
	q := &Quote{}
	q.cond = sync.NewCond(&q.mu)
	go func() {
		premium, err := rate(d)
		q.mu.Lock()
		q.premium, q.err = premium, err
		q.mu.Unlock()
		q.cond.Broadcast()
	}()
	return q
}

// Result waits for the quote to be priced and returns the yearly premium.
func (q *Quote) Result() (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.cond.Wait()
	return q.premium, q.err
}

// ratingEngine prices a driver's cover. New drivers take the full
// underwriting model; returning customers are priced from last year's
// premium, which is cached.
func ratingEngine(d Driver) (int, error) {
	if d.Name == "Priya Raman" { // a returning customer
		return 48_120, nil
	}
	time.Sleep(200 * time.Millisecond)
	return 61_240, nil
}

// quotePage builds the quote page, pricing the quote meanwhile.
func quotePage(out io.Writer, d Driver) {
	q := StartQuote(d, ratingEngine)
	time.Sleep(20 * time.Millisecond) // render the page around the price
	premium, err := q.Result()
	if err != nil {
		fmt.Fprintf(out, "%s: no quote: %v\n", d.Name, err)
		return
	}
	fmt.Fprintf(out, "%s: £%d.%02d a year\n", d.Name, premium/100, premium%100)
}

func run(out io.Writer) {
	quotePage(out, Driver{Name: "Tom Osei", Postcode: "LS6 2AB", Age: 34})
	quotePage(out, Driver{Name: "Priya Raman", Postcode: "BS3 4QT", Age: 41})
}

func main() {
	run(os.Stdout)
}
