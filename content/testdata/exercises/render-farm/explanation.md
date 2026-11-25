`Budget` never hands out too much and never loses a wakeup, so it looks right. The bug is that a big job can wait for ever. `Acquire` lets in whoever has enough free memory at the moment it checks, and a final frame needs all 4 GB free at once. While previews keep starting and finishing at different moments, that moment never comes:

- 0.6ms: three previews hold 3 GB; the final frame asks for 4, finds 1 free and waits.
- 0.75ms: the fourth preview asks for 1 GB, finds it free and takes it.
- 1ms: the first preview releases its gigabyte. `Broadcast` wakes the final frame, but the preview's goroutine asks for its next gigabyte straight away and gets it, or the final frame checks first and finds 1 GB free, which isn't enough. Either way it waits again.
- and so on at every release: at most 1 GB is ever free.

Nothing is blocked for good, and every wakeup is right; the big job is just never the one that fits. That is starvation. It lasts as long as the previews keep coming, which on a busy farm is all day. The bigger the job, the worse its chances, so the most important frames wait longest.

The fix is to stop later jobs overtaking one that is waiting: serve jobs in the order they ask. Here each `Acquire` takes a ticket, and only the job whose ticket is being served may take memory, once enough is free. A preview that asks while the final frame waits gets a later ticket, so it waits too, even when its gigabyte is free. As the three running previews finish, memory builds up until the final frame has its 4 GB, at 1.5ms. After a job takes its memory, `Broadcast` again so the next in line can go too if it fits; one release can let several jobs through. This is what `golang.org/x/sync/semaphore.Weighted` does: its waiters are a FIFO queue, and a small request doesn't jump a big one at the front.

The cost is head-of-line blocking: memory that a preview could use sits idle while the final frame waits for the rest. That is the price of the guarantee. Without it, how long a big job waits has no bound at all.

Tempting fixes that fail:

- `Signal` instead of `Broadcast`. It wakes one waiter, which may be the wrong one, and the big job is still overtaken. A release that could let two jobs go ahead lets only one.
- Serving waiters in order, but letting a job that fits right now take memory without waiting its turn. The previews always fit as soon as a gigabyte is free, so they still go ahead of the final frame for ever.
- Polling in a loop with a short sleep instead of a `sync.Cond`. It wastes CPU and changes nothing about who gets the memory first.

## Rubric
1. A big job waits for its whole amount to be free at once; while small jobs keep starting and finishing at different moments, each release frees only a little and the next small job takes it, so the big job is woken again and again but never fits: it starves, though nothing is blocked for good.
2. The fix is to serve jobs in the order they ask (a FIFO queue or tickets): a job that asks while another is waiting waits behind it even when its own amount is free, so memory builds up until the job at the front fits; after granting, wake the next in line, since one release can let several through.
3. Letting a job that fits right now skip the queue, waking one waiter with `Signal`, or polling instead of waiting on the `Cond` all still let small jobs overtake the big one; the price of the order is head-of-line blocking, with some memory idle while the front job waits.
