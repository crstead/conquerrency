package main

import (
	"testing"
	"testing/synctest"
)

// The office printer has room for 10 jobs, so both submits return at once.
func TestOfficeQueueHoldsJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPrinter(Config{Name: "office", Queue: 10})
		p.Submit("invoice.pdf")
		p.Submit("minutes.docx")
		if n := len(p.jobs); n != 2 {
			t.Fatalf("office queue holds %d jobs, want 2", n)
		}
	})
}

// The labels printer's channel is unbuffered and nothing is receiving when
// run submits to it, so run never returns.
func TestLabelsSubmitDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
