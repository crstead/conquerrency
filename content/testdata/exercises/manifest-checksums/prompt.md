A release tool writes a manifest listing every file of the release next to its checksum. `Checksums` computes the checksums with a few workers, since hashing large files is slow, and the manifest writer pairs `files[i]` with the i-th checksum it returns.

## Your task
Users report that the manifest pairs files with the wrong checksums whenever some files are bigger than others. Fix `Checksums` so it meets the requirements below.

## Requirements
- `Checksums` returns one checksum per file, **with `sums[i]` the checksum of `files[i]`**. The same file may be listed more than once.
- It calls `sum` once per entry in `files`, using at most `workers` goroutines for it: never more than `workers` checksums run at once, and while files are waiting, `workers` are running. `workers` is at least 1.
- With no files it returns an empty slice at once.
- It returns once every checksum is done, leaving nothing running.
