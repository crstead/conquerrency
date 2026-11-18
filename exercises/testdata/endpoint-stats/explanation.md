Every map access in the starter happens with the mutex held, so the map itself is safe. The bug is in what the map holds: pointers.

Two handlers recording `/search` both look up the same `*Stats` under the lock, release it, and then update the same `Count`, `Total` and `Slowest` with nothing ordering their writes. That's a data race, and `s.Count++` is a load, an add and a store, so updates are lost under load.

`Snapshot` copies each `Stats` under the lock, but `Record` doesn't hold the lock when it writes, so the copy races with those writes too, and can catch a request half recorded.

The lock protects whatever is only reached while holding it. Once a pointer is handed out of the critical section, what it points to is shared state again, and every access to it needs the same lock.

So hold the lock for all of `Record`, from the lookup to the last field. Then no two Records update the same `Stats` at once, and `Snapshot`, which takes the same lock, sees each request either in all three fields or in none.

Tempting fixes that fail:

- A `sync.RWMutex`, updating the fields under the read lock because the map isn't written. Read locks don't exclude each other, so two Records for the same endpoint still update the same `Stats` at once: the same data race.
- Storing `Stats` by value, reading it under the lock, updating the copy, and storing it back under the lock. There's no data race any more, but the read and the store are separate critical sections: two Records read the same value and the second store overwrites the first. On one CPU this rarely shows; on several, thousands of requests go missing.
- Making each field atomic (an `Add` for `Count` and `Total`, a compare-and-swap loop for `Slowest`). No race and no lost update, but each field is updated on its own, so a `Snapshot` taken between them sees `Count` and `Total` disagree. Each field is right; the three together aren't from one moment.

A single mutex makes every `Record` wait for every other, even for different endpoints. A mutex in each `Stats`, held by `Record` and `Snapshot` while they touch that endpoint, lets different endpoints proceed in parallel and still keeps each endpoint's fields consistent.

## Rubric
1. The mutex guards the map lookup, but `Record` updates the `Stats` through the pointer after unlocking, so concurrent Records for one endpoint race on its fields and lose updates; `Snapshot`'s copy races with them too.
2. Hold the lock for the whole of `Record`, lookup and update, so it's the same lock `Snapshot` takes (or give each `Stats` its own mutex used by both).
3. A read lock around the update doesn't exclude other readers, and reading a copy then storing it back in a second critical section loses updates; both fail under load.
4. Separate atomic fields avoid the race and lost updates, but a `Snapshot` can see a request in one field and not another; the fields must change together under one lock.
