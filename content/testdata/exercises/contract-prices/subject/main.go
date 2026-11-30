package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"
)

// contract holds customer C-1042's negotiated prices, in cents.
var contract = map[string]int{"SKU-100": 1250, "SKU-200": 410, "SKU-300": 9900, "SKU-400": 75}

// replica is one copy of the pricing database. How long a lookup takes
// depends on its cache; some lookups fail.
type replica struct {
	name    string
	latency map[string]time.Duration
	failing map[string]bool
}

func (r replica) price(ctx context.Context, customer, sku string) (int, error) {
	select {
	case <-time.After(r.latency[sku]):
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	if r.failing[sku] {
		return 0, fmt.Errorf("%s: lock timeout", r.name)
	}
	return contract[sku], nil
}

type quote struct {
	cents int
	from  string
	err   error
}

// PriceClient looks up contract prices. It asks the primary replica first,
// and also the backup if the primary hasn't answered within hedgeAfter or
// has failed. The first price wins.
type PriceClient struct {
	primary, backup replica
	hedgeAfter      time.Duration
}

func (pc *PriceClient) Price(ctx context.Context, customer, sku string) (int, string, error) {
	hctx, cancel := context.WithCancel(ctx)
	defer cancel()

	out := make(chan quote)
	ask := func(r replica) {
		go func() {
			cents, err := r.price(hctx, customer, sku)
			select {
			case out <- quote{cents, r.name, err}:
			case <-ctx.Done(): // the caller has gone: nobody will receive
			}
		}()
	}

	ask(pc.primary)
	hedge := time.NewTimer(pc.hedgeAfter)
	defer hedge.Stop()
	backupAsked := false
	var errs []error
	for {
		select {
		case q := <-out:
			if q.err == nil {
				return q.cents, q.from, nil
			}
			errs = append(errs, q.err)
			if len(errs) == 2 {
				return 0, "", errors.Join(errs...)
			}
			if !backupAsked {
				ask(pc.backup)
				backupAsked = true
			}
		case <-hedge.C:
			if !backupAsked {
				ask(pc.backup)
				backupAsked = true
			}
		case <-ctx.Done():
			return 0, "", ctx.Err()
		}
	}
}

var client = &PriceClient{
	primary: replica{
		name:    "primary",
		latency: map[string]time.Duration{"SKU-100": 5 * time.Millisecond, "SKU-200": time.Second, "SKU-300": 80 * time.Millisecond, "SKU-400": 5 * time.Millisecond},
		failing: map[string]bool{"SKU-400": true},
	},
	backup: replica{
		name:    "backup",
		latency: map[string]time.Duration{"SKU-100": 10 * time.Millisecond, "SKU-200": 10 * time.Millisecond, "SKU-300": 200 * time.Millisecond, "SKU-400": 10 * time.Millisecond},
	},
	hedgeAfter: 50 * time.Millisecond,
}

// run prices the lines of one invoice, as the nightly invoicing job does
// for every customer.
func run(ctx context.Context) []string {
	var lines []string
	for _, sku := range []string{"SKU-100", "SKU-200", "SKU-300", "SKU-400"} {
		cents, from, err := client.Price(ctx, "C-1042", sku)
		if err != nil {
			lines = append(lines, fmt.Sprintf("%s: not priced (%v)", sku, err))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s: %d.%02d from %s", sku, cents/100, cents%100, from))
	}
	return lines
}

func main() {
	for _, line := range run(context.Background()) {
		fmt.Println(line)
	}
	time.Sleep(50 * time.Millisecond) // the job moves on to the next customer
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
