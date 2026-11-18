`remind` sends the three addresses one by one. The sender goroutine receives each one and prints it, so all three reminders go out.

Then `remind` stops sending and waits on `<-done`. But the sender goroutine is still in `for to := range queue`. A range over a channel doesn't end when the values run out: it ends only when the channel is closed, and nobody closes `queue`.

So the sender goroutine waits for a fourth address that never comes, and never reaches `done <- n`. `remind` waits for that count. Each is blocked waiting for the other, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the three reminder lines, and the count is never printed.

The fix is one line: `close(queue)` after the sending loop in `remind`. `remind` is the only goroutine that sends on `queue`, so it is the one that knows there is nothing more to send. The range then ends after `cy@example.com`, the goroutine sends 3 on `done`, and the program prints the three lines followed by `3 reminders sent`.

## Answer
It prints the three `reminder sent to ...` lines, then crashes with `fatal error: all goroutines are asleep - deadlock!`; `3 reminders sent` is never printed.

- Every address is received, so all three reminder lines are printed.
- The sender goroutine is then blocked in `for to := range queue`, which only ends when `queue` is closed, and nothing closes it; so it never sends on `done`.
- `remind` is blocked on `<-done` at the same time, so every goroutine is blocked.
- Fix: `close(queue)` after the `for` loop in `remind`; it then prints the three lines and `3 reminders sent`.

## Rubric
1. All three reminder lines are printed, then the program deadlocks (fatal "all goroutines are asleep") without printing the count.
2. The sender goroutine is stuck in `range queue`, which only ends when the channel is closed, and `remind` never closes it; `remind` itself is stuck on `<-done`.
3. Closing `queue` after the last send in `remind`, the only sender, fixes it; it then prints `3 reminders sent`.
