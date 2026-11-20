## The program
A shop's `Catalog` guards its prices with a `sync.RWMutex`. `Export` uploads the price list to a marketplace partner over a slow connection, and while it runs, the pricing team puts mugs on sale.

## Questions
1. What happens when you run it? Say what it prints, and where each goroutine is at the end and why.
2. `Export` only ever takes read locks, and an `RWMutex` lets any number of readers in at once. So how can it block? Would it still happen without the price change, or with one that came at a different moment?
3. Fix `Export` so it can't block like this. Is there anything else about the way it uses the lock that you would change for a long upload?
