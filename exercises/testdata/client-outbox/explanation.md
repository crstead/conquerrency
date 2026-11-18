The starter's goroutine does one thing at a time: receive a message, then send it on. Once the buffer of 16 is full, the send waits for the client, and while it waits nothing receives from `in`, so the hub's next send waits too. A slow client stalls the hub.

The goroutine has to be ready to do either of two things, whichever can happen first: take a new message from the hub, or hand the oldest queued one to the client. That is a `select` with a receive case and a send case, and a slice as the queue.

The send case only makes sense while the queue has something in it. A send on a nil channel blocks forever, so a select never chooses a nil channel's case. Use a channel variable that is `out` when the queue is non-empty and nil when it is empty:

```go
var send chan<- string
var next string
if len(queue) > 0 {
	send = out
	next = queue[0]
}
select {
case m, ok := <-in:
	...
case send <- next:
	queue = queue[1:]
}
```

On entering a `select`, Go evaluates every case's channel and every send's value, whether or not that case is then chosen. So `case send <- queue[0]:` panics with an index out of range on an empty queue, even though `send` is nil. The value has to be worked out beforehand, guarded by the same check.

When `in` closes, set it to nil too: a closed channel is always ready, so its case would otherwise be chosen again and again. Loop `for in != nil || len(queue) > 0`, so the queue is still delivered after the hub has finished, and `out` is closed once both are done.

Tempting fixes that fail:

- A bigger buffer, say 1024. It only moves the limit; a client that falls further behind still stalls the hub.
- Sending each message from its own goroutine (with a `sync.WaitGroup` to close `out` afterwards). The hub never waits and nothing is lost, but the goroutines run in no particular order, so the client gets the messages shuffled.
- `case send <- queue[0]:` with a nil `send`. The case is off, but its value is still evaluated, and panics on the first pass.
- Two selects, each with `default`, one trying to send and one trying to receive. It delivers everything, but nothing ever blocks: with nothing to do, the loop goes straight round again and keeps a CPU core busy. Under the tests' fake clock it spins forever, because time only moves on once every goroutine is blocked.
- Remembering that `in` has closed with a flag instead of setting it to nil. While the client works through the rest of the queue, the closed `in` case stays ready, so the loop spins in the same way.

The queue has no limit, which is what the hub asked for, but a client that never reads makes it grow for ever. A real server would also set a limit and disconnect a client that reaches it.

## Rubric
1. The starter receives and sends in turn, so once its buffer is full it waits on the slow client and stops receiving, and the hub's sends wait too; a bigger buffer only moves the limit.
2. Use one `select` with a receive case on `in` and a send case for the oldest queued message, and turn the send case off when the queue is empty by using a nil channel, which is never chosen.
3. Every case's channel and value is evaluated on entering the `select`, so the value to send must be taken from the queue beforehand, only when it is non-empty; `send <- queue[0]` panics on an empty queue.
4. Set `in` to nil when it closes and loop while `in` is non-nil or the queue is non-empty; a flag or `default` cases leave the loop spinning, and a goroutine per message loses the order.
