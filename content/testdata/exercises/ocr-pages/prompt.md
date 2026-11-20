A document viewer shows scanned documents as text. `Read` runs text recognition on the pages, a few at a time, and the viewer displays each page's text as it arrives, so the reader can start on page 1 while later pages are still being read.

## Your task
Users report that the viewer stays blank until the whole document has been read, even when page 1 is quick. Fix `Read` so it meets the requirements below.

## Requirements
- `Read` returns its channel at once. `workers` is at least 1.
- Every page is read exactly once, **never more than `workers` at once**. Pages are started in page order, each as soon as fewer than `workers` are being read, so one slow page doesn't stop the others being read.
- The texts are sent in page order, and **each text is sent as soon as its page and every page before it have been read**.
- The channel is closed after the last text; with no pages it is simply closed and empty.
- The caller always receives every text; once it has, nothing `Read` started is left running.
