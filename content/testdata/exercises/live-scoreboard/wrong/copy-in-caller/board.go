package scores

import "maps"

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
			reply <- scores
		case <-b.quit:
			return
		}
	}
}

func (b *Board) Add(team string, points int) {
	b.adds <- add{team, points}
}

// The copy is taken in the caller's goroutine, so cloning reads the
// owner's map while the owner may be writing it.
func (b *Board) Standings() map[string]int {
	reply := make(chan map[string]int, 1)
	b.standings <- reply
	return maps.Clone(<-reply)
}

func (b *Board) Close() {
	close(b.quit)
	<-b.done
}
