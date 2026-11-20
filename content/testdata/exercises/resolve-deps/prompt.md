## The program
A package manager finds everything a project depends on. It's meant to print `7 packages:` and their names.

## Questions
1. What happens when you run it? Say where each goroutine is at that moment and why none of them can go on.
2. A teammate changes the limit to 8 and reports that it works. Why does it work then, and is the code fixed?
3. How would you fix `resolve` while still downloading at most `limit` manifests at a time?
