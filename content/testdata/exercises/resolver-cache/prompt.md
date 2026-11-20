A web crawler resolves the host of every URL it fetches through a shared `Resolver`, which caches answers from a slow upstream DNS server. Almost every call is for a host already cached, so it uses a `sync.RWMutex` to let those run side by side.

## Your task
Users report that resolving any host that isn't cached yet never returns. Fix `Resolve` so it meets the requirements below.

## Requirements
- `Resolve` never hangs, from any number of goroutines at once.
- A host that has been resolved is answered from the cache, without asking upstream again.
- **While upstream is slow to answer for one host, `Resolve` of hosts already cached still returns at once.**
- Upstream errors are returned and not cached: the next `Resolve` of that host asks upstream again. Two goroutines that miss on the same host at the same moment may both ask upstream.
