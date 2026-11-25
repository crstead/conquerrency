package main

import (
	"fmt"
	"io"
	"os"
)

// Robot is a picking robot in a two-lane aisle: its position along the
// aisle, its lane (0 or 1), and the way it's heading (+1 or -1).
type Robot struct {
	Name          string
	X, Lane, Head int
}

type Move string

const (
	Forward  Move = "forward"
	Sidestep Move = "sidestep" // change lanes
	Wait     Move = "wait"
)

// A rule is a robot's driving logic: from what it sees at the start of a
// tick, it picks its move for that tick.
type rule func(me, other Robot) Move

// polite gives way: if the other robot is right in front, in the same
// lane, step into the other lane to let it by; otherwise carry on.
func polite(me, other Robot) Move {
	if other.Lane == me.Lane && other.X == me.X+me.Head {
		return Sidestep
	}
	return Forward
}

type view struct{ me, other Robot }

// drive is a robot's onboard controller. Each tick it gets what the
// robot sees and answers with its move.
func drive(r rule, views <-chan view, moves chan<- Move) {
	for v := range views {
		moves <- r(v.me, v.other)
	}
}

// apply carries out a move. Moving forward into a spot where the other
// robot is (at the start of the tick) is refused, and the robot stays put.
func apply(r Robot, m Move, other Robot) Robot {
	switch m {
	case Forward:
		if !(other.Lane == r.Lane && other.X == r.X+r.Head) {
			r.X += r.Head
		}
	case Sidestep:
		r.Lane = 1 - r.Lane
	}
	return r
}

// simulate is the aisle's traffic controller. Each tick it shows both
// robots the aisle as it is, collects their moves, and carries them out
// together. It stops once the robots are past each other, or after
// maxTicks.
func simulate(out io.Writer, rules [2]rule, maxTicks int) (a, b Robot, passed bool) {
	a = Robot{Name: "A", X: 0, Lane: 0, Head: +1}
	b = Robot{Name: "B", X: 1, Lane: 0, Head: -1}
	var views [2]chan view
	var moves [2]chan Move
	for i := range 2 {
		views[i], moves[i] = make(chan view), make(chan Move)
		go drive(rules[i], views[i], moves[i])
	}
	defer func() {
		for _, v := range views {
			close(v)
		}
	}()

	for tick := 1; tick <= maxTicks; tick++ {
		views[0] <- view{a, b}
		views[1] <- view{b, a}
		ma, mb := <-moves[0], <-moves[1]
		a, b = apply(a, ma, b), apply(b, mb, a)
		fmt.Fprintf(out, "tick %d: A %s, B %s; A at %d in lane %d, B at %d in lane %d\n",
			tick, ma, mb, a.X, a.Lane, b.X, b.Lane)
		if a.X > b.X {
			fmt.Fprintf(out, "past each other after %d ticks\n", tick)
			return a, b, true
		}
	}
	fmt.Fprintf(out, "still face to face after %d ticks\n", maxTicks)
	return a, b, false
}

func main() {
	// Robot A heads up the aisle and robot B down it, and they meet
	// head-on in lane 0. Both run the same software.
	simulate(os.Stdout, [2]rule{polite, polite}, 6)
}
