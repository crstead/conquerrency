## The program
An online shop shows its pages in English, German and French, and in English for any other language. Each language's strings come from a translation service, which is meant to be called once per language.

## Questions
1. What does it print?
2. Does `go run -race` report a data race? Why or why not?
3. Each `Catalog` has its own `sync.Once`. Why doesn't it stop the repeated calls, and what is the smallest fix?
