package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// provider is one weather API. It answers after its delay, or fails with
// the error it has for a country.
type provider struct {
	name   string
	delay  time.Duration
	errFor map[string]error
}

var errNoCoverage = errors.New("no coverage for this country")

func (p provider) forecast(ctx context.Context, resort, country string) (string, error) {
	wait := p.delay
	err := p.errFor[country]
	if err != nil {
		wait = 5 * time.Millisecond // errors come back quickly
	}
	select {
	case <-time.After(wait):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", p.name, err)
	}
	return fmt.Sprintf("-4°C, fresh snow (%s)", p.name), nil
}

var providers = []provider{
	{"nimbus", 20 * time.Millisecond, map[string]error{"CH": errNoCoverage}},
	{"stratus", 60 * time.Millisecond, nil},
	{"cirrus", 90 * time.Millisecond, nil},
}

// forecast asks every provider at once and shows whatever comes back
// first, so the page never waits for a slow provider.
func forecast(ctx context.Context, resort, country string) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type reply struct {
		text string
		err  error
	}
	replies := make(chan reply, len(providers))
	for _, p := range providers {
		go func() {
			text, err := p.forecast(ctx, resort, country)
			replies <- reply{text, err}
		}()
	}
	r := <-replies
	return r.text, r.err
}

func run() []string {
	var lines []string
	for _, r := range []struct{ resort, country string }{
		{"Chamonix", "FR"},
		{"Zermatt", "CH"},
	} {
		text, err := forecast(context.Background(), r.resort, r.country)
		if err != nil {
			text = "forecast unavailable: " + err.Error()
		}
		lines = append(lines, r.resort+": "+text)
	}
	return lines
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
