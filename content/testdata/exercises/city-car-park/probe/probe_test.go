package main

import (
	"runtime"
	"testing"
	"testing/synctest"
)

// One car waits at a full car park with one space, so Leave's Broadcast
// wakes just that one car: what Signal would do. A new car reaches the
// barrier straight after the Leave, before the woken car has the lock back
// (with one P, the goroutine that called Leave runs on first), finds the
// space free and takes it. The woken car then goes in too.
func TestWokenCarFindsSpaceTaken(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	synctest.Test(t, func(t *testing.T) {
		p := NewCarPark(1)
		p.Enter("LK21 FMX")
		woken := make(chan struct{})
		go func() {
			p.Enter("YR19 KAE")
			close(woken)
		}()
		synctest.Wait() // YR19 KAE is waiting at the barrier

		p.Leave("LK21 FMX")
		p.Enter("PE72 XNB") // arrives just as the space frees up
		<-woken
		if n := p.Inside(); n != 2 {
			t.Fatalf("%d cars inside, expected the woken car to go in over the 1 space", n)
		}
	})
}
