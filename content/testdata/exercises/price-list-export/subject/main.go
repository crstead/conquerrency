package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Catalog holds a shop's prices, in cents. The storefront reads them from
// many goroutines; the pricing team's tools change them now and then.
type Catalog struct {
	mu     sync.RWMutex
	skus   []string
	prices map[string]int
}

func (c *Catalog) Price(sku string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.prices[sku]
}

func (c *Catalog) SetPrice(sku string, cents int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prices[sku] = cents
}

// Export writes the price list as CSV for a marketplace partner. It holds
// the read lock throughout, so the list is a consistent snapshot; other
// readers can still read prices meanwhile.
func (c *Catalog) Export(w io.Writer) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, sku := range c.skus {
		p := c.Price(sku)
		if _, err := fmt.Fprintf(w, "%s,%d.%02d\n", sku, p/100, p%100); err != nil {
			return err
		}
	}
	return nil
}

// upload stands in for the connection to the partner: every write takes
// 10ms to go through.
type upload struct{ w io.Writer }

func (u upload) Write(p []byte) (int, error) {
	time.Sleep(10 * time.Millisecond)
	return u.w.Write(p)
}

func run(out io.Writer) {
	c := &Catalog{
		skus:   []string{"mug", "teapot", "tea-towel", "coaster"},
		prices: map[string]int{"mug": 899, "teapot": 2450, "tea-towel": 600, "coaster": 250},
	}

	// Meanwhile, the pricing team puts mugs on sale.
	go func() {
		time.Sleep(15 * time.Millisecond)
		c.SetPrice("mug", 699)
	}()

	if err := c.Export(upload{out}); err != nil {
		fmt.Fprintln(out, "export failed:", err)
	}
	fmt.Fprintln(out, "export done; mug now costs", c.Price("mug"))
}

func main() {
	run(os.Stdout)
}
