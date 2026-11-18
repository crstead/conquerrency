A channel's capacity is how many sends can complete with no receiver. The labels config leaves out `Queue`, so it is 0, and `make(chan string, 0)` is the same as `make(chan string)`: an unbuffered channel, not an unlimited one.

The office printer has a buffer of 10. Both submits go straight into the buffer, `PrintAll` receives them, and it prints `office: invoice.pdf` and `office: minutes.docx`.

The labels printer's `Submit` sends on an unbuffered channel. That send completes only when another goroutine receives at the same moment.

The only receive is in `PrintAll`, which main would call next, in the same goroutine. Main is stuck in `Submit`, so it never gets there. There is no other goroutine, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`.

It happens on every run: there is only one goroutine, so the scheduler has nothing to choose between.

The fix is to give a printer without a `Queue` a buffer anyway. In `NewPrinter`, use a default when `c.Queue` is 0, for example `if q == 0 { q = 10 }`.

`PrintAll` relies on the buffer too: `len` of an unbuffered channel is always 0, so moving `Submit` into its own goroutine wouldn't help either: `PrintAll` would print nothing and return.

## Answer
It prints the two office jobs and then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- The office printer has a buffer of 10, so both submits complete at once and `PrintAll` prints `office: invoice.pdf` and `office: minutes.docx`.
- The labels config leaves `Queue` at 0, so its channel is unbuffered: `Submit` blocks until a receiver is ready, but the only receive is in `PrintAll`, which main can't reach while it is blocked in `Submit`.
- Fix: in `NewPrinter`, use a default capacity when `c.Queue` is 0, so a submit has room in the buffer.

## Rubric
1. The office printer prints both jobs: they fit in its buffer of 10, so neither send waits for a receiver.
2. A capacity of 0 makes an unbuffered channel, so the labels `Submit` blocks until a receiver is ready; the only receive is later in the same goroutine, so the program deadlocks (all goroutines asleep) on every run.
3. A working fix gives the channel a buffer when `Queue` is 0, such as a default capacity in `NewPrinter`.
