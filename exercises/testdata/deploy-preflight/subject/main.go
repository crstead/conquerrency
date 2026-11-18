package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

// check is one test that must pass before a deploy goes ahead. It takes a
// while, then reports a problem, or nil if all is well.
type check struct {
	name  string
	delay time.Duration
	err   error
}

func (c check) run() error {
	time.Sleep(c.delay)
	return c.err
}

var checks = []check{
	{"disk", 10 * time.Millisecond, nil},
	{"dns", 60 * time.Millisecond, errors.New("dns: no such host")},
	{"certs", 110 * time.Millisecond, nil},
	{"migrations", 160 * time.Millisecond, nil},
}

// preflight runs every check at once and returns the first problem, or nil
// if they all pass.
func preflight(checks []check) error {
	errs := make(chan error)
	for _, c := range checks {
		go func() { errs <- c.run() }()
	}
	for range checks {
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}

func main() {
	err := preflight(checks)
	time.Sleep(300 * time.Millisecond) // every check has finished by now
	fmt.Println("preflight:", err)
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
