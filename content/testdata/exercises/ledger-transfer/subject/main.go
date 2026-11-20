package main

import (
	"errors"
	"fmt"
)

var errInsufficient = errors.New("insufficient funds")

type kind int

const (
	deposit kind = iota
	balance
	transfer
)

type request struct {
	kind     kind
	from, to string
	amount   int
	reply    chan response
}

type response struct {
	balance int
	err     error
}

// A Ledger keeps account balances. A single goroutine, run, owns them; the
// methods send it requests.
type Ledger struct {
	reqs chan request
}

func NewLedger() *Ledger {
	l := &Ledger{reqs: make(chan request)}
	go l.run()
	return l
}

func (l *Ledger) run() {
	accounts := map[string]int{}
	for r := range l.reqs {
		switch r.kind {
		case deposit:
			accounts[r.to] += r.amount
			r.reply <- response{balance: accounts[r.to]}
		case balance:
			r.reply <- response{balance: accounts[r.from]}
		case transfer:
			if l.Balance(r.from) < r.amount {
				r.reply <- response{err: errInsufficient}
				continue
			}
			accounts[r.from] -= r.amount
			accounts[r.to] += r.amount
			r.reply <- response{balance: accounts[r.from]}
		}
	}
}

func (l *Ledger) call(r request) response {
	r.reply = make(chan response)
	l.reqs <- r
	return <-r.reply
}

// Deposit adds amount to an account and returns its new balance.
func (l *Ledger) Deposit(to string, amount int) int {
	return l.call(request{kind: deposit, to: to, amount: amount}).balance
}

// Balance returns an account's balance.
func (l *Ledger) Balance(account string) int {
	return l.call(request{kind: balance, from: account}).balance
}

// Transfer moves amount between two accounts, if from has enough, and
// returns from's new balance.
func (l *Ledger) Transfer(from, to string, amount int) (int, error) {
	resp := l.call(request{kind: transfer, from: from, to: to, amount: amount})
	return resp.balance, resp.err
}

func (l *Ledger) Close() { close(l.reqs) }

func run() {
	l := NewLedger()
	defer l.Close()
	fmt.Println("alice has", l.Deposit("alice", 100))
	left, err := l.Transfer("alice", "bob", 30)
	fmt.Println("alice has", left, err)
	fmt.Println("bob has", l.Balance("bob"))
}

func main() {
	run()
}
