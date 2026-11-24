package notify

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestSendAllKeepsToTheLimit(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var sent []time.Duration
		start := time.Now()
		send := func(ctx context.Context, m Message) error {
			mu.Lock()
			sent = append(sent, time.Since(start))
			mu.Unlock()
			return nil
		}
		var msgs []Message
		for i := range 20 {
			msgs = append(msgs, Message{To: fmt.Sprintf("+44 7700 9000%02d", i), Text: "Your parcel is on its way"})
		}
		if err := SendAll(context.Background(), msgs, 5, send); err != nil {
			t.Fatalf("SendAll = %v, want nil", err)
		}
		inFirstSecond := 0
		for _, d := range sent {
			if d < time.Second {
				inFirstSecond++
			}
		}
		if inFirstSecond > 5 {
			t.Errorf("%d texts sent in the first second, want at most 5", inFirstSecond)
		}
	})
}
