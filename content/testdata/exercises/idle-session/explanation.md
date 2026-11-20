The first two messages arrive while the timer is running. `t.Stop()` stops it and returns true, nothing is drained, and `Reset` starts a new 100ms. It prints `alice: hello` and `alice: my order hasn't arrived`.

Then alice is quiet for 300ms. After 100ms the timer fires, the `<-t.C` case receives its value, and it prints `alice is idle`. The timer is now spent, and nothing restarts it until the next message.

At 350ms `it's 4417` arrives and is printed. `t.Stop()` returns false, because the timer has already fired. So the code drains: `<-t.C`. But the only value that timer ever sent was received by the idle case 250ms ago. It is stopped and will never send again, so `watch` waits on `t.C` for ever.

Main has meanwhile closed `msgs`, which `watch` will never see, and waits on `<-done`, which `watch` would close on return. Both goroutines are blocked and nothing can wake either, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the fourth line. It happens on every run: the 250ms gaps leave no room for the timing to come out differently.

If alice never went quiet for `idle`, it would not hang. Every message would find the timer still running, `Stop` would return true, and the drain would never run.

That includes a message arriving at the very moment the timer fires. Since Go 1.23 a timer's channel is unbuffered: the timer counts as fired only once its value has been received, and `Stop` on a timer whose value nobody has received yet returns true and discards it. Before Go 1.23 the channel had a buffer of 1, so a fired timer's value could sit in it unseen, which is what the drain was for. Even then, the drain was only correct if the program had not already received from `t.C`, and that's exactly what the idle case does.

From Go 1.23 the whole dance is unnecessary. `Reset` (like `Stop`) guarantees that no value from before the call is received afterwards, whatever state the timer was in. So the message case only needs:

```go
fmt.Println(name+":", m)
t.Reset(idle)
```

It works after the timer has fired and been received (it simply re-arms it, so alice can go idle again), while it's running, and at the moment it fires. The program then prints `alice left` as its fifth line and exits normally.

Code that has to build with an older Go would instead track whether the idle case has already received (a `fired` flag), and drain only if it hasn't.

## Answer
It prints `alice: hello`, `alice: my order hasn't arrived`, `alice is idle` and `alice: it's 4417`, and then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- The idle case received the timer's only value. On the next message `t.Stop()` returns false because the timer has fired, so `<-t.C` waits for a value that will never come: `watch` is blocked there, and main is blocked on `<-done`.
- If alice never went quiet for `idle`, every `Stop` would find the timer running and return true, and nothing would be drained, so it wouldn't hang (even when a message coincides with the timer firing, since an unreceived value counts as not fired from Go 1.23).
- Not needed: since Go 1.23 `Reset` guarantees no stale value is received afterwards, so the message case is just `t.Reset(idle)`. It then prints `alice left` and exits.

## Rubric
1. It prints the first four lines (including `alice is idle`) and then deadlocks, every run: the idle case has already received the timer's value, so after the fourth message `Stop` returns false and `<-t.C` waits for ever, while main waits on `<-done`.
2. Without a quiet spell it wouldn't hang: `Stop` returns true on a running timer and nothing is drained; the drain only blocks when the value has already been received.
3. Since Go 1.23, timer channels are unbuffered and `Reset`/`Stop` guarantee no stale value is received afterwards, so the stop-and-drain is unnecessary and the fix is simply `t.Reset(idle)`.
