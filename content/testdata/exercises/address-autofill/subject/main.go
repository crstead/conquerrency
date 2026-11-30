package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// provider is one address-lookup API. It answers after its delay, or
// gives up when ctx is done.
type provider struct {
	name  string
	delay time.Duration
}

func (p provider) lookup(ctx context.Context, postcode string) (string, error) {
	select {
	case <-time.After(p.delay):
		return "10 Downing Street, London " + postcode, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

var providers = []provider{
	{"addressly", 40 * time.Millisecond},
	{"postfinder", 15 * time.Millisecond},
	{"geopost", 70 * time.Millisecond},
}

// autofill asks every provider at once and returns the first address
// found. It also returns how long each provider took, in the order of
// providers, for the latency dashboard.
func autofill(ctx context.Context, postcode string) (string, []time.Duration, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	took := make([]time.Duration, len(providers))
	type answer struct {
		address string
		err     error
	}
	answers := make(chan answer, len(providers))
	for i, p := range providers {
		go func() {
			start := time.Now()
			address, err := p.lookup(ctx, postcode)
			took[i] = time.Since(start)
			answers <- answer{address, err}
		}()
	}

	var errs []error
	for range providers {
		a := <-answers
		if a.err == nil {
			return a.address, took, nil
		}
		errs = append(errs, a.err)
	}
	return "", took, errors.Join(errs...)
}

// record sends one provider's latency to the dashboard.
func record(name string, d time.Duration) {
	fmt.Printf("  %s: %v\n", name, d.Round(5*time.Millisecond))
}

func run() string {
	address, took, err := autofill(context.Background(), "SW1A 2AA")
	if err != nil {
		return "type your address: " + err.Error()
	}
	fmt.Println("latency:")
	for i, d := range took {
		record(providers[i].name, d)
	}
	return address
}

func main() {
	fmt.Println("address:", run())
	time.Sleep(100 * time.Millisecond) // the checkout page stays open
}
