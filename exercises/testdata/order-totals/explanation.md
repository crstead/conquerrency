A receive from a closed channel never blocks: once any buffered values are drained, it returns the element type's zero value immediately, every time. `total` relies on that, treating `0` as "closed".

Monday: `total` receives 2 and 5, then `stream` closes the channel and the next receive returns `0` at once, so `total` returns 7. That works, but only because no real quantity is 0.

Tuesday: the cancelled order is a real `0`. `total` receives 3, then that `0`, and returns 3: the 4 is never counted.

Worse, `stream`'s goroutine is now blocked forever on `ch <- 4`, because nobody will ever receive from that channel again, so it never reaches `close(ch)`. That goroutine is leaked: in a long-running program it (and the channel) would never be freed.

`main` exits straight after printing, so the leak isn't visible here.

The program prints `7 3`.

A plain receive can't tell "received a 0" from "closed". Either use the two-value form, `q, ok := <-qtys` and stop when `!ok`, or simply `for q := range qtys { sum += q }`, which ends exactly when the channel is closed and drained. Both make the program print `7 7` and let every `stream` goroutine finish.

## Answer
It prints `7 3`.

- A receive from a closed channel returns the zero value immediately, so on Monday, after 2 and 5, the close makes `<-qtys` return 0 and `total` returns 7.
- On Tuesday the cancelled order is a real 0: `total` returns 3 as soon as it receives it, never receiving the 4.
- Beyond the wrong total, Tuesday's `stream` goroutine is left blocked forever on `ch <- 4` (no one will ever receive it), so it never closes the channel and leaks.
- Fix: `for q := range qtys { sum += q }` (or `q, ok := <-qtys` and stop when `!ok`); the program then prints `7 7` and nothing is left running.

## Rubric
1. It prints `7 3`.
2. A receive from a closed channel returns the zero value immediately, so Monday's `total` ends on the 0 produced by the close; Tuesday's ends early on the real 0 from the cancelled order and never counts the 4.
3. Tuesday's `stream` goroutine is blocked forever sending 4 on an unbuffered channel no one receives from again, so it never reaches `close` and is leaked.
4. Use `for q := range qtys` (or `q, ok := <-qtys` and stop on `!ok`) so only the close ends the loop; then it prints `7 7` and every goroutine finishes.
