package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

// With a real (loopback) server in the bubble, goroutines blocked in
// network I/O aren't durably blocked, so the fake clock never reaches the
// 2s timeout: the test hangs until the test binary's timeout.
func TestRealServerInBubbleHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		carrier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(3 * time.Second):
			case <-r.Context().Done():
			}
		}))
		defer carrier.Close()
		Rate(context.Background(), carrier.Client(), carrier.URL)
	})
}
