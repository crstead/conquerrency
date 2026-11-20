package scores

import "maps"

// A Board keeps the points of every team in a quiz night. One goroutine,
// started by NewBoard, owns the scores; the methods send it requests.
type Board struct {
	adds      chan add
	standings chan chan map[string]int
	quit      chan struct{}
	done      chan struct{}
}

type add struct {
	team   string
	points int
}

func NewBoard() *Board {
	b := &Board{
		adds:      make(chan add),
		standings: make(chan chan map[string]int),
		quit:      make(chan struct{}),
		done:      make(chan struct{}),
	}
	go b.run()
	return b
}

func (b *Board) run() {
	defer close(b.done)
	scores := map[string]int{}
	for {
		select {
		case a := <-b.adds:
			scores[a.team] += a.points
		case reply := <-b.standings:
			// A map is a reference: sending scores itself would let the
			// caller read it while this goroutine goes on writing it. The
			// copy is made here, by the owner, and only the copy leaves.
			reply <- maps.Clone(scores)
		case <-b.quit:
			return
		}
	}
}

// Add gives a team points.
func (b *Board) Add(team string, points int) {
	b.adds <- add{team, points}
}

// Standings returns every team's points so far. The map is the caller's to
// keep.
func (b *Board) Standings() map[string]int {
	reply := make(chan map[string]int, 1)
	b.standings <- reply
	return <-reply
}

// Close stops the board. No method is called after Close.
func (b *Board) Close() {
	close(b.quit)
	<-b.done
}
