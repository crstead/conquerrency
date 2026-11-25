## The program
A payroll service checks which days are public holidays before it pays overtime. It gets them from a calendar API, which is briefly down when the payroll run starts.

## Questions
1. What does it print?
2. The API is back up for the payroll run's retries. Why do they still fail, and why was the API called only that many times?
3. How would you change `Calendar` so that a failed fetch is tried again by a later call, while a successful one is never repeated? Would `sync.OnceValues` do it?
