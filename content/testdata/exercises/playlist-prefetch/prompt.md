## The program
A music player downloads the next tracks of a playlist while the current one plays. The tracks take different times to download.

## Questions
1. In what order are the files printed? Would it change if the download times were different? Explain how `prefetch` keeps (or loses) the order.
2. The comment says at most `ahead` downloads run at once. What is the real maximum with `ahead = 2`? Account for each download running at that moment.
3. Change `prefetch` so that at most `ahead` downloads really run at once, still in playlist order and still downloading ahead.
