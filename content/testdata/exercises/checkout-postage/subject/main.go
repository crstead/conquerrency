package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"
)

// FallbackRate is the flat shipping rate shown when the carrier is too
// slow to answer: checkout must never wait more than RateTimeout.
const (
	FallbackRate = 7.95
	RateTimeout  = 2 * time.Second
)

// Rate asks the carrier's API at url for a shipping rate, giving up
// after RateTimeout. It reports whether the rate is the fallback.
func Rate(ctx context.Context, client *http.Client, url string) (rate float64, fallback bool) {
	ctx, cancel := context.WithTimeout(ctx, RateTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return FallbackRate, true
	}
	resp, err := client.Do(req)
	if err != nil {
		return FallbackRate, true
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return FallbackRate, true
	}
	r, err := strconv.ParseFloat(strings.TrimSpace(string(body)), 64)
	if err != nil {
		return FallbackRate, true
	}
	return r, false
}

func main() {
	// A stand-in for the carrier on a bad day: it takes 3 seconds.
	carrier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second):
			fmt.Fprintln(w, "5.40")
		case <-r.Context().Done():
		}
	}))
	defer carrier.Close()

	start := time.Now()
	rate, fallback := Rate(context.Background(), carrier.Client(), carrier.URL)
	fmt.Printf("rate %.2f (fallback: %v) after %.0fs\n", rate, fallback, time.Since(start).Seconds())
}
