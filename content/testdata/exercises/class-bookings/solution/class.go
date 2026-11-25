package bookings

import (
	"errors"
	"sync/atomic"
)

var ErrFull = errors.New("bookings: class is full")

// A Class is one session of a cooking class, with a fixed number of
// places.
type Class struct {
	places int64
	charge func(customer string) error // takes the fee from the customer's card; slow

	booked atomic.Int64
}

func NewClass(places int64, charge func(customer string) error) *Class {
	return &Class{places: places, charge: charge}
}

// Book charges the customer and gives them a place, or returns ErrFull if
// there are none left, or the charge's error if it fails.
func (c *Class) Book(customer string) error {
	// Claim a place first: check and take it in one step, so two callers
	// can't both take the last place. If another booking changed the count
	// since we read it, read it again.
	for {
		n := c.booked.Load()
		if n >= c.places {
			return ErrFull
		}
		if c.booked.CompareAndSwap(n, n+1) {
			break
		}
	}
	if err := c.charge(customer); err != nil {
		c.booked.Add(-1) // give the place back
		return err
	}
	return nil
}

// Cancel gives a booked place back. (The refund is handled elsewhere.)
func (c *Class) Cancel() {
	c.booked.Add(-1)
}

// Booked returns how many places are taken.
func (c *Class) Booked() int64 {
	return c.booked.Load()
}
