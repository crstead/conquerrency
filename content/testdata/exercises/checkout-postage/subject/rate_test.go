package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

// The carrier takes 3s, so Rate must give up at 2s with the fallback.
// synctest makes the seconds fake, so the test doesn't wait for them.
func TestSlowCarrierGetsFallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
		if !fallback || rate != FallbackRate {
			t.Errorf("Rate = %v (fallback %v), want the fallback %v", rate, fallback, FallbackRate)
		}
		if d := time.Since(start); d != RateTimeout {
			t.Errorf("Rate took %v, want exactly %v", d, RateTimeout)
		}
	})
}
