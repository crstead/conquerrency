The fan-in is correct as far as channels go: one goroutine per line, the channel closed once after `wg.Wait`, and every translation arrives. What a channel can't do is remember where a value came from. The range receives translations in the order they're **sent**, which is the order the translations finish.

Each translation takes 10 ms per character, so they finish shortest line first: "Out." (40 ms), "Out with who?" (130 ms), "Does it matter now?" (190 ms), then "Where were you last night?" (260 ms). The program prints:

```
1 Dehors.
2 Dehors avec qui ?
3 Est-ce que ça compte ?
4 Où étais-tu hier soir ?
```

It's the same on every run, but only because the durations are far apart. Nothing in the code orders the results; with lines of similar length, or a service whose latency varies, the order would change between runs. Ordering by timing is the bug either way: the first line spoken is printed last.

The order has to be carried by the data, not by timing. The smallest fix gives each goroutine its own slot to write, by index:

```go
translated := make([]string, len(lines))
var wg sync.WaitGroup
for i, l := range lines {
	wg.Go(func() {
		translated[i] = translate(l)
	})
}
wg.Wait()
return translated
```

There is no data race: each goroutine writes a different element, and `wg.Wait` returning happens after every write, so reading the slice afterwards is safe. The channel isn't needed at all. (Keeping it and sending the index with each translation, then storing `translated[r.i] = r.text`, works too.) Sorting the received translations doesn't: it sorts by the French text, which has nothing to do with the order of the scene.

The program then prints the lines in spoken order:

```
1 Où étais-tu hier soir ?
2 Dehors.
3 Dehors avec qui ?
4 Est-ce que ça compte ?
```

## Answer
It prints the lines shortest first: `1 Dehors.`, `2 Dehors avec qui ?`, `3 Est-ce que ça compte ?`, `4 Où étais-tu hier soir ?`.

- The range receives the translations in the order they are sent, which is the order they finish, and the shorter lines finish first.
- It's the same on every run only because the durations are far apart (40 to 260 ms); nothing in the code keeps the input order, so with similar durations it would vary.
- Fix: preallocate `translated := make([]string, len(lines))` and have each goroutine write `translated[i]`, then `wg.Wait()` and return it (or send the index along with each translation). It then prints `1 Où étais-tu hier soir ?`, `2 Dehors.`, `3 Dehors avec qui ?`, `4 Est-ce que ça compte ?`.

## Rubric
1. It prints the translations shortest line first (`Dehors.`, `Dehors avec qui ?`, `Est-ce que ça compte ?`, `Où étais-tu hier soir ?`), not in spoken order.
2. A channel delivers values in the order they're sent, so the range collects the translations in the order they finish; it's stable here only because the durations differ widely, not because anything keeps the order.
3. Fix: carry the index, e.g. each goroutine writes its own slot `translated[i]` of a preallocated slice and the result is read after `wg.Wait` (distinct elements, so no race); it then prints the lines in spoken order.
