A map value is a reference to the map's data, so `reply <- scores` doesn't send the scores, it sends access to them. After `Standings` returns, the caller holds the very map the owner goroutine keeps writing to. The screen ranges over it while the next `Add` is being applied, which is a data race on the map. Without the race detector it can also crash the program outright with `fatal error: concurrent map iteration and map write`.

The state stopped being confined to the owner the moment a reference to it left the owner. The pattern guarantees safety only for what stays inside. Anything sent out must be a value nobody else will write: a copy, or something immutable.

The fix is to copy in the owner, before sending: `reply <- maps.Clone(scores)`. The copy is made while nothing else can touch `scores`, and the original never leaves `run`. The caller gets a snapshot of one moment. It's free to keep it or change it, and later points don't affect it.

The same applies to slices, pointers to structs and anything else that shares memory. Sending a pointer to the owner's state, or a slice of its internal buffer, breaks the confinement just the same.

Tempting fixes that fail:

- Cloning in `Standings`, after receiving the map: the copy is now taken in the caller's goroutine, reading the owner's map while the owner may be writing it. The race is just moved into `maps.Clone`.
- A mutex around the map would make the race detector quiet, but it defeats the point of the owner goroutine, and the requirements rule it out.

## Rubric
1. `reply <- scores` sends a reference to the owner's map, so the caller reads (ranges over) the map while the owner goroutine writes it: a data race, even though only the owner writes.
2. Copy inside the owner goroutine before sending (`reply <- maps.Clone(scores)`), so only the copy leaves and the owner's state stays confined; the caller then owns a snapshot.
3. Copying in the caller after receiving still races, because the copy reads the owner's map from another goroutine.
