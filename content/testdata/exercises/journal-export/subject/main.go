package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Line is one line of a journal entry, in pence.
type Line struct {
	Account       string
	Debit, Credit int
}

// Entry is a journal entry from the billing system.
type Entry struct {
	Ref   string
	Lines []Line
}

func money(p int) string { return fmt.Sprintf("%d.%02d", p/100, p%100) }

// validate checks that the entry balances.
func (e Entry) validate() error {
	var dr, cr int
	for _, l := range e.Lines {
		dr += l.Debit
		cr += l.Credit
	}
	if dr != cr {
		return fmt.Errorf("debits %s, credits %s", money(dr), money(cr))
	}
	return nil
}

// format renders an entry as a row of the general ledger's import file.
// The template engine takes 10ms a line.
func format(e Entry) string {
	time.Sleep(time.Duration(len(e.Lines)) * 10 * time.Millisecond)
	var total int
	for _, l := range e.Lines {
		total += l.Debit
	}
	return fmt.Sprintf("%s posted: %d lines, %s\n", e.Ref, len(e.Lines), money(total))
}

// Sequencer lets workers run in parallel but take turns in input order.
type Sequencer struct {
	mu   sync.Mutex
	cond *sync.Cond // broadcast when the turn moves on
	next int        // whose turn it is
}

func NewSequencer() *Sequencer {
	s := &Sequencer{}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// InTurn waits for turn i, runs post, and passes the turn on to i+1.
func (s *Sequencer) InTurn(i int, post func()) {
	s.mu.Lock()
	for s.next != i {
		s.cond.Wait()
	}
	post()
	s.next++
	s.mu.Unlock()
	s.cond.Broadcast()
}

// postAll formats the entries in parallel and writes them to the ledger
// in their original order, as the ledger requires. Entries that don't
// balance are rejected and reported to the log.
func postAll(seq *Sequencer, entries []Entry, ledger, log io.Writer) {
	var wg sync.WaitGroup
	for i, e := range entries {
		wg.Go(func() {
			if err := e.validate(); err != nil {
				fmt.Fprintf(log, "%s rejected: %v\n", e.Ref, err)
				return
			}
			row := format(e)
			seq.InTurn(i, func() { io.WriteString(ledger, row) })
		})
	}
	wg.Wait()
}

// lockedWriter lets several goroutines share a writer.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

var entries = []Entry{
	{"JE-0411", []Line{{"1200 Receivables", 150000, 0}, {"4000 Revenue", 0, 150000}}},
	{"JE-0412", []Line{{"1200 Receivables", 36000, 0}, {"4000 Revenue", 0, 30000}, {"2200 VAT", 0, 6000}}},
	{"JE-0413", []Line{{"6100 Hosting", 120000, 0}, {"2100 Payables", 0, 112000}}},
	{"JE-0414", []Line{{"1000 Bank", 98000, 0}, {"1200 Receivables", 0, 98000}}},
	{"JE-0415", []Line{{"1200 Receivables", 24000, 0}, {"4000 Revenue", 0, 18000}, {"2200 VAT", 0, 4000}, {"4100 Fees", 0, 2000}}},
}

func run(out io.Writer) {
	w := &lockedWriter{w: out}
	postAll(NewSequencer(), entries, w, w)
	fmt.Fprintln(w, "export done")
}

func main() {
	run(os.Stdout)
}
