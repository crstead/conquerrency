Write `Line(fields)`: it formats `fields` as one line, joined with `", "` and ending in `"\n"` (so `Line([]string{"a", "b"})` is `"a, b\n"` and `Line(nil)` is `"\n"`), building it in a `*bytes.Buffer` taken from a `sync.Pool` and given back afterwards. It is called from many goroutines at once.

- Use the package-level `bufPool` declared in the starter, and give it a `New` that returns a new, empty `*bytes.Buffer`. Keep the name: it's how the pool is found.
- Take a buffer with `Get`, and `Reset` it before writing: a buffer from the pool may still hold an earlier caller's bytes.
- Hand the buffer back with `Put` when you're done with it, on every call, so later calls reuse it rather than allocating.
- The returned slice belongs to the caller: copy the bytes out before `Put`. Once the buffer is back in the pool another call may overwrite it, so returning `buf.Bytes()` itself is wrong.
