package main

import (
	"fmt"
	"strings"
	"sync"
)

// invoice is one customer's invoice for the month.
type invoice struct {
	customer string
	cents    int
}

// render turns an invoice into a PDF and returns its file name.
func render(inv invoice) string {
	return fmt.Sprintf("%s-%d.pdf", strings.ToLower(inv.customer), inv.cents)
}

// renderAll renders every invoice with a pool of 3 workers and returns the
// file names, in any order.
func renderAll(invoices []invoice) []string {
	jobs := make(chan invoice)
	results := make(chan string)

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for inv := range jobs {
				results <- render(inv)
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for _, inv := range invoices {
		jobs <- inv
	}
	close(jobs)

	var files []string
	for f := range results {
		files = append(files, f)
	}
	return files
}

func run() int {
	invoices := []invoice{
		{"Acme", 129900},
		{"Bolt", 4500},
		{"Corner", 23000},
		{"Delta", 870},
		{"Echo", 61200},
	}
	return len(renderAll(invoices))
}

func main() {
	fmt.Printf("rendered %d invoices\n", run())
}
