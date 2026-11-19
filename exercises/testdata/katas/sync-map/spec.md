Write a `Pool` that hands out one shared `*Conn` per address, safe for concurrent use: `New(build)` returns an empty one, `Get(addr)` returns the connection for `addr`, building it with `build(addr)` the first time, and `Addrs()` lists the addresses it holds.

- Keep the connections in a `sync.Map` field (the zero `sync.Map` is ready to use). No mutex.
- `Get` looks the address up with `Load` first; on a hit it returns the stored connection without calling `build`.
- On a miss it builds a connection and offers it with `LoadOrStore`, returning whatever `LoadOrStore` gives back. When several goroutines miss on the same address at once, each may call `build`, but every one of them must get the same connection: the one stored first. The extra ones are thrown away.
- `Addrs` returns every address stored so far, sorted, using `Range`; with nothing stored it may return nil or an empty slice.
