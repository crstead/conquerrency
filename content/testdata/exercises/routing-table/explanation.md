It prints:

```
request 1: fra-1 via v1
update waiting
request 2: fra-1 via v1
request 3: fra-1 via v1
request 4: fra-1 via v1
request 5: fra-1 via v1
table updated to v2
after the update: ams-2 via v2
```

`Lock` waits until no one is writing and `readers` is 0. `RLock` waits only while someone is writing; it doesn't look at `writersWaiting`. So while the update waits, a new request still gets the read lock straight away, and `readers` goes from 1 to 2. Request 1 then finishes, and `readers` drops back to 1, not 0, so `RUnlock` doesn't even wake the writer. Each request arrives before the one before it has finished, so `readers` never reaches 0 until the last one is done. Only then does the update go in, after every request has routed with the old table.

In production, with requests overlapping all day, there may be no moment with no request in flight, and the update waits for as long as the traffic keeps up: hours, or until traffic drops at night. Each reader is fine, the lock is never misused and nothing is blocked for good; the writer just never finds a gap. This is writer starvation, and a lock that lets readers in whenever no one is writing (reader preference) has it built in. It shows up as config changes, failovers or key rotations that "take ages to apply" under load. The more traffic, the longer the wait, which is the worst time for a failover to wait.

`sync.RWMutex` is designed against this. Once a goroutine has called `Lock`, new `RLock` calls block until the writer has had its turn. The update waits only for the requests already in flight; requests that arrive meanwhile wait behind it and then route with the new table.

The same fix works here: make readers wait while a writer is waiting, not only while one is writing:

```go
for l.writing || l.writersWaiting > 0 {
	l.cond.Wait()
}
```

Now a request that arrives during the wait waits, request 1 finishes, `readers` reaches 0 and the update goes in. `Unlock`'s `Broadcast` then lets the waiting requests in. The risk is the mirror image: writer preference can starve readers. If writes come often enough that one is always waiting, no new request gets the read lock at all. For a routing table, where updates are rare, that's acceptable; in general, a lock that alternates (readers that waited during a write go before the next writer) avoids both. The simplest answer is to use `sync.RWMutex` and not write your own.

## Answer
It prints request 1, `update waiting`, requests 2 to 5 all with `fra-1 via v1`, then `table updated to v2` and `after the update: ams-2 via v2`.

- `RLock` only waits while someone is writing, not while a writer is waiting, so each new request gets the read lock at once. Because each arrives before the one before finishes, `readers` never drops to 0, and `Lock` (which waits for 0 readers) gets in only after the last request.
- With requests overlapping all day, updates wait for as long as traffic continues, perhaps for ever: writer starvation, built into a lock that prefers readers.
- With `sync.RWMutex`, a pending `Lock` makes new `RLock` calls wait, so the update waits only for the requests already in flight, then goes in, and later requests see the new table.
- Fix: in `RLock`, wait while `l.writing || l.writersWaiting > 0`. Its own risk: if writes come often enough that one is always waiting, readers starve instead.

## Rubric
1. Requests 2 to 5 route with v1 and the update is applied only after the last request: `RLock` only waits while a write is in progress, so new readers keep getting in while the writer waits, and with overlapping requests `readers` never reaches 0.
2. Under steady overlapping traffic, the writer waits for as long as the traffic lasts, possibly for ever: writer starvation, though nothing is blocked for good.
3. `sync.RWMutex` blocks new `RLock` calls once a writer is waiting, so a writer waits only for the readers already holding the lock.
4. The fix makes `RLock` also wait while a writer is waiting (`writersWaiting > 0`); its risk is starving readers when writes are frequent enough that one is always waiting.
