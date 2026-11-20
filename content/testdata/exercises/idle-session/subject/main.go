package main

import (
	"fmt"
	"time"
)

// watch follows one client's messages for the support dashboard. If the
// client sends nothing for idle, it reports the client as idle (the
// dashboard greys them out); the next message brings them back. It returns
// when msgs is closed.
func watch(name string, msgs <-chan string, idle time.Duration) {
	t := time.NewTimer(idle)
	for {
		select {
		case m, ok := <-msgs:
			if !ok {
				fmt.Println(name, "left")
				return
			}
			fmt.Println(name+":", m)
			// Restart the idle timer. Stop it first, and if it had already
			// fired, drain its channel, so that a stale tick can't show up
			// straight after the Reset.
			if !t.Stop() {
				<-t.C
			}
			t.Reset(idle)
		case <-t.C:
			fmt.Println(name, "is idle")
		}
	}
}

func run() {
	msgs := make(chan string)
	done := make(chan struct{})
	go func() {
		watch("alice", msgs, 100*time.Millisecond)
		close(done)
	}()

	msgs <- "hello"
	time.Sleep(50 * time.Millisecond)
	msgs <- "my order hasn't arrived"
	time.Sleep(300 * time.Millisecond) // alice looks for the order number
	msgs <- "it's 4417"
	close(msgs)
	<-done
}

func main() {
	run()
}
