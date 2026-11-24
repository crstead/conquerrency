package main

import (
	"fmt"
	"sync"
	"time"
)

// Txn is one transaction from the bank feed.
type Txn struct {
	ID    int
	Cents int64
}

// books is the bookkeeping system. It takes transactions in journals,
// numbered from 1, and only accepts the next journal in sequence. Posting
// takes 100ms per transaction.
type books struct {
	mu     sync.Mutex
	next   int // the journal it expects next
	posted int // transactions in the books
	log    []string
}

func (b *books) post(seq int, txns []Txn) {
	time.Sleep(time.Duration(len(txns)) * 100 * time.Millisecond)
	b.mu.Lock()
	defer b.mu.Unlock()
	if seq != b.next {
		b.log = append(b.log, fmt.Sprintf("journal %d rejected: expected journal %d", seq, b.next))
		return
	}
	b.next++
	b.posted += len(txns)
	b.log = append(b.log, fmt.Sprintf("journal %d posted: %d transactions", seq, len(txns)))
}

func (b *books) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.posted
}

const (
	journalSize = 4
	maxWait     = time.Second
)

// importFeed posts the feed's transactions to the books in journals of up
// to journalSize: a journal is posted when it's full, or maxWait after its
// first transaction. When the feed is closed it posts what's left and
// returns.
func importFeed(feed <-chan Txn, b *books) {
	t := time.NewTimer(maxWait)
	t.Stop()
	defer t.Stop()
	var journal []Txn
	seq := 0
	flush := func() {
		t.Stop()
		seq++
		// Post in the background, so that a slow post doesn't hold up the
		// feed.
		go b.post(seq, journal)
		journal = nil
	}
	for {
		select {
		case txn, ok := <-feed:
			if !ok {
				if len(journal) > 0 {
					flush()
				}
				return
			}
			journal = append(journal, txn)
			if len(journal) == 1 {
				t.Reset(maxWait)
			}
			if len(journal) == journalSize {
				flush()
			}
		case <-t.C:
			flush()
		}
	}
}

func run() []string {
	b := &books{next: 1}
	feed := make(chan Txn)
	go func() {
		// The end of the day's feed: four transactions at once, a fifth at
		// 100ms, and the feed closes at 150ms.
		for i := 1; i <= 4; i++ {
			feed <- Txn{i, 1999}
		}
		time.Sleep(100 * time.Millisecond)
		feed <- Txn{5, 4250}
		time.Sleep(50 * time.Millisecond)
		close(feed)
	}()
	importFeed(feed, b)
	out := []string{fmt.Sprintf("import returned with %d of 5 transactions in the books", b.count())}

	time.Sleep(time.Second) // the service stays up a while longer
	b.mu.Lock()
	defer b.mu.Unlock()
	out = append(out, b.log...)
	return append(out, fmt.Sprintf("books: %d of 5 transactions", b.posted))
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
