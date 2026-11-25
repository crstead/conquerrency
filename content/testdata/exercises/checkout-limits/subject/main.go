package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// ruleFile is the risk team's file of the largest order allowed from each
// country. Countries that aren't listed have no limit. (Someone left a
// blank line in it.)
const ruleFile = `GB 5000
FR 4000

DE 3000
NG 500`

var fetches atomic.Int32

// fetchRuleFile stands in for downloading the rule file.
func fetchRuleFile() string {
	fetches.Add(1)
	return ruleFile
}

// Rules checks orders against the risk team's limits, loaded on first use.
type Rules struct {
	once   sync.Once
	limits map[string]int
}

func (r *Rules) load() {
	r.limits = map[string]int{}
	for line := range strings.Lines(fetchRuleFile()) {
		f := strings.Fields(line)
		limit, _ := strconv.Atoi(f[1])
		r.limits[f[0]] = limit
	}
}

// Allow reports whether an order of amount from country may go through.
func (r *Rules) Allow(country string, amount int) bool {
	r.once.Do(r.load)
	limit, ok := r.limits[country]
	return !ok || amount <= limit
}

// handle runs one checkout request. Like net/http, it recovers a panic in
// the handler and answers that request with an internal error.
func handle(f func()) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("internal error: %v", p)
		}
	}()
	f()
	return nil
}

func main() {
	rules := &Rules{}

	// Three checkouts arrive at once, all for 900 from Nigeria.
	var failed, allowed atomic.Int32
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			err := handle(func() {
				if rules.Allow("NG", 900) {
					allowed.Add(1)
				}
			})
			if err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Printf("first checkouts: %d failed, %d allowed\n", failed.Load(), allowed.Load())

	for _, o := range []struct {
		country string
		amount  int
	}{{"GB", 6000}, {"FR", 3500}, {"DE", 9000}, {"NG", 900}} {
		handle(func() {
			fmt.Printf("%s %d allowed: %v\n", o.country, o.amount, rules.Allow(o.country, o.amount))
		})
	}
	fmt.Println("rule file fetches:", fetches.Load())
}
