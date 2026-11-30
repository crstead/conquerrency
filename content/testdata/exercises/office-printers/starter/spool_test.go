package spool

import (
	"errors"
	"testing"
)

func TestOnePrinter(t *testing.T) {
	s := New()
	got := make(chan Job)
	go func() {
		for {
			j, ok := s.Next()
			if !ok {
				close(got)
				return
			}
			got <- j
		}
	}()
	s.Submit(Job{ID: 1, Owner: "maria", Doc: "q3-forecast.xlsx"})
	s.Submit(Job{ID: 2, Owner: "tomasz", Doc: "minutes.docx"})
	if j := <-got; j.ID != 1 {
		t.Errorf("first job = %d, want 1", j.ID)
	}
	if j := <-got; j.ID != 2 {
		t.Errorf("second job = %d, want 2", j.ID)
	}
	s.Close()
	if _, ok := <-got; ok {
		t.Error("printer got a job after the queue was empty and the spooler closed")
	}
	if err := s.Submit(Job{ID: 3}); !errors.Is(err, ErrClosed) {
		t.Errorf("Submit after Close = %v, want ErrClosed", err)
	}
}
