## What it should do
A storage bucket holds files in nested folders, and listing a folder with `list` is slow. `Walk` finds every file under `root` and streams their paths on one channel.

- `Walk` returns its channel at once. `limit` is at least 1.
- Every folder in the tree is listed exactly once, and folders are listed at the same time as each other.
- **Never more than `limit` listings run at once**, and whenever more folders are waiting to be listed, `limit` listings are running.
- The path of each file is sent as soon as its folder has been listed.
- The channel is closed once the whole tree has been walked, and not before, so the caller can `range` over it and gets every file. Folders may hold only subfolders, any number of levels deep; an empty bucket gives a closed, empty channel.
- It works for any tree and any `limit`, including a `limit` of 1.

## What goes wrong
With files only in the top folder `Walk` works, but files in subfolders go missing.

## Your task
Fix `Walk` so it does everything its comment promises, for any tree and any `limit` of at least 1.
