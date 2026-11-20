## The program
An API gateway gives each client a quota of calls, kept by one owner goroutine. At shutdown, `Stop` is called while clients are still calling, and they're expected to get `ErrStopped`.

## Questions
1. What happens when you run it? Is it the same every time?
2. `Allow` selects on `quit`, so how can a caller still get stuck? Describe each way it can happen.
3. What is the smallest fix, and why does it work?
