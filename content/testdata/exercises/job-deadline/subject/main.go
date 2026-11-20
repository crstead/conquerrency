package main

import (
	"fmt"
	"time"
)

// page tells the on-call engineer that a job overran. It calls the paging
// service, which takes a while to answer (here, 200ms).
func page(job string) {
	time.Sleep(200 * time.Millisecond)
}

// runJob runs one nightly job and reports how it went. A job that's still
// running at its deadline can't be cancelled, so runJob lets it finish, but
// it reports the job as timed out and pages the on-call engineer.
func runJob(name string, work func(), deadline time.Duration) string {
	status := "running"
	t := time.AfterFunc(deadline, func() {
		page(name)
		status = "timed out"
	})
	work()
	if t.Stop() {
		// Stopped before it fired: the job made its deadline.
		status = "done"
	}
	return status
}

func run() {
	backup := func() { time.Sleep(100 * time.Millisecond) }
	reindex := func() { time.Sleep(400 * time.Millisecond) }
	fmt.Println("backup:", runJob("backup", backup, 300*time.Millisecond))
	fmt.Println("reindex:", runJob("reindex", reindex, 300*time.Millisecond))
	time.Sleep(time.Second) // the scheduler stays up for the next night's jobs
}

func main() {
	run()
}
