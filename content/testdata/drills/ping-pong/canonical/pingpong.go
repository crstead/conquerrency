// Package pingpong passes a turn back and forth between two goroutines.
package pingpong

// Play runs n rounds of ping(round) then pong(round), strictly taking
// turns. Play calls ping itself, without starting a goroutine for it;
// pong runs on one goroutine that Play starts. It returns once
// pong(n-1) has returned.
func Play(n int, ping, pong func(round int)) {
	toPong, toPing := make(chan int), make(chan int)
	go func() {
		for round := range toPong {
			pong(round)
			toPing <- round
		}
	}()
	for round := range n {
		ping(round)
		toPong <- round
		<-toPing
	}
	close(toPong)
}
