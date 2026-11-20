package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// Deposits and balances work: they don't call back into the ledger.
func TestDepositAndBalance(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLedger()
		defer l.Close()
		if got := l.Deposit("alice", 100); got != 100 {
			t.Errorf("Deposit = %d, want 100", got)
		}
		if got := l.Balance("alice"); got != 100 {
			t.Errorf("Balance = %d, want 100", got)
		}
	})
}

// fixedRun is run with the transfer reading accounts directly.
func fixedRun(l *Ledger) {
	accounts := map[string]int{}
	for r := range l.reqs {
		switch r.kind {
		case deposit:
			accounts[r.to] += r.amount
			r.reply <- response{balance: accounts[r.to]}
		case balance:
			r.reply <- response{balance: accounts[r.from]}
		case transfer:
			if accounts[r.from] < r.amount {
				r.reply <- response{err: errInsufficient}
				continue
			}
			accounts[r.from] -= r.amount
			accounts[r.to] += r.amount
			r.reply <- response{balance: accounts[r.from]}
		}
	}
}

func TestFixedTransfer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &Ledger{reqs: make(chan request)}
		go fixedRun(l)
		defer l.Close()
		l.Deposit("alice", 100)
		if left, err := l.Transfer("alice", "bob", 30); left != 70 || err != nil {
			t.Errorf("Transfer = %d, %v, want 70, nil", left, err)
		}
		if got := l.Balance("bob"); got != 30 {
			t.Errorf("bob has %d, want 30", got)
		}
	})
}

// A buffered request channel doesn't help: run's own request goes into the
// buffer, and run then waits for a reply only it could send. (The stuck
// goroutines are left behind; this probe fails anyway.)
func TestBufferedRequestsStillStuck(t *testing.T) {
	l := &Ledger{reqs: make(chan request, 8)}
	go l.run()
	done := make(chan struct{})
	go func() {
		defer close(done)
		l.Deposit("alice", 100)
		l.Transfer("alice", "bob", 30)
	}()
	select {
	case <-done:
		t.Error("with a buffered request channel, the transfer completed")
	case <-time.After(200 * time.Millisecond):
	}
}

// The transfer handler calls l.Balance from inside run, sending a request
// that only run could receive: main waits for the transfer's reply, run
// waits to send its own request, and synctest reports "deadlock: all
// goroutines in bubble are blocked".
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
