package main

import (
	"fmt"
	"time"
)

// replica is one copy of a key-value store; it answers after its delay.
type replica struct {
	name  string
	delay time.Duration
}

func (r replica) get(key string) string {
	time.Sleep(r.delay)
	return r.name + "/" + key
}

// fastest asks every replica at once and returns the first answer. The
// buffer means a replica that answers after we've returned doesn't get
// stuck.
func fastest(replicas []replica, key string) string {
	answers := make(chan string, 1)
	for _, r := range replicas {
		go func() { answers <- r.get(key) }()
	}
	return <-answers
}

func run() (string, string) {
	a := fastest([]replica{
		{"eu", 10 * time.Millisecond},
		{"us", 60 * time.Millisecond},
	}, "alice")
	b := fastest([]replica{
		{"eu", 110 * time.Millisecond},
		{"us", 10 * time.Millisecond},
		{"ap", 60 * time.Millisecond},
	}, "bob")
	return a, b
}

func main() {
	fmt.Println(run())
}
