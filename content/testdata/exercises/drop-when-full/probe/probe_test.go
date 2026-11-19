package main

import (
	"slices"
	"syscall"
	"testing"
	"time"
)

// The program's own run: the buffer of 3 keeps the first three lines.
func TestRun(t *testing.T) {
	first, second := run()
	if !slices.Equal(first, []string{"start", "load", "parse"}) || !slices.Equal(second, []string{"exit"}) {
		t.Fatalf("run() = %q %q, want [start load parse] [exit]", first, second)
	}
}

// With an unbuffered channel no receiver is ever waiting when Log sends, so
// every line takes the default case and is lost.
func TestUnbufferedLosesEverything(t *testing.T) {
	l := &Logger{lines: make(chan string)}
	for _, s := range []string{"start", "load", "parse", "save", "stop"} {
		l.Log(s)
	}
	first := l.Flush()
	l.Log("exit")
	if second := l.Flush(); first != nil || second != nil {
		t.Fatalf("unbuffered: Flushes returned %q %q, want nothing", first, second)
	}
}

func cpuTime(t *testing.T) time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		t.Fatal(err)
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// While Next waits, it keeps the CPU busy: the default case makes every
// select return at once, so the loop goes round as fast as it can.
func TestNextBusyWaits(t *testing.T) {
	l := NewLogger()
	got := make(chan string)
	cpu0 := cpuTime(t)
	go func() { got <- l.Next() }()
	time.Sleep(200 * time.Millisecond)
	used := cpuTime(t) - cpu0
	l.Log("hello")
	if s := <-got; s != "hello" {
		t.Fatalf("Next() = %q, want hello", s)
	}
	if used < 60*time.Millisecond {
		t.Fatalf("waiting 200ms in Next used only %v of CPU; expected it to spin", used)
	}
	t.Logf("waiting 200ms in Next used %v of CPU", used)
}
