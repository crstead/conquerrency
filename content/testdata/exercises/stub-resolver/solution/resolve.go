package resolver

import (
	"context"
	"errors"
	"net/netip"
)

// An Upstream asks one upstream DNS resolver for name's address. It gives
// up and returns ctx.Err() once ctx is done.
type Upstream func(ctx context.Context, name string) (netip.Addr, error)

// Resolve asks every upstream at once and returns the first address any
// of them finds. If they all fail, it returns their errors joined.
func Resolve(ctx context.Context, name string, upstreams []Upstream) (netip.Addr, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type answer struct {
		addr netip.Addr
		err  error
	}
	// Room for every upstream's answer: once Resolve has returned nobody
	// receives, and the upstreams that lost must still be able to send
	// and finish.
	answers := make(chan answer, len(upstreams))
	for _, u := range upstreams {
		go func() {
			addr, err := u(ctx, name)
			answers <- answer{addr, err}
		}()
	}

	var errs []error
	for range upstreams {
		a := <-answers
		if a.err == nil {
			return a.addr, nil
		}
		errs = append(errs, a.err)
	}
	return netip.Addr{}, errors.Join(errs...)
}
