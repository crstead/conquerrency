Both `jobs` and `results` are unbuffered, so every send waits for a receiver. The trouble is that `renderAll` is the only goroutine that sends jobs *and* the only one that receives results, and it does the two one after the other: first all the sends, then all the receives.

Each of the three workers receives one invoice, renders it and then blocks on `results <- ...`: nobody receives results until every job has been sent. `renderAll` then tries to send the fourth invoice, but every worker is stuck on its result send, so nobody receives the job. The closer is waiting in `wg.Wait` for workers that can't return.

Nothing can make progress, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` and nothing is printed. It happens on every run: whichever worker takes which invoice, three invoices fill the three workers and the fourth has nowhere to go.

With 3 invoices or fewer, every send to `jobs` finds a worker waiting to receive, because each invoice can go to a different, still idle worker. `renderAll` gets past the loop, closes `jobs` and starts receiving, which unblocks the workers' result sends. The pool only worked because there were at least as many workers as jobs, which is exactly when a pool doesn't matter.

The jobs must be fed while the results are being received, so the feeding goes in a goroutine of its own:

```go
go func() {
	for _, inv := range invoices {
		jobs <- inv
	}
	close(jobs)
}()
```

Now `renderAll` goes straight to ranging over `results`; each worker's result send meets that receive, so the worker can take the next job. When the feeder has sent the last invoice it closes `jobs`, the workers' ranges end, `wg.Wait` returns, `results` is closed and the range in `renderAll` ends. The program prints `rendered 5 invoices`.

Buffering `results` with `len(invoices)` also avoids the deadlock, but it ties the buffer to the number of jobs, and no result can be used until every job has been handed out.

## Answer
It deadlocks: the program crashes with `fatal error: all goroutines are asleep - deadlock!` and prints nothing.

- Each of the 3 workers has rendered one invoice and is blocked sending its file name on the unbuffered `results`, because nobody receives results until all jobs are sent.
- `renderAll` is blocked sending the fourth invoice on `jobs`: every worker is stuck on its result send, so none receives it.
- The closer is blocked in `wg.Wait`, because no worker can return.
- With 3 invoices or fewer each job goes to an idle worker, so `renderAll` finishes sending, closes `jobs` and starts receiving.
- Fix: send the jobs (and `close(jobs)`) from a separate goroutine so `renderAll` receives results while jobs are still being fed; it then prints `rendered 5 invoices`.

## Rubric
1. It deadlocks (the runtime reports all goroutines asleep) and prints nothing, on every run.
2. The three workers are each blocked sending a result on the unbuffered `results`, and `renderAll` is blocked sending the fourth invoice on `jobs`, because the same goroutine feeds jobs and only later receives results.
3. With 3 or fewer invoices every job finds an idle worker, so `renderAll` reaches the receive loop: the pool only works while there are at least as many workers as jobs.
4. Fix: feed `jobs` (and close it) from its own goroutine so results are received while jobs are being sent; it then prints `rendered 5 invoices`.
