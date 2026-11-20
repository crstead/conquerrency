A log shipper uploads large log files in chunks, and the storage service only accepts a file's chunks in order. `Compress` compresses several chunks at once ahead of the uploader, but keeps only a few in memory, and the uploader cancels the whole upload as soon as the service rejects a chunk.

## Your task
There is a bug in `Compress`. Fix it so it meets the requirements below.

## Requirements
- `Compress` returns its channel at once. `ahead` is at least 1.
- The compressed chunks are sent in their original order, **each as soon as it and every chunk before it are compressed**.
- **At most `ahead` chunks are in hand at once**: a chunk counts from the moment its compression starts until the caller has received it. While chunks are waiting and fewer than `ahead` are in hand, the next one is started.
- The channel is closed after the last chunk.
- **When `ctx` is done, the channel is closed straight away**, without waiting for compressions still running (they're given `ctx`, but may take a while to notice) and whether or not the caller is still receiving.
- Once every `compress` call has returned, nothing `Compress` started is left running.
