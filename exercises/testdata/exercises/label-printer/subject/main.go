package main

import "fmt"

// Config describes one printer. Queue is how many jobs can wait for it.
type Config struct {
	Name  string
	Queue int
}

// Printer holds submitted jobs until PrintAll prints them.
type Printer struct {
	name string
	jobs chan string
}

func NewPrinter(c Config) *Printer {
	return &Printer{name: c.Name, jobs: make(chan string, c.Queue)}
}

// Submit adds a job to the printer's queue.
func (p *Printer) Submit(doc string) {
	p.jobs <- doc
}

// PrintAll prints every job waiting in the queue.
func (p *Printer) PrintAll() {
	for len(p.jobs) > 0 {
		fmt.Println(p.name+":", <-p.jobs)
	}
}

func run() {
	office := NewPrinter(Config{Name: "office", Queue: 10})
	office.Submit("invoice.pdf")
	office.Submit("minutes.docx")
	office.PrintAll()

	labels := NewPrinter(Config{Name: "labels"})
	labels.Submit("parcel-0412.zpl")
	labels.PrintAll()
}

func main() {
	run()
}
