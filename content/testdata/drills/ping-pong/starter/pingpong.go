// Package pingpong passes a turn back and forth between two goroutines.
package pingpong

// Play runs n rounds of ping(round) then pong(round), strictly taking
// turns: ping on the calling goroutine, pong on one goroutine that Play
// starts. It returns once pong(n-1) has returned.
func Play(n int, ping, pong func(round int)) {
}
