A photo-sharing app uploads a whole album to storage after an event. `UploadAll` uploads its photos in parallel, a few at a time; an album with a missing photo is no use to anyone.

## Your task
When one photo fails to upload, `UploadAll` still waits for every other photo to finish uploading before it reports the error. Fix it so it meets the requirements below.

## Requirements
- At most 4 uploads run at once, and while photos are waiting, 4 are running.
- If every upload succeeds, `UploadAll` returns `nil`.
- **As soon as one upload fails, the uploads still running and those not yet started are called off**, and `UploadAll` returns the failed upload's error, not the error of an upload that was called off.
- `UploadAll` returns only once every upload it started has returned.
- If the caller's `ctx` is done first, the uploads are called off and `UploadAll` returns `ctx.Err()`.
