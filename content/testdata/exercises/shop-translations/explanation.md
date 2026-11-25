`catalogs` is a `map[string]Catalog`, a map of struct *values*. `cat, ok := catalogs[lang]` copies the struct out of the map into a local variable: its `lang`, its `strs` map header and its `sync.Once`. `cat.Text(key)` then calls the pointer method on the address of that local copy. Its `Once` is a copy of one that has never run, so `Do` runs the load, and the result goes into the copy, which is thrown away when `render` returns. The entry in the map never changes.

So every `render` calls the translation service: 200 views × 2 strings, plus the 2 renders at the end, is 402 calls. The strings themselves are right, because every load returns them. It prints:

```
Warenkorb Checkout
translation service calls: 402
```

The race detector reports nothing. Every goroutine reads the map (concurrent reads of a map are fine) and then works only on its own local copy, so no memory is written by one goroutine and accessed by another. The program is correct, only slow and expensive, and that's why this mistake survives testing.

A `sync.Once`, like a `sync.Mutex`, must not be copied: its state is in the struct, so a copy has its own independent state. `go vet`'s copylocks check catches this one ("assignment copies lock value to cat: … contains sync.Once contains sync.noCopy"). Note that `go test` doesn't run that check, only `go vet` does. Writing `catalogs[lang].Text(key)` directly wouldn't even compile, because a map element isn't addressable, and that's the language hinting at the same problem.

The smallest fix is a map of pointers, `map[string]*Catalog` with `"en": {lang: "en"}` entries (or `&Catalog{…}`). `render` then copies only the pointer, and every call for a language shares that language's one `Catalog` and its `Once`. The service is called 3 times, once per catalog; `es` falls back to the English one. That is also race-free: concurrent callers wait inside `Do`, and the write to `strs` is visible to all of them after it returns.

## Answer
It prints `Warenkorb Checkout` and then `translation service calls: 402`.

- `cat, ok := catalogs[lang]` copies the `Catalog` value, including its `sync.Once`, out of the map; `Text` runs on the copy, whose `Once` has never run, so every render loads, and the loaded strings are dropped with the copy.
- No data race is reported: each goroutine only reads the map and then works on its own copy, so nothing is shared.
- A `sync.Once` must not be copied (`go vet`'s copylocks check flags it). Fix: `map[string]*Catalog`, so every render of a language uses the same `Catalog` and `Once`; the service is then called 3 times.

## Rubric
1. It prints `Warenkorb Checkout` and `translation service calls: 402`: every render calls the service, though the strings are right.
2. `catalogs[lang]` copies the struct, `Once` included, so each `Text` call runs on a fresh copy whose `Once` has never run, and the result is lost with the copy; there is no data race because nothing is shared.
3. Fix: store pointers (`map[string]*Catalog`) so all callers share one `Catalog` and its `Once`, giving one load per language (3 calls); a `Once` must never be copied, which `go vet` flags.
