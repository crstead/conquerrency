package main

import "fmt"

type request struct {
	n     int
	reply chan int
}

// server doubles each request's number and sends it back on the request's
// reply channel.
func server(reqs <-chan request) {
	for r := range reqs {
		r.reply <- r.n * 2
	}
}

func run() (int, int) {
	reqs := make(chan request)
	defer close(reqs)
	go server(reqs)

	reply := make(chan int)
	reqs <- request{1, reply}
	reqs <- request{2, reply}
	return <-reply, <-reply
}

func main() {
	fmt.Println(run())
}
