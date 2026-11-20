A phone app backs up photos: `UploadAll` feeds the files to a few upload workers and collects the URLs of the uploaded ones, which the app then records as backed up. The user can tap Cancel at any time; an upload that has already started is allowed to finish.

## Your task
After a cancel, photos that were uploaded are missing from the result, so the app uploads them again next time, and goroutines are left behind. Fix `UploadAll` so it meets the requirements below.

## Requirements
- Every file is uploaded once, with at most `workers` uploads at a time; a failed upload is skipped and the rest carry on. With no cancel, `UploadAll` returns every URL and `nil`.
- **Once `ctx` is done, no new upload starts.** `UploadAll` waits for the uploads in progress, then returns every URL it got, including from uploads that finished after the cancel, with `ctx.Err()`.
- When `UploadAll` returns, nothing it started is left behind.
