A video site converts newly arrived clips for streaming: `TranscodeAll` feeds the files to a few transcode workers and collects the URLs of the transcoded ones, which the site then publishes. An editor can press Cancel at any time; a transcode that has already started is allowed to finish.

## Your task
After a cancel, clips that were transcoded are missing from the result, so the site transcodes them again next time, and goroutines are left behind. Fix `TranscodeAll` so it meets the requirements below.

## Requirements
- Every file is transcoded once, with at most `workers` transcodes at a time; a failed transcode is skipped and the rest carry on. With no cancel, `TranscodeAll` returns every URL and `nil`.
- **Once `ctx` is done, no new transcode starts.** `TranscodeAll` waits for the transcodes in progress, then returns every URL it got, including from transcodes that finished after the cancel, with `ctx.Err()`.
- When `TranscodeAll` returns, nothing it started is left behind.
