## The program
A support chat dashboard runs `watch` for each connected client. `run` plays one conversation with alice, who goes quiet for a while in the middle. The module uses Go 1.26.

## Questions
1. What happens when you run it? Say what it prints, and where each goroutine is at the end and why.
2. Would the same happen if alice never went quiet for as long as `idle`? Why or why not?
3. The comment explains why the code stops and drains the timer before `Reset`. Is that needed in this version of Go? Fix the message case and explain why your version is correct.
