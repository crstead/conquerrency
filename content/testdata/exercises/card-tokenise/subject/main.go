package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// vaultLimit is the card vault's limit: at most 10 calls in any second.
// Over that, it starts refusing calls with 429 Too Many Requests.
const vaultLimit = 10

// limiter keeps calls to the vault within vaultLimit.
type limiter chan struct{}

func newLimiter(n int) limiter { return make(limiter, n) }

func (l limiter) acquire() { l <- struct{}{} }
func (l limiter) release() { <-l }

// vault is a stand-in for the card vault: it swaps a card number for a
// token, which takes 20ms, and records when each call was made and how many
// were in progress at once.
type vault struct {
	mu     sync.Mutex
	start  time.Time
	calls  []time.Duration
	inside int
	most   int
}

func (v *vault) tokenise(card string) string {
	v.mu.Lock()
	v.calls = append(v.calls, time.Since(v.start))
	v.inside++
	v.most = max(v.most, v.inside)
	v.mu.Unlock()

	time.Sleep(20 * time.Millisecond)

	v.mu.Lock()
	v.inside--
	v.mu.Unlock()
	return "tok_" + card[len(card)-4:]
}

// tokeniseAll swaps every card in a merchant's import for a token, calling
// the vault for all of them at once but keeping within its limit.
func tokeniseAll(cards []string, v *vault) []string {
	lim := newLimiter(vaultLimit)
	tokens := make([]string, len(cards))
	var wg sync.WaitGroup
	for i, card := range cards {
		wg.Go(func() {
			lim.acquire()
			defer lim.release()
			tokens[i] = v.tokenise(card)
		})
	}
	wg.Wait()
	return tokens
}

// busiest returns the most calls made in any span of one second.
func busiest(calls []time.Duration) int {
	calls = slices.Clone(calls)
	slices.Sort(calls)
	most := 0
	for i := range calls {
		n := 0
		for j := i; j < len(calls) && calls[j]-calls[i] < time.Second; j++ {
			n++
		}
		most = max(most, n)
	}
	return most
}

func run() []string {
	var cards []string
	for i := range 100 {
		cards = append(cards, fmt.Sprintf("4111 1111 1111 %04d", i))
	}
	v := &vault{start: time.Now()}
	tokeniseAll(cards, v)
	return []string{
		fmt.Sprintf("most at once: %d", v.most),
		fmt.Sprintf("busiest second: %d calls", busiest(v.calls)),
	}
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
