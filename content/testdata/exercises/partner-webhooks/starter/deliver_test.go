package webhook

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestDeliverAllKeepsToTheLimitWhenPostsFail(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var posts []time.Duration
		seen := map[string]bool{}
		start := time.Now()
		post := func(ctx context.Context, e Event) error {
			mu.Lock()
			defer mu.Unlock()
			posts = append(posts, time.Since(start))
			if !seen[e.ID] { // the partner's endpoint drops every first try today
				seen[e.ID] = true
				return errors.New("502 bad gateway")
			}
			return nil
		}
		var events []Event
		for i := range 10 {
			events = append(events, Event{ID: fmt.Sprintf("evt_%d", i), Body: []byte(`{"type":"order.paid"}`)})
		}
		if err := DeliverAll(context.Background(), events, 5, post); err != nil {
			t.Fatalf("DeliverAll = %v, want nil", err)
		}
		slices.Sort(posts)
		for i := 0; i+5 < len(posts); i++ {
			if posts[i+5]-posts[i] < time.Second {
				t.Fatalf("6 requests between %v and %v, want at most 5 in any second", posts[i], posts[i+5])
			}
		}
	})
}
