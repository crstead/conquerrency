## What it should do
A storage bucket holds files in nested folders, and listing a folder is slow. `Walk` lists every folder at the same time as the others, but **never more than `limit` listings at once**, and sends the path of every file on one channel **as soon as its folder has been listed**. The channel is closed once the whole tree has been walked, so callers can `range` over it.

## What goes wrong
With files only in the top folder `Walk` works, but files in subfolders go missing.

## Your task
Fix `Walk` so it does everything its comment promises, for any tree and any `limit` of at least 1.
