package main

import "fmt"

// send delivers one reminder. Here it only prints.
func send(to string) {
	fmt.Println("reminder sent to", to)
}

// remind hands each address to a sender goroutine and returns how many
// reminders it sent.
func remind(addrs []string) int {
	queue := make(chan string)
	done := make(chan int)
	go func() {
		n := 0
		for to := range queue {
			send(to)
			n++
		}
		done <- n
	}()

	for _, a := range addrs {
		queue <- a
	}
	return <-done
}

func main() {
	n := remind([]string{"ana@example.com", "ben@example.com", "cy@example.com"})
	fmt.Println(n, "reminders sent")
}
