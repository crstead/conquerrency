// Package billing chases unpaid invoices.
package billing

import (
	"sync"
	"time"
)

// ReminderAfter is how long after a failed charge the customer is
// reminded, if the invoice is still unpaid.
const ReminderAfter = 72 * time.Hour

// Reminders sends payment reminders for failed charges.
type Reminders interface {
	// ChargeFailed schedules a reminder for invoice, ReminderAfter from
	// now. If one is already scheduled, it is left as it is.
	ChargeFailed(invoice string)
	// Paid cancels invoice's reminder, if it hasn't been sent.
	Paid(invoice string)
	// Stop cancels every reminder not yet sent.
	Stop()
}

// Dunning is the Reminders the billing service uses: it emails each
// reminder with email.
type Dunning struct {
	email func(invoice string)

	mu      sync.Mutex
	pending map[string]*time.Timer
	stopped bool
}

func NewDunning(email func(invoice string)) *Dunning {
	return &Dunning{email: email, pending: map[string]*time.Timer{}}
}

func (d *Dunning) ChargeFailed(invoice string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopped || d.pending[invoice] != nil {
		return
	}
	var t *time.Timer
	t = time.AfterFunc(ReminderAfter, func() {
		d.mu.Lock()
		if d.pending[invoice] != t {
			d.mu.Unlock()
			return // paid or stopped just as it fired
		}
		delete(d.pending, invoice)
		d.mu.Unlock()
		d.email(invoice)
	})
	d.pending[invoice] = t
}

func (d *Dunning) Paid(invoice string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if t := d.pending[invoice]; t != nil {
		t.Stop()
		delete(d.pending, invoice)
	}
}

func (d *Dunning) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stopped = true
	for invoice, t := range d.pending {
		t.Stop()
		delete(d.pending, invoice)
	}
}
