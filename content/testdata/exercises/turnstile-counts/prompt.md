## The program
A stadium counts visitors at its turnstiles, and a stats reporter collects the counts while the gates are open. It's meant to print `visitors counted: 400000 of 400000`.

Run it a few times.

## Questions
1. What does it print on a multi-core machine? Is it the same every time? What does `go run -race` report?
2. `Scan` uses `sync/atomic`. What is wrong with `TakeCount`? There are two separate problems.
3. Would `n := atomic.LoadInt64(&g.entries)` followed by `atomic.StoreInt64(&g.entries, 0)` fix it? What is the right fix, and how could the type of `entries` have prevented this?
