Write a `Client` that sets up two things lazily, on first use, and is safe for concurrent use: `New(dial, loadConfig)` returns one, `Conn()` returns the connection made by `dial()`, and `Config()` returns the settings made by `loadConfig()`.

- `Conn` uses a `sync.Once` field and its `Do` method, storing the result in a field next to it.
- `Config` uses `sync.OnceValue`: wrap `loadConfig` once, in `New`, and keep the function it returns. No `sync.Mutex`.
- `New` calls neither `dial` nor `loadConfig`. Each is called at most once per `Client`, on the first call of `Conn` or `Config`, however many goroutines call at once; every caller, including those that arrive while the first call is still running, waits for it and gets the same result.
- Two `Client`s are independent: each dials and loads for itself.
